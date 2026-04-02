package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"seedance-client/config"
	"seedance-client/models"
	"seedance-client/services"

	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"github.com/volcengine/volcengine-go-sdk/volcengine"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"gorm.io/gorm"
)

const (
	defaultLLMModelID   = "doubao-seed-1-6-250615"
	defaultImageModelID = "doubao-seedream-4-5-251128"
)

var promptAssetRefPattern = regexp.MustCompile(`@([\p{L}\p{N}_-]+)`)

var characterPromptRequiredMarkers = []string{
	"人物正面正脸+背面双视图",
	"年龄：",
	"性别：",
	"国籍：",
	"身份：",
	"外形：",
	"服装：",
	"发型：",
	"气质：",
	"时代/材质风格：",
	"画风：",
}

var scenePromptCharacterTokens = []string{
	"人物", "角色", "男主", "女主", "男人", "女人", "女孩", "男孩", "少女", "少年", "小孩", "老人",
	"下颌线", "脖颈", "脸", "面部", "眼睛", "嘴", "嘴唇", "发丝", "头发", "手", "手臂", "肩膀", "背影",
	"侧头", "回头",
}

var scenePromptDynamicTokens = []string{
	"迅速", "缓缓", "突然", "瞬间", "渐渐", "正在", "随后", "之后", "之前", "合盖后", "打开后", "关闭后",
	"陷入", "亮起", "熄灭", "变暗", "变亮", "移动", "跑", "走", "转身", "摇晃", "闪烁", "飘动", "流动",
}

type EntityRef struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Prompt string `json:"prompt"`
}

type AssetVersionResponse struct {
	ID           uint      `json:"id"`
	CatalogID    uint      `json:"catalog_id"`
	VersionNo    int       `json:"version_no"`
	ImagePath    string    `json:"image_path"`
	AbsolutePath string    `json:"absolute_path"`
	SourceType   string    `json:"source_type"`
	ModelID      string    `json:"model_id"`
	Prompt       string    `json:"prompt"`
	Status       string    `json:"status"`
	IsGood       bool      `json:"is_good"`
	CreatedAt    time.Time `json:"created_at"`
}

type AssetCatalogResponse struct {
	ID           uint                   `json:"id"`
	ProjectID    uint                   `json:"project_id"`
	AssetType    string                 `json:"asset_type"`
	AssetCode    string                 `json:"asset_code"`
	Name         string                 `json:"name"`
	Prompt       string                 `json:"prompt"`
	StoryboardID *uint                  `json:"storyboard_id,omitempty"`
	VersionCount int                    `json:"version_count"`
	Versions     []AssetVersionResponse `json:"versions"`
	Active       *AssetVersionResponse  `json:"active"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

type ShotFrameVersionResponse struct {
	ID           uint      `json:"id"`
	StoryboardID uint      `json:"storyboard_id"`
	FrameType    string    `json:"frame_type"`
	VersionNo    int       `json:"version_no"`
	ImagePath    string    `json:"image_path"`
	AbsolutePath string    `json:"absolute_path"`
	SourceType   string    `json:"source_type"`
	ModelID      string    `json:"model_id"`
	Prompt       string    `json:"prompt"`
	Status       string    `json:"status"`
	IsGood       bool      `json:"is_good"`
	CreatedAt    time.Time `json:"created_at"`
}

type V1ShotData struct {
	ID                uint                       `json:"id"`
	ProjectID         uint                       `json:"project_id"`
	CreatedAt         time.Time                  `json:"created_at"`
	UpdatedAt         time.Time                  `json:"updated_at"`
	ShotOrder         int                        `json:"shot_order"`
	ShotNo            string                     `json:"shot_no"`
	ShotSize          string                     `json:"shot_size"`
	CameraMovement    string                     `json:"camera_movement"`
	FrameContent      string                     `json:"frame_content"`
	StartFramePrompt  string                     `json:"start_frame_prompt"`
	EndFramePrompt    string                     `json:"end_frame_prompt"`
	VideoPrompt       string                     `json:"video_prompt"`
	NeedsEndFrame     bool                       `json:"needs_end_frame"`
	NeedsTailChain    bool                       `json:"needs_tail_chain"`
	Characters        []EntityRef                `json:"characters"`
	Scenes            []EntityRef                `json:"scenes"`
	Elements          []EntityRef                `json:"elements"`
	Styles            []EntityRef                `json:"styles"`
	SoundDesign       string                     `json:"sound_design"`
	EstimatedDuration int                        `json:"estimated_duration"`
	DurationFine      int                        `json:"duration_fine"`
	TakeCount         int                        `json:"take_count"`
	Takes             []TakeResponse             `json:"takes"`
	ActiveTake        *TakeResponse              `json:"active_take"`
	StartFrameCount   int                        `json:"start_frame_count"`
	StartFrames       []ShotFrameVersionResponse `json:"start_frames"`
	EndFrameCount     int                        `json:"end_frame_count"`
	EndFrames         []ShotFrameVersionResponse `json:"end_frames"`
	ActiveStartFrame  *ShotFrameVersionResponse  `json:"active_start_frame"`
	ActiveEndFrame    *ShotFrameVersionResponse  `json:"active_end_frame"`
}

type V1ProjectData struct {
	ID           uint      `json:"id"`
	Name         string    `json:"name"`
	ModelVersion string    `json:"model_version"`
	AspectRatio  string    `json:"aspect_ratio"`
	CreatedAt    time.Time `json:"created_at"`
}

type V1WorkspaceData struct {
	Project              V1ProjectData          `json:"project"`
	Storyboards          []V1ShotData           `json:"storyboards"`
	AssetCatalogs        []AssetCatalogResponse `json:"asset_catalogs"`
	Models               []config.Model         `json:"models"`
	AudioSupportedModels []string               `json:"audio_supported_models"`
	LLMModelDefault      string                 `json:"llm_model_default"`
	ImageModelDefault    string                 `json:"image_model_default"`
}

type StoryboardSourceFile struct {
	Filename string `json:"filename"`
	Content  string `json:"content"`
}

type DecomposeStoryboardParams struct {
	ProjectID       uint        `json:"project_id"`
	SourceText      string      `json:"source_text"`
	LLMModelID      string      `json:"llm_model_id"`
	Provider        string      `json:"provider"` // ark_default | ark_custom | openai_compatible
	APIKey          string      `json:"api_key"`
	BaseURL         string      `json:"base_url"`
	ReplaceExisting bool        `json:"replace_existing"`
	Settings        AppSettings `json:"settings"`
}

type UpdateShotParams struct {
	StoryboardID      uint        `json:"storyboard_id"`
	ShotNo            string      `json:"shot_no"`
	ShotSize          string      `json:"shot_size"`
	CameraMovement    string      `json:"camera_movement"`
	FrameContent      string      `json:"frame_content"`
	StartFramePrompt  string      `json:"start_frame_prompt"`
	EndFramePrompt    string      `json:"end_frame_prompt"`
	VideoPrompt       string      `json:"video_prompt"`
	NeedsEndFrame     bool        `json:"needs_end_frame"`
	NeedsTailChain    bool        `json:"needs_tail_chain"`
	Characters        []EntityRef `json:"characters"`
	Scenes            []EntityRef `json:"scenes"`
	Elements          []EntityRef `json:"elements"`
	Styles            []EntityRef `json:"styles"`
	SoundDesign       string      `json:"sound_design"`
	EstimatedDuration int         `json:"estimated_duration"`
	DurationFine      int         `json:"duration_fine"`
}

type CreateV1ShotParams struct {
	ProjectID         uint `json:"project_id"`
	AfterStoryboardID uint `json:"after_storyboard_id"`
}

type SplitShotParams struct {
	StoryboardID  uint   `json:"storyboard_id"`
	FirstContent  string `json:"first_content"`
	SecondContent string `json:"second_content"`
}

type UpdateAssetCatalogParams struct {
	CatalogID uint   `json:"catalog_id"`
	Name      string `json:"name"`
	Prompt    string `json:"prompt"`
}

type GenerateAssetImageParams struct {
	CatalogID   uint     `json:"catalog_id"`
	ModelID     string   `json:"model_id"`
	Prompt      string   `json:"prompt"`
	InputImages []string `json:"input_images"`
}

type GenerateShotFrameParams struct {
	StoryboardID uint     `json:"storyboard_id"`
	FrameType    string   `json:"frame_type"` // start/end
	ModelID      string   `json:"model_id"`
	Prompt       string   `json:"prompt"`
	InputImages  []string `json:"input_images"`
}

type UploadShotFrameParams struct {
	StoryboardID uint   `json:"storyboard_id"`
	FrameType    string `json:"frame_type"` // start/end
}

type ImportAssetImageParams struct {
	CatalogID  uint   `json:"catalog_id"`
	SourcePath string `json:"source_path"`
	MakeActive bool   `json:"make_active"`
}

type ImportShotFrameParams struct {
	StoryboardID uint   `json:"storyboard_id"`
	FrameType    string `json:"frame_type"`
	SourcePath   string `json:"source_path"`
	MakeActive   bool   `json:"make_active"`
}

type llmDecomposeShot struct {
	ShotNo            string      `json:"shot_no"`
	ShotSize          string      `json:"shot_size"`
	CameraMovement    string      `json:"camera_movement"`
	FrameContent      string      `json:"frame_content"`
	StartFramePrompt  string      `json:"start_frame_prompt"`
	EndFramePrompt    string      `json:"end_frame_prompt"`
	VideoPrompt       string      `json:"video_prompt"`
	NeedsEndFrame     bool        `json:"needs_end_frame"`
	NeedsTailChain    bool        `json:"needs_tail_chain"`
	Characters        []EntityRef `json:"characters"`
	Scenes            []EntityRef `json:"scenes"`
	SpecialElements   []EntityRef `json:"special_elements"`
	VisualStyle       []EntityRef `json:"visual_style"`
	SoundDesign       string      `json:"sound_design"`
	EstimatedDuration int         `json:"estimated_duration"`
}

type llmDecomposeResponse struct {
	Shots []llmDecomposeShot `json:"shots"`
}

type resolvedLLMConfig struct {
	Provider string
	APIKey   string
	BaseURL  string
	ModelID  string
}

type TextProviderTestResult struct {
	Provider  string `json:"provider"`
	ModelID   string `json:"model_id"`
	Request   string `json:"request"`
	Expected  string `json:"expected"`
	Reply     string `json:"reply"`
	Matched   bool   `json:"matched"`
	ElapsedMS int64  `json:"elapsed_ms"`
}

// ============================================================
// Workspace Query
// ============================================================

func (a *App) GetV1Workspace(projectID uint) (*V1WorkspaceData, error) {
	startedAt := time.Now()
	defer logPerf("workspace.load", startedAt, "project_id", projectID)

	var project models.Project
	if err := models.DB.First(&project, projectID).Error; err != nil {
		return nil, fmt.Errorf("project not found")
	}

	if project.AspectRatio == "" {
		project.AspectRatio = "16:9"
	}

	var storyboards []models.Storyboard
	if err := models.DB.Where("project_id = ?", projectID).Order("shot_order asc, id asc").Find(&storyboards).Error; err != nil {
		return nil, err
	}

	storyboardIDs := make([]uint, 0, len(storyboards))
	for _, sb := range storyboards {
		storyboardIDs = append(storyboardIDs, sb.ID)
	}

	takeCounts := loadTakeCounts(storyboardIDs)
	activeTakeMap := loadActiveTakes(storyboardIDs)
	frameCounts := loadShotFrameCounts(storyboardIDs)
	activeFrameMap := loadActiveShotFrames(storyboardIDs)

	shotList := make([]V1ShotData, 0, len(storyboards))
	for _, sb := range storyboards {
		var activeTake *TakeResponse
		takes := make([]TakeResponse, 0, 1)
		if take, ok := activeTakeMap[sb.ID]; ok {
			resp := takeToResponse(&take)
			takes = append(takes, resp)
			activeTake = &resp
		}

		startFrames := make([]ShotFrameVersionResponse, 0, 1)
		endFrames := make([]ShotFrameVersionResponse, 0, 1)
		var activeStartFrame *ShotFrameVersionResponse
		if frame, ok := activeFrameMap[sb.ID]["start"]; ok {
			resp := toShotFrameVersionResponse(frame)
			startFrames = append(startFrames, resp)
			activeStartFrame = &resp
		}
		var activeEndFrame *ShotFrameVersionResponse
		if frame, ok := activeFrameMap[sb.ID]["end"]; ok {
			resp := toShotFrameVersionResponse(frame)
			endFrames = append(endFrames, resp)
			activeEndFrame = &resp
		}

		shot := V1ShotData{
			ID:                sb.ID,
			ProjectID:         sb.ProjectID,
			CreatedAt:         sb.CreatedAt,
			UpdatedAt:         sb.UpdatedAt,
			ShotOrder:         sb.ShotOrder,
			ShotNo:            sb.ShotNo,
			ShotSize:          sb.ShotSize,
			CameraMovement:    sb.CameraMovement,
			FrameContent:      sb.FrameContent,
			StartFramePrompt:  sb.StartFramePrompt,
			EndFramePrompt:    sb.EndFramePrompt,
			VideoPrompt:       sb.VideoPrompt,
			NeedsEndFrame:     sb.NeedsEndFrame,
			NeedsTailChain:    sb.NeedsTailChain,
			Characters:        parseEntityRefs(sb.CharactersJSON),
			Scenes:            parseEntityRefs(sb.ScenesJSON),
			Elements:          parseEntityRefs(sb.ElementsJSON),
			Styles:            parseEntityRefs(sb.StylesJSON),
			SoundDesign:       sb.SoundDesign,
			EstimatedDuration: normalizeDuration(sb.EstimatedDuration),
			DurationFine:      sb.DurationFine,
			TakeCount:         takeCounts[sb.ID],
			Takes:             takes,
			ActiveTake:        activeTake,
			StartFrameCount:   frameCounts[sb.ID]["start"],
			StartFrames:       startFrames,
			EndFrameCount:     frameCounts[sb.ID]["end"],
			EndFrames:         endFrames,
			ActiveStartFrame:  activeStartFrame,
			ActiveEndFrame:    activeEndFrame,
		}
		shotList = append(shotList, shot)
	}

	var catalogs []models.AssetCatalog
	if err := models.DB.Where("project_id = ?", projectID).Order("asset_type asc, asset_code asc, id asc").Find(&catalogs).Error; err != nil {
		return nil, err
	}

	catalogIDs := make([]uint, 0, len(catalogs))
	for _, catalog := range catalogs {
		catalogIDs = append(catalogIDs, catalog.ID)
	}

	assetVersionCounts := loadAssetVersionCounts(catalogIDs)
	activeAssetVersions := loadActiveAssetVersions(catalogIDs)

	assetCatalogs := make([]AssetCatalogResponse, 0, len(catalogs))
	for _, c := range catalogs {
		versions := make([]AssetVersionResponse, 0, 1)
		var active *AssetVersionResponse
		if version, ok := activeAssetVersions[c.ID]; ok {
			resp := toAssetVersionResponse(version)
			versions = append(versions, resp)
			active = &resp
		}

		catalogResp := AssetCatalogResponse{
			ID:           c.ID,
			ProjectID:    c.ProjectID,
			AssetType:    c.AssetType,
			AssetCode:    c.AssetCode,
			Name:         c.Name,
			Prompt:       c.Prompt,
			StoryboardID: c.StoryboardID,
			VersionCount: assetVersionCounts[c.ID],
			Versions:     versions,
			Active:       active,
			UpdatedAt:    c.UpdatedAt,
		}
		assetCatalogs = append(assetCatalogs, catalogResp)
	}

	return &V1WorkspaceData{
		Project: V1ProjectData{
			ID:           project.ID,
			Name:         project.Name,
			ModelVersion: project.ModelVersion,
			AspectRatio:  project.AspectRatio,
			CreatedAt:    project.CreatedAt,
		},
		Storyboards:          shotList,
		AssetCatalogs:        assetCatalogs,
		Models:               config.GetModels(),
		AudioSupportedModels: config.GetAudioSupportedModelIDs(),
		LLMModelDefault:      getDefaultLLMModel(),
		ImageModelDefault:    defaultImageModelID,
	}, nil
}

func (a *App) ListShotFrames(storyboardID uint, frameType string) ([]ShotFrameVersionResponse, error) {
	frameType = normalizeFrameType(frameType)
	if frameType == "" {
		return nil, fmt.Errorf("frame_type must be start or end")
	}

	var frames []models.ShotFrameVersion
	if err := models.DB.Where("storyboard_id = ? AND frame_type = ?", storyboardID, frameType).
		Order("version_no asc, created_at asc").
		Find(&frames).Error; err != nil {
		return nil, fmt.Errorf("加载分镜帧列表失败：%w", err)
	}

	return toFrameVersionResponses(frames), nil
}

func (a *App) ListAssetVersions(catalogID uint) ([]AssetVersionResponse, error) {
	var versions []models.AssetVersion
	if err := models.DB.Where("catalog_id = ?", catalogID).
		Order("version_no asc, created_at asc").
		Find(&versions).Error; err != nil {
		return nil, fmt.Errorf("加载资产版本列表失败：%w", err)
	}

	result := make([]AssetVersionResponse, 0, len(versions))
	for _, version := range versions {
		result = append(result, toAssetVersionResponse(version))
	}
	return result, nil
}

// ============================================================
// Source File Import
// ============================================================

func (a *App) SelectStoryboardSourceFile() (*StoryboardSourceFile, error) {
	result, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select Storyboard Source File",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Storyboard Source (*.md;*.markdown;*.txt;*.csv;*.tsv;*.xlsx)", Pattern: "*.md;*.markdown;*.txt;*.csv;*.tsv;*.xlsx"},
		},
	})
	if err != nil {
		return nil, err
	}
	if result == "" {
		return &StoryboardSourceFile{}, nil
	}

	ext := strings.ToLower(filepath.Ext(result))
	var content string
	switch ext {
	case ".md", ".markdown", ".txt":
		b, err := os.ReadFile(result)
		if err != nil {
			return nil, err
		}
		content = string(b)
	case ".csv":
		b, err := os.ReadFile(result)
		if err != nil {
			return nil, err
		}
		content, err = csvBytesToMarkdown(b, ',')
		if err != nil {
			return nil, err
		}
	case ".tsv":
		b, err := os.ReadFile(result)
		if err != nil {
			return nil, err
		}
		content, err = csvBytesToMarkdown(b, '\t')
		if err != nil {
			return nil, err
		}
	case ".xlsx":
		md, err := xlsxToMarkdown(result)
		if err != nil {
			return nil, err
		}
		content = md
	default:
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}

	return &StoryboardSourceFile{
		Filename: filepath.Base(result),
		Content:  content,
	}, nil
}

// ============================================================
// LLM Decomposition
// ============================================================

func (a *App) DecomposeStoryboardWithLLM(params DecomposeStoryboardParams) (*V1WorkspaceData, error) {
	startedAt := time.Now()
	defer logPerf("storyboard.decompose", startedAt, "project_id", params.ProjectID)

	if params.ProjectID == 0 {
		return nil, fmt.Errorf("project_id is required")
	}
	if strings.TrimSpace(params.SourceText) == "" {
		return nil, fmt.Errorf("source_text is required")
	}

	var project models.Project
	if err := models.DB.First(&project, params.ProjectID).Error; err != nil {
		return nil, fmt.Errorf("project not found")
	}
	if project.AspectRatio == "" {
		project.AspectRatio = "16:9"
	}

	llmConfig, err := a.resolveStoryboardDecomposeConfig(params)
	if err != nil {
		return nil, err
	}

	decoded, err := a.callStoryboardDecomposeLLM(llmConfig.Provider, llmConfig.APIKey, llmConfig.BaseURL, llmConfig.ModelID, params.SourceText)
	if err != nil {
		return nil, err
	}
	if len(decoded.Shots) == 0 {
		return nil, fmt.Errorf("no shots returned by LLM")
	}

	tx := models.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	if params.ReplaceExisting {
		var oldSBs []models.Storyboard
		tx.Where("project_id = ?", params.ProjectID).Find(&oldSBs)
		if len(oldSBs) > 0 {
			ids := make([]uint, 0, len(oldSBs))
			for _, sb := range oldSBs {
				ids = append(ids, sb.ID)
			}
			tx.Where("storyboard_id IN ?", ids).Delete(&models.ShotFrameVersion{})
		}
		tx.Where("project_id = ?", params.ProjectID).Delete(&models.Storyboard{})
		tx.Where("project_id = ?", params.ProjectID).Delete(&models.AssetCatalog{})
	}

	orderBase := 1
	if !params.ReplaceExisting {
		var maxOrder int
		tx.Model(&models.Storyboard{}).Where("project_id = ?", params.ProjectID).Select("COALESCE(MAX(shot_order),0)").Scan(&maxOrder)
		orderBase = maxOrder + 1
	}

	defaultModel := config.GetDefaultModel()
	defaultModelID := ""
	if defaultModel != nil {
		defaultModelID = defaultModel.ID
	}
	if defaultModelID == "" {
		defaultModelID = "doubao-seedance-1-5-pro-251215"
	}

	for i, shot := range decoded.Shots {
		charRefs := normalizeRefs("character", shot.Characters, i+1)
		sceneRefs := normalizeRefs("scene", shot.Scenes, i+1)
		elementRefs := normalizeRefs("element", shot.SpecialElements, i+1)
		styleRefs := normalizeRefs("style", shot.VisualStyle, i+1)

		charJSON, _ := refsToJSON(charRefs)
		sceneJSON, _ := refsToJSON(sceneRefs)
		elementJSON, _ := refsToJSON(elementRefs)
		styleJSON, _ := refsToJSON(styleRefs)
		defaultFramePrompt := composeFramePrompt(strings.TrimSpace(shot.FrameContent), charRefs, sceneRefs, elementRefs, styleRefs)
		startFramePrompt := strings.TrimSpace(shot.StartFramePrompt)
		if startFramePrompt == "" {
			startFramePrompt = defaultFramePrompt
		}
		endFramePrompt := strings.TrimSpace(shot.EndFramePrompt)
		if shot.NeedsEndFrame && endFramePrompt == "" {
			endFramePrompt = defaultFramePrompt
		}
		videoPrompt := strings.TrimSpace(shot.VideoPrompt)
		if videoPrompt == "" {
			videoPrompt = composeShotPrompt(strings.TrimSpace(shot.FrameContent), charRefs, sceneRefs, elementRefs, styleRefs, strings.TrimSpace(shot.SoundDesign))
		}

		sb := models.Storyboard{
			ProjectID:         params.ProjectID,
			ShotOrder:         orderBase + i,
			ShotNo:            strings.TrimSpace(shot.ShotNo),
			ShotSize:          strings.TrimSpace(shot.ShotSize),
			CameraMovement:    strings.TrimSpace(shot.CameraMovement),
			FrameContent:      strings.TrimSpace(shot.FrameContent),
			CharactersJSON:    charJSON,
			ScenesJSON:        sceneJSON,
			ElementsJSON:      elementJSON,
			StylesJSON:        styleJSON,
			StartFramePrompt:  startFramePrompt,
			EndFramePrompt:    endFramePrompt,
			VideoPrompt:       videoPrompt,
			NeedsEndFrame:     shot.NeedsEndFrame,
			NeedsTailChain:    shot.NeedsTailChain,
			SoundDesign:       strings.TrimSpace(shot.SoundDesign),
			EstimatedDuration: normalizeDuration(shot.EstimatedDuration),
			DurationFine:      0,
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		}
		if err := tx.Create(&sb).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		if err := syncCatalogRefsTx(tx, params.ProjectID, sb.ID, "character", charRefs); err != nil {
			tx.Rollback()
			return nil, err
		}
		if err := syncCatalogRefsTx(tx, params.ProjectID, sb.ID, "scene", sceneRefs); err != nil {
			tx.Rollback()
			return nil, err
		}
		if err := syncCatalogRefsTx(tx, params.ProjectID, sb.ID, "element", elementRefs); err != nil {
			tx.Rollback()
			return nil, err
		}
		if err := syncCatalogRefsTx(tx, params.ProjectID, sb.ID, "style", styleRefs); err != nil {
			tx.Rollback()
			return nil, err
		}

		take := models.Take{
			StoryboardID:   sb.ID,
			Prompt:         sb.VideoPrompt,
			ModelID:        defaultModelID,
			Ratio:          project.AspectRatio,
			Duration:       sb.EstimatedDuration,
			GenerateAudio:  false,
			ChainFromPrev:  sb.NeedsTailChain,
			ServiceTier:    "standard",
			GenerationMode: "standard",
			Status:         "Draft",
			CreatedAt:      time.Now(),
		}
		if err := tx.Create(&take).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return a.GetV1Workspace(params.ProjectID)
}

// ============================================================
// Shot Operations
// ============================================================

func (a *App) CreateV1Shot(params CreateV1ShotParams) (uint, error) {
	if params.ProjectID == 0 {
		return 0, fmt.Errorf("project_id is required")
	}

	var project models.Project
	if err := models.DB.First(&project, params.ProjectID).Error; err != nil {
		return 0, fmt.Errorf("project not found")
	}

	ratio := strings.TrimSpace(project.AspectRatio)
	if ratio == "" {
		ratio = "16:9"
	}

	defaultModel := config.GetDefaultModel()
	defaultModelID := ""
	if defaultModel != nil {
		defaultModelID = strings.TrimSpace(defaultModel.ID)
	}
	if defaultModelID == "" {
		defaultModelID = "doubao-seedance-1-5-pro-251215"
	}

	tx := models.DB.Begin()
	if tx.Error != nil {
		return 0, tx.Error
	}

	insertOrder := 1
	if params.AfterStoryboardID > 0 {
		var after models.Storyboard
		if err := tx.Where("id = ? AND project_id = ?", params.AfterStoryboardID, params.ProjectID).First(&after).Error; err != nil {
			tx.Rollback()
			if err == gorm.ErrRecordNotFound {
				return 0, fmt.Errorf("reference shot not found")
			}
			return 0, err
		}

		insertOrder = after.ShotOrder + 1
		if err := tx.Model(&models.Storyboard{}).
			Where("project_id = ? AND shot_order >= ?", params.ProjectID, insertOrder).
			Update("shot_order", gorm.Expr("shot_order + 1")).Error; err != nil {
			tx.Rollback()
			return 0, err
		}
	} else {
		var maxOrder int
		if err := tx.Model(&models.Storyboard{}).
			Where("project_id = ?", params.ProjectID).
			Select("COALESCE(MAX(shot_order),0)").
			Scan(&maxOrder).Error; err != nil {
			tx.Rollback()
			return 0, err
		}
		insertOrder = maxOrder + 1
	}

	now := time.Now()
	defaultFramePrompt := composeFramePrompt("", nil, nil, nil, nil)
	sb := models.Storyboard{
		ProjectID:         params.ProjectID,
		ShotOrder:         insertOrder,
		StartFramePrompt:  defaultFramePrompt,
		EndFramePrompt:    defaultFramePrompt,
		VideoPrompt:       composeShotPrompt("", nil, nil, nil, nil, ""),
		NeedsEndFrame:     true,
		NeedsTailChain:    false,
		EstimatedDuration: 5,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := tx.Create(&sb).Error; err != nil {
		tx.Rollback()
		return 0, err
	}

	take := models.Take{
		StoryboardID:   sb.ID,
		Prompt:         chooseStoryboardVideoPrompt(sb),
		ModelID:        defaultModelID,
		Ratio:          ratio,
		Duration:       normalizeDuration(sb.EstimatedDuration),
		GenerateAudio:  false,
		ServiceTier:    "standard",
		GenerationMode: "standard",
		Status:         "Draft",
		CreatedAt:      now,
	}
	if err := tx.Create(&take).Error; err != nil {
		tx.Rollback()
		return 0, err
	}

	if err := resequenceStoryboardsTx(tx, params.ProjectID); err != nil {
		tx.Rollback()
		return 0, err
	}

	if err := tx.Commit().Error; err != nil {
		return 0, err
	}
	return sb.ID, nil
}

func (a *App) UpdateShotMetadata(params UpdateShotParams) error {
	if params.StoryboardID == 0 {
		return fmt.Errorf("storyboard_id 不能为空")
	}
	var sb models.Storyboard
	if err := models.DB.First(&sb, params.StoryboardID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("分镜不存在")
		}
		return fmt.Errorf("加载分镜失败：%w", err)
	}

	charRefs := normalizeRefs("character", params.Characters, sb.ShotOrder)
	sceneRefs := normalizeRefs("scene", params.Scenes, sb.ShotOrder)
	elementRefs := normalizeRefs("element", params.Elements, sb.ShotOrder)
	styleRefs := normalizeRefs("style", params.Styles, sb.ShotOrder)

	charJSON, _ := refsToJSON(charRefs)
	sceneJSON, _ := refsToJSON(sceneRefs)
	elementJSON, _ := refsToJSON(elementRefs)
	styleJSON, _ := refsToJSON(styleRefs)

	sb.ShotNo = strings.TrimSpace(params.ShotNo)
	sb.ShotSize = strings.TrimSpace(params.ShotSize)
	sb.CameraMovement = strings.TrimSpace(params.CameraMovement)
	sb.FrameContent = strings.TrimSpace(params.FrameContent)
	sb.CharactersJSON = charJSON
	sb.ScenesJSON = sceneJSON
	sb.ElementsJSON = elementJSON
	sb.StylesJSON = styleJSON
	sb.StartFramePrompt = strings.TrimSpace(params.StartFramePrompt)
	sb.EndFramePrompt = strings.TrimSpace(params.EndFramePrompt)
	sb.VideoPrompt = strings.TrimSpace(params.VideoPrompt)
	sb.NeedsEndFrame = params.NeedsEndFrame
	sb.NeedsTailChain = params.NeedsTailChain
	sb.SoundDesign = strings.TrimSpace(params.SoundDesign)
	sb.EstimatedDuration = normalizeDuration(params.EstimatedDuration)
	sb.DurationFine = params.DurationFine
	sb.UpdatedAt = time.Now()

	tx := models.DB.Begin()
	if tx.Error != nil {
		return fmt.Errorf("数据库事务启动失败：%w", tx.Error)
	}

	if err := tx.Save(&sb).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("保存分镜失败：%w", err)
	}
	if err := syncCatalogRefsTx(tx, sb.ProjectID, sb.ID, "character", charRefs); err != nil {
		tx.Rollback()
		return fmt.Errorf("同步角色资产引用失败：%w", err)
	}
	if err := syncCatalogRefsTx(tx, sb.ProjectID, sb.ID, "scene", sceneRefs); err != nil {
		tx.Rollback()
		return fmt.Errorf("同步场景资产引用失败：%w", err)
	}
	if err := syncCatalogRefsTx(tx, sb.ProjectID, sb.ID, "element", elementRefs); err != nil {
		tx.Rollback()
		return fmt.Errorf("同步元素资产引用失败：%w", err)
	}
	if err := syncCatalogRefsTx(tx, sb.ProjectID, sb.ID, "style", styleRefs); err != nil {
		tx.Rollback()
		return fmt.Errorf("同步风格资产引用失败：%w", err)
	}
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交保存失败：%w", err)
	}
	return nil
}

func (a *App) DeleteV1Shot(storyboardID uint) error {
	if storyboardID == 0 {
		return fmt.Errorf("storyboard_id 不能为空")
	}
	var sb models.Storyboard
	if err := models.DB.First(&sb, storyboardID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("分镜不存在")
		}
		return fmt.Errorf("加载分镜失败：%w", err)
	}

	tx := models.DB.Begin()
	if tx.Error != nil {
		return fmt.Errorf("数据库事务启动失败：%w", tx.Error)
	}
	if err := tx.Where("storyboard_id = ?", storyboardID).Delete(&models.ShotFrameVersion{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("删除分镜首尾帧版本失败：%w", err)
	}
	if err := tx.Delete(&models.Storyboard{}, storyboardID).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("删除分镜失败：%w", err)
	}
	if err := resequenceStoryboardsTx(tx, sb.ProjectID); err != nil {
		tx.Rollback()
		return fmt.Errorf("重排分镜顺序失败：%w", err)
	}
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交删除失败：%w", err)
	}
	return nil
}

func (a *App) MergeShotWithNext(storyboardID uint) error {
	if storyboardID == 0 {
		return fmt.Errorf("storyboard_id 不能为空")
	}
	var current models.Storyboard
	if err := models.DB.First(&current, storyboardID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("分镜不存在")
		}
		return fmt.Errorf("加载分镜失败：%w", err)
	}

	var next models.Storyboard
	if err := models.DB.Where("project_id = ? AND shot_order > ?", current.ProjectID, current.ShotOrder).Order("shot_order asc, id asc").First(&next).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("没有下一镜可合并")
		}
		return fmt.Errorf("查询下一镜失败：%w", err)
	}

	mergedChars := mergeRefs(parseEntityRefs(current.CharactersJSON), parseEntityRefs(next.CharactersJSON))
	mergedScenes := mergeRefs(parseEntityRefs(current.ScenesJSON), parseEntityRefs(next.ScenesJSON))
	mergedElements := mergeRefs(parseEntityRefs(current.ElementsJSON), parseEntityRefs(next.ElementsJSON))
	mergedStyles := mergeRefs(parseEntityRefs(current.StylesJSON), parseEntityRefs(next.StylesJSON))

	charJSON, _ := refsToJSON(mergedChars)
	sceneJSON, _ := refsToJSON(mergedScenes)
	elementJSON, _ := refsToJSON(mergedElements)
	styleJSON, _ := refsToJSON(mergedStyles)

	current.FrameContent = strings.TrimSpace(strings.TrimSpace(current.FrameContent) + "\n" + strings.TrimSpace(next.FrameContent))
	current.SoundDesign = strings.TrimSpace(strings.TrimSpace(current.SoundDesign) + "\n" + strings.TrimSpace(next.SoundDesign))
	current.CharactersJSON = charJSON
	current.ScenesJSON = sceneJSON
	current.ElementsJSON = elementJSON
	current.StylesJSON = styleJSON
	if current.ShotNo != "" && next.ShotNo != "" {
		current.ShotNo = current.ShotNo + "+" + next.ShotNo
	}
	totalDuration := current.EstimatedDuration + next.EstimatedDuration
	if totalDuration <= 5 {
		current.EstimatedDuration = 5
	} else {
		current.EstimatedDuration = 10
	}
	current.UpdatedAt = time.Now()

	tx := models.DB.Begin()
	if tx.Error != nil {
		return fmt.Errorf("数据库事务启动失败：%w", tx.Error)
	}
	if err := tx.Save(&current).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("保存合并结果失败：%w", err)
	}
	if err := tx.Where("storyboard_id = ?", next.ID).Delete(&models.ShotFrameVersion{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("删除被合并分镜的首尾帧版本失败：%w", err)
	}
	if err := tx.Delete(&models.Storyboard{}, next.ID).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("删除被合并分镜失败：%w", err)
	}
	if err := resequenceStoryboardsTx(tx, current.ProjectID); err != nil {
		tx.Rollback()
		return fmt.Errorf("重排分镜顺序失败：%w", err)
	}
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交合并失败：%w", err)
	}
	return nil
}

func (a *App) SplitShot(params SplitShotParams) (uint, error) {
	if params.StoryboardID == 0 {
		return 0, fmt.Errorf("storyboard_id 不能为空")
	}
	var sb models.Storyboard
	if err := models.DB.Preload("Takes", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at asc")
	}).First(&sb, params.StoryboardID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, fmt.Errorf("分镜不存在")
		}
		return 0, fmt.Errorf("加载分镜失败：%w", err)
	}

	firstContent := strings.TrimSpace(params.FirstContent)
	secondContent := strings.TrimSpace(params.SecondContent)
	if firstContent == "" && secondContent == "" {
		return 0, fmt.Errorf("拆分内容不能同时为空")
	}
	if firstContent == "" {
		firstContent = autoSplitFirstPart(sb.FrameContent)
	}
	if secondContent == "" {
		secondContent = autoSplitSecondPart(sb.FrameContent)
	}
	if strings.TrimSpace(secondContent) == "" {
		return 0, fmt.Errorf("第二镜内容为空")
	}

	tx := models.DB.Begin()
	if tx.Error != nil {
		return 0, fmt.Errorf("数据库事务启动失败：%w", tx.Error)
	}

	if err := tx.Model(&models.Storyboard{}).
		Where("project_id = ? AND shot_order > ?", sb.ProjectID, sb.ShotOrder).
		Update("shot_order", gorm.Expr("shot_order + 1")).Error; err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("更新分镜顺序失败：%w", err)
	}

	sb.FrameContent = firstContent
	sb.StartFramePrompt = composeFramePrompt(
		sb.FrameContent,
		parseEntityRefs(sb.CharactersJSON),
		parseEntityRefs(sb.ScenesJSON),
		parseEntityRefs(sb.ElementsJSON),
		parseEntityRefs(sb.StylesJSON),
	)
	if sb.NeedsEndFrame {
		sb.EndFramePrompt = sb.StartFramePrompt
	}
	sb.VideoPrompt = composeShotPrompt(
		sb.FrameContent,
		parseEntityRefs(sb.CharactersJSON),
		parseEntityRefs(sb.ScenesJSON),
		parseEntityRefs(sb.ElementsJSON),
		parseEntityRefs(sb.StylesJSON),
		sb.SoundDesign,
	)
	sb.UpdatedAt = time.Now()
	if err := tx.Save(&sb).Error; err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("保存第一镜失败：%w", err)
	}

	newSB := models.Storyboard{
		ProjectID:         sb.ProjectID,
		ShotOrder:         sb.ShotOrder + 1,
		ShotNo:            sb.ShotNo + ".B",
		ShotSize:          sb.ShotSize,
		CameraMovement:    sb.CameraMovement,
		FrameContent:      secondContent,
		CharactersJSON:    sb.CharactersJSON,
		ScenesJSON:        sb.ScenesJSON,
		ElementsJSON:      sb.ElementsJSON,
		StylesJSON:        sb.StylesJSON,
		StartFramePrompt:  composeFramePrompt(secondContent, parseEntityRefs(sb.CharactersJSON), parseEntityRefs(sb.ScenesJSON), parseEntityRefs(sb.ElementsJSON), parseEntityRefs(sb.StylesJSON)),
		EndFramePrompt:    composeFramePrompt(secondContent, parseEntityRefs(sb.CharactersJSON), parseEntityRefs(sb.ScenesJSON), parseEntityRefs(sb.ElementsJSON), parseEntityRefs(sb.StylesJSON)),
		VideoPrompt:       composeShotPrompt(secondContent, parseEntityRefs(sb.CharactersJSON), parseEntityRefs(sb.ScenesJSON), parseEntityRefs(sb.ElementsJSON), parseEntityRefs(sb.StylesJSON), sb.SoundDesign),
		NeedsEndFrame:     sb.NeedsEndFrame,
		NeedsTailChain:    true,
		SoundDesign:       sb.SoundDesign,
		EstimatedDuration: sb.EstimatedDuration,
		DurationFine:      sb.DurationFine,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	if err := tx.Create(&newSB).Error; err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("创建第二镜失败：%w", err)
	}

	var project models.Project
	tx.First(&project, sb.ProjectID)
	ratio := project.AspectRatio
	if ratio == "" {
		ratio = "16:9"
	}

	baseTake := models.Take{
		ModelID:        "doubao-seedance-1-5-pro-251215",
		Ratio:          ratio,
		Duration:       normalizeDuration(sb.EstimatedDuration),
		ServiceTier:    "standard",
		GenerationMode: "standard",
		Status:         "Draft",
	}
	if len(sb.Takes) > 0 {
		baseTake = sb.Takes[len(sb.Takes)-1]
	}
	baseTake.ID = 0
	baseTake.StoryboardID = newSB.ID
	baseTake.TaskID = ""
	baseTake.Status = "Draft"
	baseTake.VideoURL = ""
	baseTake.LastFrameURL = ""
	baseTake.LocalVideoPath = ""
	baseTake.LocalLastFramePath = ""
	baseTake.DownloadStatus = ""
	baseTake.TokenUsage = 0
	baseTake.IsGood = false
	baseTake.ChainFromPrev = newSB.NeedsTailChain
	baseTake.Prompt = chooseStoryboardVideoPrompt(newSB)
	baseTake.CreatedAt = time.Now()
	if err := tx.Create(&baseTake).Error; err != nil {
		tx.Rollback()
		return 0, err
	}

	if err := resequenceStoryboardsTx(tx, sb.ProjectID); err != nil {
		tx.Rollback()
		return 0, err
	}
	if err := tx.Commit().Error; err != nil {
		return 0, err
	}
	return newSB.ID, nil
}

// ============================================================
// Asset Catalog
// ============================================================

func (a *App) UpdateAssetCatalog(params UpdateAssetCatalogParams) error {
	var catalog models.AssetCatalog
	if err := models.DB.First(&catalog, params.CatalogID).Error; err != nil {
		return fmt.Errorf("asset catalog not found")
	}
	catalog.Name = strings.TrimSpace(params.Name)
	catalog.Prompt = strings.TrimSpace(params.Prompt)
	return models.DB.Save(&catalog).Error
}

func (a *App) GenerateAssetImage(params GenerateAssetImageParams) (*AssetVersionResponse, error) {
	var catalog models.AssetCatalog
	if err := models.DB.First(&catalog, params.CatalogID).Error; err != nil {
		return nil, fmt.Errorf("asset catalog not found")
	}

	prompt := strings.TrimSpace(params.Prompt)
	if prompt == "" {
		prompt = strings.TrimSpace(catalog.Prompt)
	}
	if prompt == "" {
		return nil, fmt.Errorf("asset prompt is empty")
	}
	modelID := strings.TrimSpace(params.ModelID)
	if modelID == "" {
		modelID = defaultImageModelID
	}

	imagePath, err := a.generateImageToLocal(catalog.ProjectID, modelID, prompt, params.InputImages)
	if err != nil {
		return nil, err
	}

	versionNo := nextAssetVersionNo(catalog.ID)
	version := models.AssetVersion{
		CatalogID:  catalog.ID,
		VersionNo:  versionNo,
		ImagePath:  imagePath,
		SourceType: "generated",
		ModelID:    modelID,
		Prompt:     prompt,
		Status:     "Succeeded",
		CreatedAt:  time.Now(),
	}
	if err := models.DB.Create(&version).Error; err != nil {
		return nil, err
	}
	resp := toAssetVersionResponse(version)
	return &resp, nil
}

func (a *App) UploadAssetImage(catalogID uint) (*AssetVersionResponse, error) {
	path, err := a.SelectImageFile()
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	return a.ImportAssetImageFromPath(ImportAssetImageParams{
		CatalogID:  catalogID,
		SourcePath: path,
		MakeActive: false,
	})
}

func (a *App) ImportAssetImageFromPath(params ImportAssetImageParams) (*AssetVersionResponse, error) {
	var catalog models.AssetCatalog
	if err := models.DB.First(&catalog, params.CatalogID).Error; err != nil {
		return nil, fmt.Errorf("asset catalog not found")
	}

	path, err := a.copyImageToUploads(strings.TrimSpace(params.SourcePath))
	if err != nil {
		return nil, err
	}

	versionNo := nextAssetVersionNo(catalog.ID)
	version := models.AssetVersion{
		CatalogID:  catalog.ID,
		VersionNo:  versionNo,
		ImagePath:  path,
		SourceType: "uploaded",
		ModelID:    "",
		Prompt:     catalog.Prompt,
		Status:     "Succeeded",
		CreatedAt:  time.Now(),
	}
	tx := models.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	if params.MakeActive {
		if err := tx.Model(&models.AssetVersion{}).Where("catalog_id = ?", catalog.ID).Update("is_good", false).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
		version.IsGood = true
	}
	if err := tx.Create(&version).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	resp := toAssetVersionResponse(version)
	return &resp, nil
}

func (a *App) ToggleAssetVersionGood(versionID uint) (bool, error) {
	var version models.AssetVersion
	if err := models.DB.First(&version, versionID).Error; err != nil {
		return false, fmt.Errorf("asset version not found")
	}

	newState := !version.IsGood
	tx := models.DB.Begin()
	if tx.Error != nil {
		return false, tx.Error
	}
	if newState {
		if err := tx.Model(&models.AssetVersion{}).Where("catalog_id = ? AND id != ?", version.CatalogID, version.ID).Update("is_good", false).Error; err != nil {
			tx.Rollback()
			return false, err
		}
	}
	if err := tx.Model(&version).Update("is_good", newState).Error; err != nil {
		tx.Rollback()
		return false, err
	}
	if err := tx.Commit().Error; err != nil {
		return false, err
	}
	return newState, nil
}

// ============================================================
// Shot Frames
// ============================================================

func (a *App) GenerateShotFrame(params GenerateShotFrameParams) (*ShotFrameVersionResponse, error) {
	frameType := normalizeFrameType(params.FrameType)
	if frameType == "" {
		return nil, fmt.Errorf("frame_type must be start or end")
	}

	var sb models.Storyboard
	if err := models.DB.First(&sb, params.StoryboardID).Error; err != nil {
		return nil, fmt.Errorf("shot not found")
	}

	prompt := strings.TrimSpace(params.Prompt)
	if prompt == "" {
		prompt = chooseStoryboardFramePrompt(sb, frameType)
	}
	if prompt == "" {
		return nil, fmt.Errorf("frame prompt is empty")
	}
	modelID := strings.TrimSpace(params.ModelID)
	if modelID == "" {
		modelID = defaultImageModelID
	}

	imagePath, err := a.generateImageToLocal(sb.ProjectID, modelID, prompt, params.InputImages)
	if err != nil {
		return nil, err
	}

	versionNo := nextShotFrameVersionNo(sb.ID, frameType)
	frame := models.ShotFrameVersion{
		StoryboardID: sb.ID,
		FrameType:    frameType,
		VersionNo:    versionNo,
		ImagePath:    imagePath,
		SourceType:   "generated",
		ModelID:      modelID,
		Prompt:       prompt,
		Status:       "Succeeded",
		CreatedAt:    time.Now(),
	}
	if err := models.DB.Create(&frame).Error; err != nil {
		return nil, err
	}
	resp := toShotFrameVersionResponse(frame)
	return &resp, nil
}

func (a *App) UploadShotFrame(params UploadShotFrameParams) (*ShotFrameVersionResponse, error) {
	path, err := a.SelectImageFile()
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	return a.ImportShotFrameFromPath(ImportShotFrameParams{
		StoryboardID: params.StoryboardID,
		FrameType:    params.FrameType,
		SourcePath:   path,
		MakeActive:   false,
	})
}

func (a *App) ImportShotFrameFromPath(params ImportShotFrameParams) (*ShotFrameVersionResponse, error) {
	frameType := normalizeFrameType(params.FrameType)
	if frameType == "" {
		return nil, fmt.Errorf("frame_type must be start or end")
	}
	var sb models.Storyboard
	if err := models.DB.First(&sb, params.StoryboardID).Error; err != nil {
		return nil, fmt.Errorf("shot not found")
	}

	path, err := a.copyImageToUploads(strings.TrimSpace(params.SourcePath))
	if err != nil {
		return nil, err
	}

	versionNo := nextShotFrameVersionNo(sb.ID, frameType)
	frame := models.ShotFrameVersion{
		StoryboardID: sb.ID,
		FrameType:    frameType,
		VersionNo:    versionNo,
		ImagePath:    path,
		SourceType:   "uploaded",
		ModelID:      "",
		Prompt:       sb.FrameContent,
		Status:       "Succeeded",
		CreatedAt:    time.Now(),
	}
	tx := models.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	if params.MakeActive {
		if err := tx.Model(&models.ShotFrameVersion{}).
			Where("storyboard_id = ? AND frame_type = ?", sb.ID, frameType).
			Update("is_good", false).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
		frame.IsGood = true
	}
	if err := tx.Create(&frame).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	resp := toShotFrameVersionResponse(frame)
	return &resp, nil
}

func (a *App) ToggleShotFrameGood(versionID uint) (bool, error) {
	var frame models.ShotFrameVersion
	if err := models.DB.First(&frame, versionID).Error; err != nil {
		return false, fmt.Errorf("frame version not found")
	}

	newState := !frame.IsGood
	tx := models.DB.Begin()
	if tx.Error != nil {
		return false, tx.Error
	}
	if newState {
		if err := tx.Model(&models.ShotFrameVersion{}).
			Where("storyboard_id = ? AND frame_type = ? AND id != ?", frame.StoryboardID, frame.FrameType, frame.ID).
			Update("is_good", false).Error; err != nil {
			tx.Rollback()
			return false, err
		}
	}
	if err := tx.Model(&frame).Update("is_good", newState).Error; err != nil {
		tx.Rollback()
		return false, err
	}
	if err := tx.Commit().Error; err != nil {
		return false, err
	}
	return newState, nil
}

// ============================================================
// Generation-time Helpers (used by app.go)
// ============================================================

func getActiveShotFramePath(storyboardID uint, frameType string) string {
	frameType = normalizeFrameType(frameType)
	if frameType == "" {
		return ""
	}
	var frames []models.ShotFrameVersion
	models.DB.Where("storyboard_id = ? AND frame_type = ?", storyboardID, frameType).Order("created_at asc").Find(&frames)
	if len(frames) == 0 {
		return ""
	}
	var active *models.ShotFrameVersion
	for i := len(frames) - 1; i >= 0; i-- {
		if frames[i].IsGood {
			active = &frames[i]
			break
		}
	}
	if active == nil {
		active = &frames[len(frames)-1]
	}
	return active.ImagePath
}

func composeTakePromptWithAssetRefs(sb models.Storyboard, basePrompt string) (string, error) {
	base := strings.TrimSpace(basePrompt)
	if base == "" {
		base = chooseStoryboardVideoPrompt(sb)
	}
	return resolvePromptAssetRefs(sb.ProjectID, base)
}

func resolvePromptAssetRefs(projectID uint, prompt string) (string, error) {
	resolved, _, err := resolvePromptAssetRefsForImageGeneration(projectID, prompt)
	return resolved, err
}

func resolvePromptAssetRefsForImageGeneration(projectID uint, prompt string) (string, []interface{}, error) {
	base := strings.TrimSpace(prompt)
	if base == "" {
		return "", nil, nil
	}

	catalogs := loadCatalogMap(projectID)
	byCode := make(map[string]models.AssetCatalog, len(catalogs))
	byName := make(map[string]models.AssetCatalog, len(catalogs))
	for _, catalog := range catalogs {
		code := normalizeCatalogLookupKey(catalog.AssetCode)
		if code != "" {
			byCode[code] = catalog
		}
		name := normalizeCatalogLookupKey(catalog.Name)
		if name != "" {
			byName[name] = catalog
		}
	}

	var unresolved []string
	seenTokens := map[string]bool{}
	seenImages := map[string]bool{}
	imageInputs := make([]interface{}, 0)

	replaced := promptAssetRefPattern.ReplaceAllStringFunc(base, func(match string) string {
		token := strings.TrimPrefix(match, "@")
		catalog, ok := findCatalogForPromptToken(byCode, byName, token)
		if !ok {
			if !seenTokens[token] {
				unresolved = append(unresolved, token)
				seenTokens[token] = true
			}
			return match
		}

		displayName := strings.TrimSpace(catalog.Name)
		if displayName == "" {
			displayName = strings.TrimSpace(catalog.AssetCode)
		}
		if displayName == "" {
			displayName = token
		}

		if active := chooseActiveCatalogVersionModel(catalog.Versions); active != nil && strings.TrimSpace(active.ImagePath) != "" {
			imageKey := strings.TrimSpace(active.ImagePath)
			if !seenImages[imageKey] {
				if payload, err := imagePathToModelInput(active.ImagePath); err == nil {
					imageInputs = append(imageInputs, payload)
					seenImages[imageKey] = true
				}
			}
		}
		return displayName
	})

	if len(unresolved) > 0 {
		return "", nil, fmt.Errorf("未找到这些 @ 引用资产：%s", strings.Join(unresolved, "、"))
	}

	return strings.TrimSpace(replaced), imageInputs, nil
}

func normalizeCatalogLookupKey(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func findCatalogForPromptToken(byCode map[string]models.AssetCatalog, byName map[string]models.AssetCatalog, token string) (models.AssetCatalog, bool) {
	key := normalizeCatalogLookupKey(token)
	if key == "" {
		return models.AssetCatalog{}, false
	}
	if catalog, ok := byCode[key]; ok {
		return catalog, true
	}
	if catalog, ok := byName[key]; ok {
		return catalog, true
	}
	return models.AssetCatalog{}, false
}

func getChainedFirstFramePath(storyboardID uint) string {
	var current models.Storyboard
	if err := models.DB.First(&current, storyboardID).Error; err != nil {
		return ""
	}
	var prev models.Storyboard
	if err := models.DB.Where("project_id = ? AND shot_order < ?", current.ProjectID, current.ShotOrder).Order("shot_order desc, id desc").First(&prev).Error; err != nil {
		return ""
	}
	if path := getActiveShotFramePath(prev.ID, "end"); path != "" {
		return path
	}

	var takes []models.Take
	models.DB.Where("storyboard_id = ?", prev.ID).Order("created_at asc").Find(&takes)
	if len(takes) == 0 {
		return ""
	}
	var active *models.Take
	for i := len(takes) - 1; i >= 0; i-- {
		if takes[i].IsGood {
			active = &takes[i]
			break
		}
	}
	if active == nil {
		active = &takes[len(takes)-1]
	}
	if active.LocalLastFramePath != "" {
		return active.LocalLastFramePath
	}
	return active.LastFramePath
}

// ============================================================
// Internal Helpers
// ============================================================

func getDefaultLLMModel() string {
	if v := strings.TrimSpace(os.Getenv("ARK_LLM_MODEL")); v != "" {
		return v
	}
	return defaultLLMModelID
}

func normalizeDuration(v int) int {
	if v >= 10 {
		return 10
	}
	return 5
}

func normalizeFrameType(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "start", "first", "first_frame":
		return "start"
	case "end", "last", "last_frame":
		return "end"
	default:
		return ""
	}
}

func parseEntityRefs(raw string) []EntityRef {
	if strings.TrimSpace(raw) == "" {
		return []EntityRef{}
	}
	var refs []EntityRef
	if err := json.Unmarshal([]byte(raw), &refs); err != nil {
		return []EntityRef{}
	}
	for i := range refs {
		refs[i].ID = strings.TrimSpace(refs[i].ID)
		refs[i].Name = strings.TrimSpace(refs[i].Name)
		refs[i].Prompt = strings.TrimSpace(refs[i].Prompt)
	}
	return refs
}

func refsToJSON(refs []EntityRef) (string, error) {
	b, err := json.Marshal(refs)
	if err != nil {
		return "[]", err
	}
	return string(b), nil
}

func normalizeRefs(assetType string, refs []EntityRef, shotIndex int) []EntityRef {
	out := make([]EntityRef, 0, len(refs))
	for i, ref := range refs {
		item := EntityRef{
			ID:     strings.TrimSpace(ref.ID),
			Name:   strings.TrimSpace(ref.Name),
			Prompt: strings.TrimSpace(ref.Prompt),
		}
		if item.ID == "" {
			item.ID = fmt.Sprintf("%s_%02d_%02d", assetType, shotIndex, i+1)
		}
		if item.Name == "" {
			item.Name = item.ID
		}
		out = append(out, item)
	}
	return out
}

func validateAssetPromptStandards(shots []llmDecomposeShot) error {
	for shotIndex, shot := range shots {
		for charIndex, ref := range shot.Characters {
			if err := validateCharacterPromptStandard(ref.Prompt); err != nil {
				label := strings.TrimSpace(ref.Name)
				if label == "" {
					label = strings.TrimSpace(ref.ID)
				}
				if label == "" {
					label = fmt.Sprintf("角色%d", charIndex+1)
				}
				return fmt.Errorf("第%d镜角色“%s”的 prompt 不符合规范：%w", shotIndex+1, label, err)
			}
		}
		for sceneIndex, ref := range shot.Scenes {
			if err := validateScenePromptStandard(ref.Prompt); err != nil {
				label := strings.TrimSpace(ref.Name)
				if label == "" {
					label = strings.TrimSpace(ref.ID)
				}
				if label == "" {
					label = fmt.Sprintf("场景%d", sceneIndex+1)
				}
				return fmt.Errorf("第%d镜场景“%s”的 prompt 不符合规范：%w", shotIndex+1, label, err)
			}
		}
	}
	return nil
}

func validateCharacterPromptStandard(prompt string) error {
	trimmed := strings.TrimSpace(prompt)
	if trimmed == "" {
		return fmt.Errorf("不能为空")
	}
	normalized := strings.NewReplacer(":", "：", "\n", "", "\r", "", "\t", "", " ", "").Replace(trimmed)

	lastIndex := -1
	for _, marker := range characterPromptRequiredMarkers {
		index := strings.Index(normalized, marker)
		if index < 0 {
			return fmt.Errorf("缺少“%s”字段", marker)
		}
		if index < lastIndex {
			return fmt.Errorf("字段顺序必须为：%s", strings.Join(characterPromptRequiredMarkers, " -> "))
		}
		lastIndex = index
	}

	if !strings.Contains(normalized, "正面") || !strings.Contains(normalized, "背面") {
		return fmt.Errorf("必须同时包含正面和背面双视图")
	}
	return nil
}

func validateScenePromptStandard(prompt string) error {
	trimmed := strings.TrimSpace(prompt)
	if trimmed == "" {
		return fmt.Errorf("不能为空")
	}
	normalized := strings.NewReplacer(":", "：", "\n", "", "\r", "", "\t", "", " ", "").Replace(trimmed)

	if token := firstContainedToken(normalized, scenePromptCharacterTokens); token != "" {
		return fmt.Errorf("场景 prompt 只能描述静态场景本身，不能包含人物或身体描写，检测到“%s”", token)
	}
	if token := firstContainedToken(normalized, scenePromptDynamicTokens); token != "" {
		return fmt.Errorf("场景 prompt 只能描述固定时刻的静态环境，不能包含动作或时间变化，检测到“%s”", token)
	}
	return nil
}

func firstContainedToken(text string, tokens []string) string {
	for _, token := range tokens {
		if token != "" && strings.Contains(text, token) {
			return token
		}
	}
	return ""
}

func mergeRefs(a, b []EntityRef) []EntityRef {
	seen := map[string]bool{}
	out := make([]EntityRef, 0, len(a)+len(b))
	add := func(r EntityRef) {
		key := strings.TrimSpace(r.ID)
		if key == "" {
			key = strings.TrimSpace(r.Name + "|" + r.Prompt)
		}
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, r)
	}
	for _, r := range a {
		add(r)
	}
	for _, r := range b {
		add(r)
	}
	return out
}

func composeShotPrompt(frameContent string, chars, scenes, elements, styles []EntityRef, sound string) string {
	lines := []string{}
	if strings.TrimSpace(frameContent) != "" {
		lines = append(lines, "画面内容: "+strings.TrimSpace(frameContent))
	}
	appendRefs := func(name string, refs []EntityRef) {
		if len(refs) == 0 {
			return
		}
		parts := make([]string, 0, len(refs))
		for _, r := range refs {
			text := strings.TrimSpace(r.Name)
			if text == "" {
				text = r.ID
			}
			if strings.TrimSpace(r.Prompt) != "" {
				text = text + "（" + strings.TrimSpace(r.Prompt) + "）"
			}
			parts = append(parts, text)
		}
		lines = append(lines, name+": "+strings.Join(parts, "，"))
	}
	appendRefs("角色", chars)
	appendRefs("场景", scenes)
	appendRefs("元素", elements)
	appendRefs("风格", styles)
	if strings.TrimSpace(sound) != "" {
		lines = append(lines, "声音设计: "+strings.TrimSpace(sound))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func composeFramePrompt(frameContent string, chars, scenes, elements, styles []EntityRef) string {
	lines := []string{}
	if strings.TrimSpace(frameContent) != "" {
		lines = append(lines, "画面内容: "+strings.TrimSpace(frameContent))
	}
	appendRefs := func(name string, refs []EntityRef) {
		if len(refs) == 0 {
			return
		}
		parts := make([]string, 0, len(refs))
		for _, r := range refs {
			text := strings.TrimSpace(r.Name)
			if text == "" {
				text = r.ID
			}
			if strings.TrimSpace(r.Prompt) != "" {
				text = text + "（" + strings.TrimSpace(r.Prompt) + "）"
			}
			parts = append(parts, text)
		}
		lines = append(lines, name+": "+strings.Join(parts, "，"))
	}
	appendRefs("角色", chars)
	appendRefs("场景", scenes)
	appendRefs("元素", elements)
	appendRefs("风格", styles)
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func chooseStoryboardFramePrompt(sb models.Storyboard, frameType string) string {
	frameType = normalizeFrameType(frameType)
	switch frameType {
	case "start":
		if strings.TrimSpace(sb.StartFramePrompt) != "" {
			return strings.TrimSpace(sb.StartFramePrompt)
		}
	case "end":
		if strings.TrimSpace(sb.EndFramePrompt) != "" {
			return strings.TrimSpace(sb.EndFramePrompt)
		}
	}
	return strings.TrimSpace(composeFramePrompt(
		sb.FrameContent,
		parseEntityRefs(sb.CharactersJSON),
		parseEntityRefs(sb.ScenesJSON),
		parseEntityRefs(sb.ElementsJSON),
		parseEntityRefs(sb.StylesJSON),
	))
}

func chooseStoryboardVideoPrompt(sb models.Storyboard) string {
	if strings.TrimSpace(sb.VideoPrompt) != "" {
		return strings.TrimSpace(sb.VideoPrompt)
	}
	return strings.TrimSpace(composeShotPrompt(
		sb.FrameContent,
		parseEntityRefs(sb.CharactersJSON),
		parseEntityRefs(sb.ScenesJSON),
		parseEntityRefs(sb.ElementsJSON),
		parseEntityRefs(sb.StylesJSON),
		sb.SoundDesign,
	))
}

func syncCatalogRefsTx(tx *gorm.DB, projectID uint, storyboardID uint, assetType string, refs []EntityRef) error {
	for _, ref := range refs {
		code := strings.TrimSpace(ref.ID)
		if code == "" {
			continue
		}
		name := strings.TrimSpace(ref.Name)
		if name == "" {
			name = code
		}
		prompt := strings.TrimSpace(ref.Prompt)
		var existing models.AssetCatalog
		err := tx.Where("project_id = ? AND asset_type = ? AND asset_code = ?", projectID, assetType, code).First(&existing).Error
		if err == nil {
			updates := map[string]interface{}{}
			if existing.Name == "" {
				updates["name"] = name
			}
			if existing.Prompt == "" {
				updates["prompt"] = prompt
			}
			if len(updates) > 0 {
				if err := tx.Model(&existing).Updates(updates).Error; err != nil {
					return err
				}
			}
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		sourceID := storyboardID
		catalog := models.AssetCatalog{
			ProjectID:    projectID,
			AssetType:    assetType,
			AssetCode:    code,
			Name:         name,
			Prompt:       prompt,
			StoryboardID: &sourceID,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		if err := tx.Create(&catalog).Error; err != nil {
			return err
		}
	}
	return nil
}

func resequenceStoryboardsTx(tx *gorm.DB, projectID uint) error {
	var storyboards []models.Storyboard
	if err := tx.Where("project_id = ?", projectID).Order("shot_order asc, id asc").Find(&storyboards).Error; err != nil {
		return err
	}
	for i, sb := range storyboards {
		newOrder := i + 1
		if sb.ShotOrder == newOrder {
			continue
		}
		if err := tx.Model(&models.Storyboard{}).Where("id = ?", sb.ID).Update("shot_order", newOrder).Error; err != nil {
			return err
		}
	}
	return nil
}

func chooseActiveAssetVersion(versions []AssetVersionResponse) *AssetVersionResponse {
	if len(versions) == 0 {
		return nil
	}
	for i := len(versions) - 1; i >= 0; i-- {
		if versions[i].IsGood {
			v := versions[i]
			return &v
		}
	}
	v := versions[len(versions)-1]
	return &v
}

func chooseActiveFrame(versions []ShotFrameVersionResponse) *ShotFrameVersionResponse {
	if len(versions) == 0 {
		return nil
	}
	for i := len(versions) - 1; i >= 0; i-- {
		if versions[i].IsGood {
			v := versions[i]
			return &v
		}
	}
	v := versions[len(versions)-1]
	return &v
}

func toAssetVersionResponse(v models.AssetVersion) AssetVersionResponse {
	return AssetVersionResponse{
		ID:           v.ID,
		CatalogID:    v.CatalogID,
		VersionNo:    v.VersionNo,
		ImagePath:    v.ImagePath,
		AbsolutePath: config.ToAbsolutePath(v.ImagePath),
		SourceType:   v.SourceType,
		ModelID:      v.ModelID,
		Prompt:       v.Prompt,
		Status:       v.Status,
		IsGood:       v.IsGood,
		CreatedAt:    v.CreatedAt,
	}
}

func toShotFrameVersionResponse(v models.ShotFrameVersion) ShotFrameVersionResponse {
	return ShotFrameVersionResponse{
		ID:           v.ID,
		StoryboardID: v.StoryboardID,
		FrameType:    v.FrameType,
		VersionNo:    v.VersionNo,
		ImagePath:    v.ImagePath,
		AbsolutePath: config.ToAbsolutePath(v.ImagePath),
		SourceType:   v.SourceType,
		ModelID:      v.ModelID,
		Prompt:       v.Prompt,
		Status:       v.Status,
		IsGood:       v.IsGood,
		CreatedAt:    v.CreatedAt,
	}
}

func toFrameVersionResponses(frames []models.ShotFrameVersion) []ShotFrameVersionResponse {
	out := make([]ShotFrameVersionResponse, 0, len(frames))
	for _, f := range frames {
		out = append(out, toShotFrameVersionResponse(f))
	}
	return out
}

func loadTakeCounts(storyboardIDs []uint) map[uint]int {
	counts := map[uint]int{}
	if len(storyboardIDs) == 0 {
		return counts
	}

	type row struct {
		StoryboardID uint
		Count        int
	}

	var rows []row
	models.DB.Model(&models.Take{}).
		Select("storyboard_id, COUNT(*) AS count").
		Where("storyboard_id IN ?", storyboardIDs).
		Group("storyboard_id").
		Scan(&rows)

	for _, item := range rows {
		counts[item.StoryboardID] = item.Count
	}
	return counts
}

func loadActiveTakes(storyboardIDs []uint) map[uint]models.Take {
	result := map[uint]models.Take{}
	if len(storyboardIDs) == 0 {
		return result
	}

	var takes []models.Take
	models.DB.Raw(`
		SELECT *
		FROM (
			SELECT
				takes.*,
				ROW_NUMBER() OVER (
					PARTITION BY storyboard_id
					ORDER BY CASE WHEN is_good THEN 0 ELSE 1 END, created_at DESC, id DESC
				) AS rn
			FROM takes
			WHERE storyboard_id IN ?
		) ranked
		WHERE rn = 1
	`, storyboardIDs).Scan(&takes)

	for _, take := range takes {
		result[take.StoryboardID] = take
	}
	return result
}

func loadShotFrameCounts(storyboardIDs []uint) map[uint]map[string]int {
	counts := map[uint]map[string]int{}
	if len(storyboardIDs) == 0 {
		return counts
	}

	type row struct {
		StoryboardID uint
		FrameType    string
		Count        int
	}

	var rows []row
	models.DB.Model(&models.ShotFrameVersion{}).
		Select("storyboard_id, frame_type, COUNT(*) AS count").
		Where("storyboard_id IN ?", storyboardIDs).
		Group("storyboard_id, frame_type").
		Scan(&rows)

	for _, item := range rows {
		if _, ok := counts[item.StoryboardID]; !ok {
			counts[item.StoryboardID] = map[string]int{}
		}
		counts[item.StoryboardID][item.FrameType] = item.Count
	}
	return counts
}

func loadActiveShotFrames(storyboardIDs []uint) map[uint]map[string]models.ShotFrameVersion {
	result := map[uint]map[string]models.ShotFrameVersion{}
	if len(storyboardIDs) == 0 {
		return result
	}

	var frames []models.ShotFrameVersion
	models.DB.Raw(`
		SELECT *
		FROM (
			SELECT
				shot_frame_versions.*,
				ROW_NUMBER() OVER (
					PARTITION BY storyboard_id, frame_type
					ORDER BY CASE WHEN is_good THEN 0 ELSE 1 END, version_no DESC, created_at DESC, id DESC
				) AS rn
			FROM shot_frame_versions
			WHERE storyboard_id IN ?
		) ranked
		WHERE rn = 1
	`, storyboardIDs).Scan(&frames)

	for _, frame := range frames {
		if _, ok := result[frame.StoryboardID]; !ok {
			result[frame.StoryboardID] = map[string]models.ShotFrameVersion{}
		}
		result[frame.StoryboardID][frame.FrameType] = frame
	}
	return result
}

func loadAssetVersionCounts(catalogIDs []uint) map[uint]int {
	counts := map[uint]int{}
	if len(catalogIDs) == 0 {
		return counts
	}

	type row struct {
		CatalogID uint
		Count     int
	}

	var rows []row
	models.DB.Model(&models.AssetVersion{}).
		Select("catalog_id, COUNT(*) AS count").
		Where("catalog_id IN ?", catalogIDs).
		Group("catalog_id").
		Scan(&rows)

	for _, item := range rows {
		counts[item.CatalogID] = item.Count
	}
	return counts
}

func loadActiveAssetVersions(catalogIDs []uint) map[uint]models.AssetVersion {
	result := map[uint]models.AssetVersion{}
	if len(catalogIDs) == 0 {
		return result
	}

	var versions []models.AssetVersion
	models.DB.Raw(`
		SELECT *
		FROM (
			SELECT
				asset_versions.*,
				ROW_NUMBER() OVER (
					PARTITION BY catalog_id
					ORDER BY CASE WHEN is_good THEN 0 ELSE 1 END, version_no DESC, created_at DESC, id DESC
				) AS rn
			FROM asset_versions
			WHERE catalog_id IN ?
		) ranked
		WHERE rn = 1
	`, catalogIDs).Scan(&versions)

	for _, version := range versions {
		result[version.CatalogID] = version
	}
	return result
}

func nextAssetVersionNo(catalogID uint) int {
	var maxNo int
	models.DB.Model(&models.AssetVersion{}).Where("catalog_id = ?", catalogID).Select("COALESCE(MAX(version_no),0)").Scan(&maxNo)
	return maxNo + 1
}

func nextShotFrameVersionNo(storyboardID uint, frameType string) int {
	var maxNo int
	models.DB.Model(&models.ShotFrameVersion{}).Where("storyboard_id = ? AND frame_type = ?", storyboardID, frameType).Select("COALESCE(MAX(version_no),0)").Scan(&maxNo)
	return maxNo + 1
}

func (a *App) generateImageToLocal(projectID uint, modelID string, prompt string, inputImages []string) (string, error) {
	if err := a.requireImageAPIKey(); err != nil {
		return "", err
	}

	finalPrompt, autoImages, err := resolvePromptAssetRefsForImageGeneration(projectID, prompt)
	if err != nil {
		return "", err
	}
	imageField, err := normalizeImageInputField(inputImages, autoImages)
	if err != nil {
		return "", err
	}

	req := model.GenerateImagesRequest{
		Model:          modelID,
		Prompt:         finalPrompt,
		Image:          imageField,
		Size:           volcengine.String("2K"),
		ResponseFormat: volcengine.String(model.GenerateImagesResponseFormatURL),
		Watermark:      volcengine.Bool(false),
	}

	imageClient := a.volcService.BuildClient(a.getImageAPIKey())
	resp, err := imageClient.GenerateImages(context.Background(), req)
	if err != nil {
		return "", fmt.Errorf("图片生成失败：%v（请检查 API Key/网络/模型是否可用）", err)
	}
	if len(resp.Data) == 0 || resp.Data[0] == nil || resp.Data[0].Url == nil {
		return "", fmt.Errorf("image generation returned empty result")
	}

	local, err := services.DownloadAsset(*resp.Data[0].Url, ".png")
	if err != nil {
		return "", fmt.Errorf("图片下载失败：%v", err)
	}
	return local, nil
}

func normalizeImageInputField(inputImages []string, autoImages []interface{}) (interface{}, error) {
	items := make([]interface{}, 0, len(inputImages)+len(autoImages))
	for _, img := range inputImages {
		value, err := normalizeSingleImageInput(img)
		if err != nil {
			return nil, err
		}
		if value != nil {
			items = append(items, value)
		}
	}
	items = append(items, autoImages...)
	switch len(items) {
	case 0:
		return nil, nil
	case 1:
		if asString, ok := items[0].(string); ok {
			return asString, nil
		}
		return items, nil
	default:
		return items, nil
	}
}

func normalizeSingleImageInput(raw string) (interface{}, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "data:") {
		return trimmed, nil
	}
	absPath := config.ToAbsolutePath(trimmed)
	if _, err := os.Stat(absPath); err == nil {
		return imagePathToModelInput(trimmed)
	}
	return trimmed, nil
}

func (a *App) callStoryboardDecomposeLLM(provider string, apiKey string, baseURL string, modelID string, sourceText string) (*llmDecomposeResponse, error) {
	systemPrompt := `你是影视分镜结构化助手。将输入文案严格拆解为分镜JSON，确保字段完整并可用于后续视频生产流水线。要求：
1) 输出必须是JSON，且必须符合给定schema；
2) 每个分镜必须包含镜号、景别、运镜、画面内容、首帧提示词、是否需要尾帧、尾帧提示词、是否接力上一镜尾帧、视频提示词、角色、场景、特殊元素、风格、声音设计、预估时长；
3) 角色/场景/元素/风格均需包含 id/name/prompt，并且 id/name 要稳定、可复用；
4) 角色库 prompt 必须严格使用固定写法，按以下顺序输出且不得缺项：人物正面正脸+背面双视图；年龄：...；性别：...；国籍：...；身份：...；外形：...；服装：...；发型：...；气质：...；时代/材质风格：...；画风：...；
5) 角色库 prompt 必须明确包含人物正面正脸和背面双视图。即使整个剧本的人物设定都是无脸、遮脸、背影或不露正脸，也必须额外生成可用于角色设定图的正脸版本，不能省略正脸；
6) 场景库 prompt 只能描述静态场景本身：空间结构、陈设布局、建筑/室内细节、材质、固定光线状态、氛围；禁止出现人物、身体部位、人物动作、镜头运动、剧情推进、前后状态变化或光线变化过程。像“女孩侧头时的下颌线与脖颈”“合盖后房间迅速陷入黑暗”都不允许；
7) 特殊元素 prompt 只能描述静态物件/道具本身的外观、材质、结构、摆放状态，不要写人物交互、动作或时间变化；
8) 风格 prompt 只能描述风格语言本身，用于辅助生成场景参考图和首尾帧，例如媒介、质感、色彩、颗粒、对比、时代审美；不要写具体人物、具体剧情动作或场景事件；
9) 首帧提示词、尾帧提示词、视频提示词允许使用 @资产id 引用角色/场景/元素/风格，不要把同一资产的长描述反复硬编码；
10) 若 needs_end_frame=false，则 end_frame_prompt 必须输出空字符串；
11) 同一场景的不同拍摄角度应视为不同场景，使用不同 id；
12) estimated_duration 仅允许 5 或 10。`

	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"shots": map[string]interface{}{
				"type": "array",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"shot_no":            map[string]interface{}{"type": "string"},
						"shot_size":          map[string]interface{}{"type": "string"},
						"camera_movement":    map[string]interface{}{"type": "string"},
						"frame_content":      map[string]interface{}{"type": "string"},
						"start_frame_prompt": map[string]interface{}{"type": "string"},
						"end_frame_prompt":   map[string]interface{}{"type": "string"},
						"video_prompt":       map[string]interface{}{"type": "string"},
						"needs_end_frame":    map[string]interface{}{"type": "boolean"},
						"needs_tail_chain":   map[string]interface{}{"type": "boolean"},
						"characters":         entityRefSchema(),
						"scenes":             entityRefSchema(),
						"special_elements":   entityRefSchema(),
						"visual_style":       entityRefSchema(),
						"sound_design":       map[string]interface{}{"type": "string"},
						"estimated_duration": map[string]interface{}{"type": "integer", "enum": []int{5, 10}},
					},
					"required": []string{
						"shot_no",
						"shot_size",
						"camera_movement",
						"frame_content",
						"start_frame_prompt",
						"end_frame_prompt",
						"video_prompt",
						"needs_end_frame",
						"needs_tail_chain",
						"characters",
						"scenes",
						"special_elements",
						"visual_style",
						"sound_design",
						"estimated_duration",
					},
					"additionalProperties": false,
				},
			},
		},
		"required":             []string{"shots"},
		"additionalProperties": false,
	}

	userPrompt := "请将以下分镜需求转换为结构化数据：\n\n" + sourceText
	raw, err := a.requestDecomposeLLM(provider, apiKey, baseURL, modelID, systemPrompt, userPrompt, schema)
	if err != nil {
		if provider != "openai_compatible" {
			return nil, err
		}
		fallbackRaw, fallbackErr := requestWithOpenAICompatiblePlainJSON(
			apiKey,
			baseURL,
			modelID,
			buildOpenAICompatibleFallbackSystemPrompt(systemPrompt, schema),
			userPrompt,
		)
		if fallbackErr != nil {
			return nil, fmt.Errorf("%v；OpenAI Compatible 已尝试回退普通 JSON 输出，但仍失败：%w", err, fallbackErr)
		}
		raw = fallbackRaw
	}
	raw = stripMarkdownJSONFence(raw)

	var decoded llmDecomposeResponse
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		if provider != "openai_compatible" {
			return nil, fmt.Errorf("invalid llm json output: %w", err)
		}
		fallbackRaw, fallbackErr := requestWithOpenAICompatiblePlainJSON(
			apiKey,
			baseURL,
			modelID,
			buildOpenAICompatibleFallbackSystemPrompt(systemPrompt, schema),
			userPrompt,
		)
		if fallbackErr != nil {
			return nil, fmt.Errorf("invalid llm json output: %w；OpenAI Compatible 回退普通 JSON 输出失败：%v", err, fallbackErr)
		}
		fallbackRaw = stripMarkdownJSONFence(fallbackRaw)
		if err2 := json.Unmarshal([]byte(fallbackRaw), &decoded); err2 != nil {
			return nil, fmt.Errorf("invalid llm json output after fallback: %w", err2)
		}
	}
	if err := validateAssetPromptStandards(decoded.Shots); err != nil {
		return nil, err
	}
	return &decoded, nil
}

func buildOpenAICompatibleFallbackSystemPrompt(basePrompt string, schema map[string]interface{}) string {
	schemaBytes, err := json.Marshal(schema)
	if err != nil {
		return basePrompt + "\n补充要求：不要输出 Markdown 代码块、解释或额外文字，只返回一个合法 JSON 对象。"
	}
	return basePrompt +
		"\n补充要求：当前不能使用 response_format 约束。你必须只返回一个合法 JSON 对象，不要输出 Markdown 代码块、解释或任何额外文字。" +
		"\n请严格遵守以下 JSON Schema：" +
		"\n" + string(schemaBytes)
}

func (a *App) resolveStoryboardDecomposeConfig(params DecomposeStoryboardParams) (*resolvedLLMConfig, error) {
	provider := strings.TrimSpace(params.Provider)
	apiKey := strings.TrimSpace(params.APIKey)
	baseURL := strings.TrimSpace(params.BaseURL)
	modelID := strings.TrimSpace(params.LLMModelID)

	if provider != "" || apiKey != "" || baseURL != "" {
		if provider == "" {
			provider = "ark_default"
		}
		if modelID == "" {
			modelID = getDefaultLLMModel()
		}
		return &resolvedLLMConfig{
			Provider: provider,
			APIKey:   apiKey,
			BaseURL:  baseURL,
			ModelID:  modelID,
		}, nil
	}

	if hasAppSettingsOverride(params.Settings) {
		settings := params.Settings
		if modelID != "" {
			settings.Text.Model = modelID
		}
		return resolveTextConfigFromSettings(settings)
	}

	settings := a.getAppSettingsData()
	if modelID == "" {
		modelID = strings.TrimSpace(settings.Text.Model)
	}
	if modelID == "" {
		modelID = getDefaultLLMModel()
	}

	if normalizeTextMode(settings.Text.Mode) == textModeCustom {
		customInterface := normalizeTextCustomInterface(settings.Text.CustomInterface)
		customAPIKey := strings.TrimSpace(settings.Text.CustomAPIKey)
		customBaseURL := strings.TrimSpace(settings.Text.CustomBaseURL)
		if customAPIKey == "" {
			return nil, fmt.Errorf("[E_APIKEY_MISSING] 未配置文本处理自定义 API Key：请先在【设置】的“文本”分组中填写")
		}
		if customBaseURL == "" {
			return nil, fmt.Errorf("[E_BASEURL_EMPTY] 未配置文本处理 Base URL：请先在【设置】的“文本”分组中填写")
		}
		return &resolvedLLMConfig{
			Provider: customInterface,
			APIKey:   customAPIKey,
			BaseURL:  customBaseURL,
			ModelID:  modelID,
		}, nil
	}

	keySource := normalizeTextVolcKeySource(settings.Text.VolcKeySource)
	resolvedAPIKey := ""
	switch keySource {
	case textVolcKeySourceVideo:
		resolvedAPIKey = strings.TrimSpace(settings.Video.APIKey)
	case textVolcKeySourceManual:
		resolvedAPIKey = strings.TrimSpace(settings.Text.VolcAPIKey)
	default:
		resolvedAPIKey = strings.TrimSpace(settings.Image.APIKey)
	}
	if resolvedAPIKey == "" {
		switch keySource {
		case textVolcKeySourceVideo:
			return nil, fmt.Errorf("[E_APIKEY_MISSING] 文本处理当前设置为“复用出视频 API Key”，但视频 API Key 尚未填写：请先在【设置】中补全")
		case textVolcKeySourceManual:
			return nil, fmt.Errorf("[E_APIKEY_MISSING] 文本处理当前设置为“手动输入火山引擎 API Key”，但该 Key 尚未填写：请先在【设置】中补全")
		default:
			return nil, fmt.Errorf("[E_APIKEY_MISSING] 文本处理当前设置为“复用出图 API Key”，但出图 API Key 尚未填写：请先在【设置】中补全")
		}
	}

	return &resolvedLLMConfig{
		Provider: "ark_custom",
		APIKey:   resolvedAPIKey,
		BaseURL:  services.DefaultArkBaseURL,
		ModelID:  modelID,
	}, nil
}

func hasAppSettingsOverride(settings AppSettings) bool {
	if strings.TrimSpace(settings.Text.Mode) != "" {
		return true
	}
	if strings.TrimSpace(settings.Text.Model) != "" {
		return true
	}
	if strings.TrimSpace(settings.Text.VolcKeySource) != "" {
		return true
	}
	if strings.TrimSpace(settings.Text.VolcAPIKey) != "" {
		return true
	}
	if strings.TrimSpace(settings.Text.CustomInterface) != "" {
		return true
	}
	if strings.TrimSpace(settings.Text.CustomBaseURL) != "" {
		return true
	}
	if strings.TrimSpace(settings.Text.CustomAPIKey) != "" {
		return true
	}
	if strings.TrimSpace(settings.Image.APIKey) != "" {
		return true
	}
	if strings.TrimSpace(settings.Video.APIKey) != "" {
		return true
	}
	return false
}

func resolveTextConfigFromSettings(settings AppSettings) (*resolvedLLMConfig, error) {
	modelID := strings.TrimSpace(settings.Text.Model)
	if modelID == "" {
		modelID = getDefaultLLMModel()
	}

	if normalizeTextMode(settings.Text.Mode) == textModeCustom {
		customInterface := normalizeTextCustomInterface(settings.Text.CustomInterface)
		customAPIKey := strings.TrimSpace(settings.Text.CustomAPIKey)
		customBaseURL := strings.TrimSpace(settings.Text.CustomBaseURL)
		if customAPIKey == "" {
			return nil, fmt.Errorf("[E_APIKEY_MISSING] 未配置文本处理自定义 API Key：请先在【设置】的“文本”分组中填写")
		}
		if customBaseURL == "" {
			return nil, fmt.Errorf("[E_BASEURL_EMPTY] 未配置文本处理 Base URL：请先在【设置】的“文本”分组中填写")
		}
		return &resolvedLLMConfig{
			Provider: customInterface,
			APIKey:   customAPIKey,
			BaseURL:  customBaseURL,
			ModelID:  modelID,
		}, nil
	}

	keySource := normalizeTextVolcKeySource(settings.Text.VolcKeySource)
	resolvedAPIKey := ""
	switch keySource {
	case textVolcKeySourceVideo:
		resolvedAPIKey = strings.TrimSpace(settings.Video.APIKey)
	case textVolcKeySourceManual:
		resolvedAPIKey = strings.TrimSpace(settings.Text.VolcAPIKey)
	default:
		resolvedAPIKey = strings.TrimSpace(settings.Image.APIKey)
	}
	if resolvedAPIKey == "" {
		switch keySource {
		case textVolcKeySourceVideo:
			return nil, fmt.Errorf("[E_APIKEY_MISSING] 文本处理当前设置为“复用出视频 API Key”，但视频 API Key 尚未填写：请先在【设置】中补全")
		case textVolcKeySourceManual:
			return nil, fmt.Errorf("[E_APIKEY_MISSING] 文本处理当前设置为“手动输入火山引擎 API Key”，但该 Key 尚未填写：请先在【设置】中补全")
		default:
			return nil, fmt.Errorf("[E_APIKEY_MISSING] 文本处理当前设置为“复用出图 API Key”，但出图 API Key 尚未填写：请先在【设置】中补全")
		}
	}

	return &resolvedLLMConfig{
		Provider: "ark_custom",
		APIKey:   resolvedAPIKey,
		BaseURL:  services.DefaultArkBaseURL,
		ModelID:  modelID,
	}, nil
}

func normalizeHelloReply(value string) string {
	trimmed := strings.TrimSpace(value)
	trimmed = strings.Trim(trimmed, "`\"'“”‘’")
	trimmed = strings.TrimSpace(trimmed)
	trimmed = strings.Trim(trimmed, ".,!?;:，。！？；：")
	return strings.ToLower(strings.TrimSpace(trimmed))
}

func (a *App) TestTextProcessing(settings AppSettings) (*TextProviderTestResult, error) {
	cfg, err := resolveTextConfigFromSettings(settings)
	if err != nil {
		return nil, err
	}

	requestText := "hello"
	expectedText := "hello"
	systemPrompt := "You are a text connectivity test assistant. Reply with exactly hello in plain text. Do not add any other words, punctuation, markdown, or explanation."

	startedAt := time.Now()
	reply, err := a.requestPlainTextLLM(cfg.Provider, cfg.APIKey, cfg.BaseURL, cfg.ModelID, systemPrompt, requestText)
	if err != nil {
		return nil, err
	}

	result := &TextProviderTestResult{
		Provider:  cfg.Provider,
		ModelID:   cfg.ModelID,
		Request:   requestText,
		Expected:  expectedText,
		Reply:     strings.TrimSpace(reply),
		Matched:   normalizeHelloReply(reply) == expectedText,
		ElapsedMS: time.Since(startedAt).Milliseconds(),
	}
	return result, nil
}

func entityRefSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "array",
		"items": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":     map[string]interface{}{"type": "string"},
				"name":   map[string]interface{}{"type": "string"},
				"prompt": map[string]interface{}{"type": "string"},
			},
			"required":             []string{"id", "name", "prompt"},
			"additionalProperties": false,
		},
	}
}

func stripMarkdownJSONFence(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```JSON")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
	}
	return strings.TrimSpace(s)
}

func (a *App) requestDecomposeLLM(provider string, apiKey string, baseURL string, modelID string, systemPrompt string, userPrompt string, schema map[string]interface{}) (string, error) {
	switch provider {
	case "ark_default":
		if !a.HasAPIKey() {
			return "", fmt.Errorf("[E_APIKEY_MISSING] 未配置 API Key：当前选择了“全局 Ark（使用设置里的 API Key）”，请先在右上角【设置】填写 API Key")
		}
		return requestWithArkClient(a.volcService.BuildClient(a.GetSavedAPIKey()), modelID, systemPrompt, userPrompt, schema)
	case "ark_custom":
		key := strings.TrimSpace(apiKey)
		if key == "" {
			return "", fmt.Errorf("[E_APIKEY_EMPTY] 自定义 Ark 模式需要填写 API Key")
		}
		url := strings.TrimSpace(baseURL)
		if url == "" {
			url = services.DefaultArkBaseURL
		}
		client := arkruntime.NewClientWithApiKey(
			key,
			arkruntime.WithBaseUrl(url),
		)
		return requestWithArkClient(client, modelID, systemPrompt, userPrompt, schema)
	case "openai_compatible":
		key := strings.TrimSpace(apiKey)
		url := strings.TrimSpace(baseURL)
		if key == "" {
			return "", fmt.Errorf("[E_APIKEY_EMPTY] OpenAI Compatible 模式需要填写 API Key")
		}
		if url == "" {
			return "", fmt.Errorf("[E_BASEURL_EMPTY] OpenAI Compatible 模式需要填写 Base URL")
		}
		return requestWithOpenAICompatible(key, url, modelID, systemPrompt, userPrompt, schema)
	case "claude":
		key := strings.TrimSpace(apiKey)
		url := strings.TrimSpace(baseURL)
		if key == "" {
			return "", fmt.Errorf("[E_APIKEY_EMPTY] Claude 模式需要填写 API Key")
		}
		if url == "" {
			return "", fmt.Errorf("[E_BASEURL_EMPTY] Claude 模式需要填写 Base URL")
		}
		return requestWithClaudeCompatible(key, url, modelID, systemPrompt, userPrompt, schema)
	default:
		return "", fmt.Errorf("unsupported provider: %s", provider)
	}
}

func requestWithArkClient(client *arkruntime.Client, modelID string, systemPrompt string, userPrompt string, schema map[string]interface{}) (string, error) {
	if client == nil {
		return "", fmt.Errorf("LLM 客户端未初始化")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	req := model.CreateChatCompletionRequest{
		Model: modelID,
		Messages: []*model.ChatCompletionMessage{
			{
				Role: "system",
				Content: &model.ChatCompletionMessageContent{
					StringValue: volcengine.String(systemPrompt),
				},
			},
			{
				Role: "user",
				Content: &model.ChatCompletionMessageContent{
					StringValue: volcengine.String(userPrompt),
				},
			},
		},
		Temperature: volcengine.Float32(0.2),
		ResponseFormat: &model.ResponseFormat{
			Type: model.ResponseFormatJSONSchema,
			JSONSchema: &model.ResponseFormatJSONSchemaJSONSchemaParam{
				Name:        "storyboard_decompose",
				Description: "Storyboard decomposition JSON",
				Schema:      schema,
				Strict:      true,
			},
		},
	}

	resp, err := client.CreateChatCompletion(ctx, req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "", fmt.Errorf("[E_LLM_TIMEOUT] LLM 请求超时（Ark, model=%s）", modelID)
		}
		return "", fmt.Errorf("[E_LLM_REQUEST] LLM 请求失败（Ark, model=%s）：%w", modelID, err)
	}
	if len(resp.Choices) == 0 || resp.Choices[0] == nil || resp.Choices[0].Message.Content == nil || resp.Choices[0].Message.Content.StringValue == nil {
		return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（Ark, model=%s）", modelID)
	}
	return strings.TrimSpace(*resp.Choices[0].Message.Content.StringValue), nil
}

func (a *App) requestPlainTextLLM(provider string, apiKey string, baseURL string, modelID string, systemPrompt string, userPrompt string) (string, error) {
	switch provider {
	case "ark_default":
		if !a.HasAPIKey() {
			return "", fmt.Errorf("[E_APIKEY_MISSING] 未配置 API Key：请先在右上角【设置】填写")
		}
		return requestWithArkClientPlainText(a.volcService.BuildClient(a.GetSavedAPIKey()), modelID, systemPrompt, userPrompt)
	case "ark_custom":
		key := strings.TrimSpace(apiKey)
		if key == "" {
			return "", fmt.Errorf("[E_APIKEY_EMPTY] 火山引擎模式需要填写 API Key")
		}
		url := strings.TrimSpace(baseURL)
		if url == "" {
			url = services.DefaultArkBaseURL
		}
		client := arkruntime.NewClientWithApiKey(
			key,
			arkruntime.WithBaseUrl(url),
		)
		return requestWithArkClientPlainText(client, modelID, systemPrompt, userPrompt)
	case "openai_compatible":
		key := strings.TrimSpace(apiKey)
		url := strings.TrimSpace(baseURL)
		if key == "" {
			return "", fmt.Errorf("[E_APIKEY_EMPTY] OpenAI Compatible 模式需要填写 API Key")
		}
		if url == "" {
			return "", fmt.Errorf("[E_BASEURL_EMPTY] OpenAI Compatible 模式需要填写 Base URL")
		}
		return requestWithOpenAICompatiblePlainText(key, url, modelID, systemPrompt, userPrompt)
	case "claude":
		key := strings.TrimSpace(apiKey)
		url := strings.TrimSpace(baseURL)
		if key == "" {
			return "", fmt.Errorf("[E_APIKEY_EMPTY] Claude 模式需要填写 API Key")
		}
		if url == "" {
			return "", fmt.Errorf("[E_BASEURL_EMPTY] Claude 模式需要填写 Base URL")
		}
		return requestWithClaudeCompatiblePlainText(key, url, modelID, systemPrompt, userPrompt)
	default:
		return "", fmt.Errorf("unsupported provider: %s", provider)
	}
}

func requestWithArkClientPlainText(client *arkruntime.Client, modelID string, systemPrompt string, userPrompt string) (string, error) {
	if client == nil {
		return "", fmt.Errorf("LLM 客户端未初始化")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	req := model.CreateChatCompletionRequest{
		Model: modelID,
		Messages: []*model.ChatCompletionMessage{
			{
				Role: "system",
				Content: &model.ChatCompletionMessageContent{
					StringValue: volcengine.String(systemPrompt),
				},
			},
			{
				Role: "user",
				Content: &model.ChatCompletionMessageContent{
					StringValue: volcengine.String(userPrompt),
				},
			},
		},
		Temperature: volcengine.Float32(0),
	}

	resp, err := client.CreateChatCompletion(ctx, req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "", fmt.Errorf("[E_LLM_TIMEOUT] LLM 请求超时（Ark, model=%s）", modelID)
		}
		return "", fmt.Errorf("[E_LLM_REQUEST] LLM 请求失败（Ark, model=%s）：%w", modelID, err)
	}
	if len(resp.Choices) == 0 || resp.Choices[0] == nil || resp.Choices[0].Message.Content == nil || resp.Choices[0].Message.Content.StringValue == nil {
		return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（Ark, model=%s）", modelID)
	}
	return strings.TrimSpace(*resp.Choices[0].Message.Content.StringValue), nil
}

func requestWithOpenAICompatible(apiKey string, baseURL string, modelID string, systemPrompt string, userPrompt string, schema map[string]interface{}) (string, error) {
	type openAIMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	type openAIResponseFormat struct {
		Type       string                 `json:"type"`
		JSONSchema map[string]interface{} `json:"json_schema,omitempty"`
	}
	payload := map[string]interface{}{
		"model": modelID,
		"messages": []openAIMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		"temperature": 0.2,
		"response_format": openAIResponseFormat{
			Type: "json_schema",
			JSONSchema: map[string]interface{}{
				"name":        "storyboard_decompose",
				"description": "Storyboard decomposition JSON",
				"schema":      schema,
				"strict":      true,
			},
		},
	}

	requestBody, _ := json.Marshal(payload)
	endpoint := strings.TrimRight(baseURL, "/") + "/chat/completions"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(requestBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{Timeout: 300 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("[E_LLM_REQUEST] LLM 请求失败（OpenAI Compatible, model=%s）：%w", modelID, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取 LLM 响应失败：%w", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("解析 OpenAI Compatible 响应失败：%w", err)
	}

	if resp.StatusCode >= 300 {
		if errObj, ok := parsed["error"].(map[string]interface{}); ok {
			if msg, ok := errObj["message"].(string); ok && strings.TrimSpace(msg) != "" {
				code := "E_PROVIDER_HTTP"
				switch resp.StatusCode {
				case 401, 403:
					code = "E_HTTP_401"
				case 429:
					code = "E_HTTP_429"
				}
				return "", fmt.Errorf("[%s] 提供方返回错误（HTTP %d）：%s", code, resp.StatusCode, msg)
			}
		}
		code := "E_PROVIDER_HTTP"
		switch resp.StatusCode {
		case 401, 403:
			code = "E_HTTP_401"
		case 429:
			code = "E_HTTP_429"
		}
		return "", fmt.Errorf("[%s] 提供方返回错误：HTTP %d", code, resp.StatusCode)
	}

	choices, ok := parsed["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（OpenAI Compatible, model=%s）", modelID)
	}
	choice, _ := choices[0].(map[string]interface{})
	message, _ := choice["message"].(map[string]interface{})
	contentValue, exists := message["content"]
	if !exists {
		return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（OpenAI Compatible, model=%s）", modelID)
	}

	if text, ok := contentValue.(string); ok {
		return strings.TrimSpace(text), nil
	}
	// Some OpenAI-compatible providers return content parts array.
	if parts, ok := contentValue.([]interface{}); ok {
		var out strings.Builder
		for _, p := range parts {
			partMap, _ := p.(map[string]interface{})
			if partMap == nil {
				continue
			}
			if t, _ := partMap["type"].(string); t == "text" {
				if txt, _ := partMap["text"].(string); txt != "" {
					out.WriteString(txt)
				}
			}
		}
		result := strings.TrimSpace(out.String())
		if result != "" {
			return result, nil
		}
	}

	return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（OpenAI Compatible, model=%s）", modelID)
}

func requestWithOpenAICompatiblePlainJSON(apiKey string, baseURL string, modelID string, systemPrompt string, userPrompt string) (string, error) {
	type openAIMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	payload := map[string]interface{}{
		"model": modelID,
		"messages": []openAIMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		"temperature": 0.2,
	}

	requestBody, _ := json.Marshal(payload)
	endpoint := strings.TrimRight(baseURL, "/") + "/chat/completions"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(requestBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{Timeout: 300 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("[E_LLM_REQUEST] LLM 请求失败（OpenAI Compatible 普通 JSON 回退, model=%s）：%w", modelID, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取 LLM 响应失败：%w", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("解析 OpenAI Compatible 响应失败：%w", err)
	}

	if resp.StatusCode >= 300 {
		if errObj, ok := parsed["error"].(map[string]interface{}); ok {
			if msg, ok := errObj["message"].(string); ok && strings.TrimSpace(msg) != "" {
				code := "E_PROVIDER_HTTP"
				switch resp.StatusCode {
				case 401, 403:
					code = "E_HTTP_401"
				case 429:
					code = "E_HTTP_429"
				}
				return "", fmt.Errorf("[%s] 提供方返回错误（HTTP %d）：%s", code, resp.StatusCode, msg)
			}
		}
		code := "E_PROVIDER_HTTP"
		switch resp.StatusCode {
		case 401, 403:
			code = "E_HTTP_401"
		case 429:
			code = "E_HTTP_429"
		}
		return "", fmt.Errorf("[%s] 提供方返回错误：HTTP %d", code, resp.StatusCode)
	}

	choices, ok := parsed["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（OpenAI Compatible 普通 JSON 回退, model=%s）", modelID)
	}
	choice, _ := choices[0].(map[string]interface{})
	message, _ := choice["message"].(map[string]interface{})
	contentValue, exists := message["content"]
	if !exists {
		return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（OpenAI Compatible 普通 JSON 回退, model=%s）", modelID)
	}

	if text, ok := contentValue.(string); ok {
		return strings.TrimSpace(text), nil
	}
	if parts, ok := contentValue.([]interface{}); ok {
		var out strings.Builder
		for _, p := range parts {
			partMap, _ := p.(map[string]interface{})
			if partMap == nil {
				continue
			}
			if t, _ := partMap["type"].(string); t == "text" {
				if txt, _ := partMap["text"].(string); txt != "" {
					out.WriteString(txt)
				}
			}
		}
		result := strings.TrimSpace(out.String())
		if result != "" {
			return result, nil
		}
	}

	return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（OpenAI Compatible 普通 JSON 回退, model=%s）", modelID)
}

func requestWithOpenAICompatiblePlainText(apiKey string, baseURL string, modelID string, systemPrompt string, userPrompt string) (string, error) {
	type openAIMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	payload := map[string]interface{}{
		"model": modelID,
		"messages": []openAIMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		"temperature": 0,
	}

	requestBody, _ := json.Marshal(payload)
	endpoint := strings.TrimRight(baseURL, "/") + "/chat/completions"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(requestBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{Timeout: 120 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("[E_LLM_REQUEST] LLM 请求失败（OpenAI Compatible, model=%s）：%w", modelID, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取 LLM 响应失败：%w", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("解析 OpenAI Compatible 响应失败：%w", err)
	}

	if resp.StatusCode >= 300 {
		if errObj, ok := parsed["error"].(map[string]interface{}); ok {
			if msg, ok := errObj["message"].(string); ok && strings.TrimSpace(msg) != "" {
				code := "E_PROVIDER_HTTP"
				switch resp.StatusCode {
				case 401, 403:
					code = "E_HTTP_401"
				case 429:
					code = "E_HTTP_429"
				}
				return "", fmt.Errorf("[%s] 提供方返回错误（HTTP %d）：%s", code, resp.StatusCode, msg)
			}
		}
		code := "E_PROVIDER_HTTP"
		switch resp.StatusCode {
		case 401, 403:
			code = "E_HTTP_401"
		case 429:
			code = "E_HTTP_429"
		}
		return "", fmt.Errorf("[%s] 提供方返回错误：HTTP %d", code, resp.StatusCode)
	}

	choices, ok := parsed["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（OpenAI Compatible, model=%s）", modelID)
	}
	choice, _ := choices[0].(map[string]interface{})
	message, _ := choice["message"].(map[string]interface{})
	contentValue, exists := message["content"]
	if !exists {
		return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（OpenAI Compatible, model=%s）", modelID)
	}

	if text, ok := contentValue.(string); ok {
		return strings.TrimSpace(text), nil
	}
	if parts, ok := contentValue.([]interface{}); ok {
		var out strings.Builder
		for _, p := range parts {
			partMap, _ := p.(map[string]interface{})
			if partMap == nil {
				continue
			}
			if t, _ := partMap["type"].(string); t == "text" {
				if txt, _ := partMap["text"].(string); txt != "" {
					out.WriteString(txt)
				}
			}
		}
		result := strings.TrimSpace(out.String())
		if result != "" {
			return result, nil
		}
	}

	return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（OpenAI Compatible, model=%s）", modelID)
}

func requestWithClaudeCompatible(apiKey string, baseURL string, modelID string, systemPrompt string, userPrompt string, schema map[string]interface{}) (string, error) {
	payload := map[string]interface{}{
		"model":       modelID,
		"max_tokens":  4096,
		"temperature": 0.2,
		"system":      systemPrompt + "\n必须调用 storyboard_decompose 工具返回结构化 JSON。",
		"messages": []map[string]interface{}{
			{
				"role":    "user",
				"content": userPrompt,
			},
		},
		"tools": []map[string]interface{}{
			{
				"name":         "storyboard_decompose",
				"description":  "Return storyboard decomposition JSON",
				"input_schema": schema,
			},
		},
		"tool_choice": map[string]interface{}{
			"type": "tool",
			"name": "storyboard_decompose",
		},
	}

	requestBody, _ := json.Marshal(payload)
	endpoint := strings.TrimRight(baseURL, "/") + "/messages"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(requestBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{Timeout: 120 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("[E_LLM_REQUEST] LLM 请求失败（Claude, model=%s）：%w", modelID, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取 Claude 响应失败：%w", err)
	}

	var parsed struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Content []struct {
			Type  string                 `json:"type"`
			Text  string                 `json:"text"`
			Name  string                 `json:"name"`
			Input map[string]interface{} `json:"input"`
		} `json:"content"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("解析 Claude 响应失败：%w", err)
	}

	if resp.StatusCode >= 300 {
		if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
			code := "E_PROVIDER_HTTP"
			switch resp.StatusCode {
			case 401, 403:
				code = "E_HTTP_401"
			case 429:
				code = "E_HTTP_429"
			}
			return "", fmt.Errorf("[%s] 提供方返回错误（HTTP %d）：%s", code, resp.StatusCode, parsed.Error.Message)
		}
		return "", fmt.Errorf("[E_PROVIDER_HTTP] Claude 提供方返回错误（HTTP %d）", resp.StatusCode)
	}

	for _, item := range parsed.Content {
		if item.Type == "tool_use" && item.Name == "storyboard_decompose" && item.Input != nil {
			raw, _ := json.Marshal(item.Input)
			return string(raw), nil
		}
	}
	for _, item := range parsed.Content {
		if item.Type == "text" && strings.TrimSpace(item.Text) != "" {
			return strings.TrimSpace(item.Text), nil
		}
	}

	return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（Claude, model=%s）", modelID)
}

func requestWithClaudeCompatiblePlainText(apiKey string, baseURL string, modelID string, systemPrompt string, userPrompt string) (string, error) {
	payload := map[string]interface{}{
		"model":       modelID,
		"max_tokens":  128,
		"temperature": 0,
		"system":      systemPrompt,
		"messages": []map[string]interface{}{
			{
				"role": "user",
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": userPrompt,
					},
				},
			},
		},
	}

	requestBody, _ := json.Marshal(payload)
	endpoint := strings.TrimRight(baseURL, "/") + "/messages"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(requestBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{Timeout: 120 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("[E_LLM_REQUEST] LLM 请求失败（Claude, model=%s）：%w", modelID, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取 Claude 响应失败：%w", err)
	}

	var parsed struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("解析 Claude 响应失败：%w", err)
	}

	if resp.StatusCode >= 300 {
		if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
			code := "E_PROVIDER_HTTP"
			switch resp.StatusCode {
			case 401, 403:
				code = "E_HTTP_401"
			case 429:
				code = "E_HTTP_429"
			}
			return "", fmt.Errorf("[%s] 提供方返回错误（HTTP %d）：%s", code, resp.StatusCode, parsed.Error.Message)
		}
		return "", fmt.Errorf("[E_PROVIDER_HTTP] Claude 提供方返回错误（HTTP %d）", resp.StatusCode)
	}

	var out strings.Builder
	for _, item := range parsed.Content {
		if item.Type == "text" && strings.TrimSpace(item.Text) != "" {
			out.WriteString(item.Text)
		}
	}
	result := strings.TrimSpace(out.String())
	if result != "" {
		return result, nil
	}

	return "", fmt.Errorf("[E_LLM_EMPTY] LLM 返回为空（Claude, model=%s）", modelID)
}

func loadCatalogMap(projectID uint) map[string]models.AssetCatalog {
	var catalogs []models.AssetCatalog
	models.DB.Preload("Versions", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at asc")
	}).Where("project_id = ?", projectID).Find(&catalogs)
	out := make(map[string]models.AssetCatalog, len(catalogs))
	for _, c := range catalogs {
		key := c.AssetType + ":" + c.AssetCode
		out[key] = c
	}
	return out
}

func chooseActiveCatalogVersionModel(versions []models.AssetVersion) *models.AssetVersion {
	if len(versions) == 0 {
		return nil
	}
	for i := len(versions) - 1; i >= 0; i-- {
		if versions[i].IsGood {
			v := versions[i]
			return &v
		}
	}
	v := versions[len(versions)-1]
	return &v
}

func autoSplitFirstPart(content string) string {
	parts := splitBySentence(content)
	if len(parts) <= 1 {
		runes := []rune(content)
		mid := len(runes) / 2
		return strings.TrimSpace(string(runes[:mid]))
	}
	mid := len(parts) / 2
	return strings.TrimSpace(strings.Join(parts[:mid], "。"))
}

func autoSplitSecondPart(content string) string {
	parts := splitBySentence(content)
	if len(parts) <= 1 {
		runes := []rune(content)
		mid := len(runes) / 2
		return strings.TrimSpace(string(runes[mid:]))
	}
	mid := len(parts) / 2
	return strings.TrimSpace(strings.Join(parts[mid:], "。"))
}

func splitBySentence(s string) []string {
	segments := strings.FieldsFunc(strings.TrimSpace(s), func(r rune) bool {
		return r == '。' || r == '！' || r == '？' || r == '\n'
	})
	out := make([]string, 0, len(segments))
	for _, seg := range segments {
		seg = strings.TrimSpace(seg)
		if seg != "" {
			out = append(out, seg)
		}
	}
	return out
}

func csvBytesToMarkdown(b []byte, comma rune) (string, error) {
	reader := csv.NewReader(bytes.NewReader(b))
	reader.Comma = comma
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return "", err
	}
	if len(records) == 0 {
		return "", nil
	}
	maxCols := 0
	for _, row := range records {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	for i := range records {
		for len(records[i]) < maxCols {
			records[i] = append(records[i], "")
		}
	}

	var sb strings.Builder
	writeRow := func(row []string) {
		sb.WriteString("|")
		for _, cell := range row {
			cell = strings.ReplaceAll(strings.TrimSpace(cell), "\n", " ")
			cell = strings.ReplaceAll(cell, "|", "\\|")
			sb.WriteString(" " + cell + " |")
		}
		sb.WriteString("\n")
	}

	writeRow(records[0])
	sb.WriteString("|")
	for i := 0; i < maxCols; i++ {
		sb.WriteString(" --- |")
	}
	sb.WriteString("\n")
	for i := 1; i < len(records); i++ {
		writeRow(records[i])
	}
	return sb.String(), nil
}

type xlsxWorkbook struct {
	Sheets []xlsxSheet `xml:"sheets>sheet"`
}

type xlsxSheet struct {
	Name string `xml:"name,attr"`
	ID   string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
}

type xlsxRels struct {
	Relationships []xlsxRel `xml:"Relationship"`
}

type xlsxRel struct {
	ID     string `xml:"Id,attr"`
	Target string `xml:"Target,attr"`
}

type xlsxSharedStrings struct {
	Items []xlsxSI `xml:"si"`
}

type xlsxSI struct {
	T string    `xml:"t"`
	R []xlsxRun `xml:"r"`
}

type xlsxRun struct {
	T string `xml:"t"`
}

type xlsxWorksheet struct {
	Rows []xlsxRow `xml:"sheetData>row"`
}

type xlsxRow struct {
	Cells []xlsxCell `xml:"c"`
}

type xlsxCell struct {
	Ref string         `xml:"r,attr"`
	T   string         `xml:"t,attr"`
	V   string         `xml:"v"`
	IS  *xlsxInlineStr `xml:"is"`
}

type xlsxInlineStr struct {
	T string    `xml:"t"`
	R []xlsxRun `xml:"r"`
}

func xlsxToMarkdown(filePath string) (string, error) {
	zr, err := zip.OpenReader(filePath)
	if err != nil {
		return "", err
	}
	defer zr.Close()

	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}

	workbookData, err := readZipFile(files["xl/workbook.xml"])
	if err != nil {
		return "", fmt.Errorf("invalid xlsx workbook: %w", err)
	}
	var wb xlsxWorkbook
	if err := xml.Unmarshal(workbookData, &wb); err != nil {
		return "", err
	}
	if len(wb.Sheets) == 0 {
		return "", fmt.Errorf("xlsx has no sheet")
	}

	relsData, err := readZipFile(files["xl/_rels/workbook.xml.rels"])
	if err != nil {
		return "", err
	}
	var rels xlsxRels
	if err := xml.Unmarshal(relsData, &rels); err != nil {
		return "", err
	}
	relMap := map[string]string{}
	for _, rel := range rels.Relationships {
		relMap[rel.ID] = rel.Target
	}

	target := relMap[wb.Sheets[0].ID]
	if target == "" {
		return "", fmt.Errorf("cannot find first sheet")
	}
	sheetPath := path.Clean("xl/" + target)
	sheetData, err := readZipFile(files[sheetPath])
	if err != nil {
		return "", err
	}

	shared := []string{}
	if ssFile, ok := files["xl/sharedStrings.xml"]; ok {
		ssData, err := readZipFile(ssFile)
		if err == nil {
			var sst xlsxSharedStrings
			if xml.Unmarshal(ssData, &sst) == nil {
				for _, si := range sst.Items {
					if si.T != "" {
						shared = append(shared, si.T)
						continue
					}
					var b strings.Builder
					for _, run := range si.R {
						b.WriteString(run.T)
					}
					shared = append(shared, b.String())
				}
			}
		}
	}

	var ws xlsxWorksheet
	if err := xml.Unmarshal(sheetData, &ws); err != nil {
		return "", err
	}

	type rowData struct {
		cols map[int]string
	}
	rows := map[int]rowData{}
	maxRow := 0
	maxCol := 0

	for rowIdx, row := range ws.Rows {
		r := rowIdx + 1
		entry := rowData{cols: map[int]string{}}
		for _, cell := range row.Cells {
			col := excelColIndex(cell.Ref)
			if col < 0 {
				continue
			}
			val := strings.TrimSpace(cell.V)
			switch cell.T {
			case "s":
				idx, _ := strconv.Atoi(val)
				if idx >= 0 && idx < len(shared) {
					val = shared[idx]
				}
			case "inlineStr":
				if cell.IS != nil {
					if cell.IS.T != "" {
						val = cell.IS.T
					} else {
						var b strings.Builder
						for _, run := range cell.IS.R {
							b.WriteString(run.T)
						}
						val = b.String()
					}
				}
			}
			entry.cols[col] = strings.TrimSpace(val)
			if col > maxCol {
				maxCol = col
			}
		}
		rows[r] = entry
		if r > maxRow {
			maxRow = r
		}
	}
	if maxRow == 0 {
		return "", nil
	}

	table := make([][]string, 0, maxRow)
	for i := 1; i <= maxRow; i++ {
		row := make([]string, maxCol+1)
		if v, ok := rows[i]; ok {
			for c := 0; c <= maxCol; c++ {
				row[c] = strings.TrimSpace(v.cols[c])
			}
		}
		table = append(table, row)
	}

	var b strings.Builder
	writeRow := func(row []string) {
		b.WriteString("|")
		for _, cell := range row {
			cell = strings.ReplaceAll(strings.TrimSpace(cell), "\n", " ")
			cell = strings.ReplaceAll(cell, "|", "\\|")
			b.WriteString(" " + cell + " |")
		}
		b.WriteString("\n")
	}
	writeRow(table[0])
	b.WriteString("|")
	for i := 0; i <= maxCol; i++ {
		b.WriteString(" --- |")
	}
	b.WriteString("\n")
	for i := 1; i < len(table); i++ {
		writeRow(table[i])
	}
	return b.String(), nil
}

func readZipFile(f *zip.File) ([]byte, error) {
	if f == nil {
		return nil, fmt.Errorf("file not found in zip")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func excelColIndex(ref string) int {
	if ref == "" {
		return -1
	}
	letters := make([]rune, 0, len(ref))
	for _, r := range ref {
		if r >= 'A' && r <= 'Z' {
			letters = append(letters, r)
			continue
		}
		if r >= 'a' && r <= 'z' {
			letters = append(letters, r-32)
			continue
		}
		break
	}
	if len(letters) == 0 {
		return -1
	}
	col := 0
	for _, r := range letters {
		col = col*26 + int(r-'A'+1)
	}
	return col - 1
}
