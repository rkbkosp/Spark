package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"seedance-client/config"
	"seedance-client/models"
	"seedance-client/services"

	"github.com/google/uuid"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"github.com/volcengine/volcengine-go-sdk/volcengine"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"gorm.io/gorm"

	_ "image/png"
)

// App struct holds application state
type App struct {
	ctx         context.Context
	volcService *services.VolcEngineService
}

const eventTakeUpdated = "spark:take-updated"

const (
	maxFrameImageDimension = 1536
	maxFrameImageBytes     = 5 * 1024 * 1024
)

type encodedImageCacheEntry struct {
	ModTimeUnixNano int64
	Size            int64
	DataURL         string
}

var encodedImageCache sync.Map

const (
	settingLegacyArkAPIKey     = "ark_api_key"
	settingImageArkAPIKey      = "image_ark_api_key"
	settingVideoArkAPIKey      = "video_ark_api_key"
	settingTextMode            = "text_mode"
	settingTextModel           = "text_model"
	settingTextVolcKeySource   = "text_volc_key_source"
	settingTextVolcAPIKey      = "text_volc_api_key"
	settingTextCustomInterface = "text_custom_interface"
	settingTextCustomBaseURL   = "text_custom_base_url"
	settingTextCustomAPIKey    = "text_custom_api_key"
	textModeVolcengine         = "volcengine"
	textModeCustom             = "custom"
	textVolcKeySourceImage     = "image"
	textVolcKeySourceVideo     = "video"
	textVolcKeySourceManual    = "manual"
	textCustomInterfaceOpenAI  = "openai_compatible"
	textCustomInterfaceClaude  = "claude"
)

type ProviderAPISettings struct {
	APIKey string `json:"api_key"`
}

type TextAPISettings struct {
	Mode            string `json:"mode"`
	Model           string `json:"model"`
	VolcKeySource   string `json:"volc_key_source"`
	VolcAPIKey      string `json:"volc_api_key"`
	CustomInterface string `json:"custom_interface"`
	CustomBaseURL   string `json:"custom_base_url"`
	CustomAPIKey    string `json:"custom_api_key"`
}

type AppSettings struct {
	Text  TextAPISettings     `json:"text"`
	Image ProviderAPISettings `json:"image"`
	Video ProviderAPISettings `json:"video"`
}

func (a *App) requireAPIKey() error {
	if a.HasAPIKey() {
		return nil
	}
	return fmt.Errorf("[E_APIKEY_MISSING] 未配置 API Key：请点击右上角【设置】填写 API Key 后再重试")
}

func normalizeTextMode(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case textModeCustom:
		return textModeCustom
	default:
		return textModeVolcengine
	}
}

func normalizeTextVolcKeySource(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case textVolcKeySourceVideo:
		return textVolcKeySourceVideo
	case textVolcKeySourceManual:
		return textVolcKeySourceManual
	default:
		return textVolcKeySourceImage
	}
}

func normalizeTextCustomInterface(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case textCustomInterfaceClaude:
		return textCustomInterfaceClaude
	default:
		return textCustomInterfaceOpenAI
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.volcService = services.NewVolcEngineService()
	services.RegisterTakeUpdatedEmitter(a.emitTakeUpdated)

	// Load saved API key from database
	apiKey := a.GetSavedAPIKey()
	if apiKey != "" {
		a.volcService.SetAPIKey(apiKey)
	}
}

func (a *App) emitTakeUpdated(takeID uint) {
	if a.ctx == nil || takeID == 0 {
		return
	}

	var take models.Take
	if err := models.DB.First(&take, takeID).Error; err != nil {
		return
	}

	wailsRuntime.EventsEmit(a.ctx, eventTakeUpdated, takeToResponse(&take))
}

// ============================================================
// Settings
// ============================================================

func (a *App) getRawSettingValue(key string) string {
	var setting models.Setting
	if err := models.DB.Where("`key` = ?", key).First(&setting).Error; err != nil {
		return ""
	}
	return strings.TrimSpace(setting.Value)
}

func (a *App) getLegacyAPIKey() string {
	return firstNonEmpty(a.getRawSettingValue(settingLegacyArkAPIKey), os.Getenv("ARK_API_KEY"))
}

func (a *App) getImageAPIKey() string {
	return firstNonEmpty(a.getRawSettingValue(settingImageArkAPIKey), a.getLegacyAPIKey())
}

func (a *App) getVideoAPIKey() string {
	return firstNonEmpty(a.getRawSettingValue(settingVideoArkAPIKey), a.getLegacyAPIKey())
}

func (a *App) requireImageAPIKey() error {
	if strings.TrimSpace(a.getImageAPIKey()) != "" {
		return nil
	}
	return fmt.Errorf("[E_APIKEY_MISSING] 未配置出图 API Key：请在【设置】里填写“出图 / 火山引擎 API Key”后再重试")
}

func (a *App) requireVideoAPIKey() error {
	if strings.TrimSpace(a.getVideoAPIKey()) != "" {
		return nil
	}
	return fmt.Errorf("[E_APIKEY_MISSING] 未配置视频 API Key：请在【设置】里填写“出视频 / 火山引擎 API Key”后再重试")
}

func (a *App) getAppSettingsData() AppSettings {
	settings := AppSettings{
		Text: TextAPISettings{
			Mode:            normalizeTextMode(a.getRawSettingValue(settingTextMode)),
			Model:           strings.TrimSpace(a.getRawSettingValue(settingTextModel)),
			VolcKeySource:   normalizeTextVolcKeySource(a.getRawSettingValue(settingTextVolcKeySource)),
			VolcAPIKey:      strings.TrimSpace(a.getRawSettingValue(settingTextVolcAPIKey)),
			CustomInterface: normalizeTextCustomInterface(a.getRawSettingValue(settingTextCustomInterface)),
			CustomBaseURL:   strings.TrimSpace(a.getRawSettingValue(settingTextCustomBaseURL)),
			CustomAPIKey:    strings.TrimSpace(a.getRawSettingValue(settingTextCustomAPIKey)),
		},
		Image: ProviderAPISettings{
			APIKey: a.getImageAPIKey(),
		},
		Video: ProviderAPISettings{
			APIKey: a.getVideoAPIKey(),
		},
	}
	if settings.Text.Model == "" {
		settings.Text.Model = getDefaultLLMModel()
	}
	return settings
}

func saveSettingTx(tx *gorm.DB, key string, value string) error {
	return tx.Where("`key` = ?", key).Assign(models.Setting{Value: value}).FirstOrCreate(&models.Setting{Key: key}).Error
}

func (a *App) syncDefaultVolcClient() {
	if a.volcService == nil {
		return
	}
	a.volcService.SetAPIKey(a.GetSavedAPIKey())
}

// GetAppSettings returns the grouped provider settings used by the project page.
func (a *App) GetAppSettings() (*AppSettings, error) {
	settings := a.getAppSettingsData()
	return &settings, nil
}

// UpdateAppSettings saves the grouped provider settings.
func (a *App) UpdateAppSettings(settings AppSettings) error {
	if a.volcService == nil {
		return fmt.Errorf("[E_SERVICE_NOT_READY] 服务尚未初始化，请重启应用后再试")
	}

	textMode := normalizeTextMode(settings.Text.Mode)
	textModel := strings.TrimSpace(settings.Text.Model)
	textVolcKeySource := normalizeTextVolcKeySource(settings.Text.VolcKeySource)
	textVolcAPIKey := strings.TrimSpace(settings.Text.VolcAPIKey)
	textCustomInterface := normalizeTextCustomInterface(settings.Text.CustomInterface)
	textCustomBaseURL := strings.TrimSpace(settings.Text.CustomBaseURL)
	textCustomAPIKey := strings.TrimSpace(settings.Text.CustomAPIKey)
	imageAPIKey := strings.TrimSpace(settings.Image.APIKey)
	videoAPIKey := strings.TrimSpace(settings.Video.APIKey)
	legacyAPIKey := ""
	if imageAPIKey != "" && imageAPIKey == videoAPIKey {
		legacyAPIKey = imageAPIKey
	}

	tx := models.DB.Begin()
	if tx.Error != nil {
		return fmt.Errorf("[E_DB_WRITE] 保存设置失败：%w", tx.Error)
	}

	if err := saveSettingTx(tx, settingTextMode, textMode); err != nil {
		tx.Rollback()
		return fmt.Errorf("[E_DB_WRITE] 保存文本模式失败：%w", err)
	}
	if err := saveSettingTx(tx, settingTextModel, textModel); err != nil {
		tx.Rollback()
		return fmt.Errorf("[E_DB_WRITE] 保存文本模型失败：%w", err)
	}
	if err := saveSettingTx(tx, settingTextVolcKeySource, textVolcKeySource); err != nil {
		tx.Rollback()
		return fmt.Errorf("[E_DB_WRITE] 保存文本火山引擎 Key 来源失败：%w", err)
	}
	if err := saveSettingTx(tx, settingTextVolcAPIKey, textVolcAPIKey); err != nil {
		tx.Rollback()
		return fmt.Errorf("[E_DB_WRITE] 保存文本火山引擎 Key 失败：%w", err)
	}
	if err := saveSettingTx(tx, settingTextCustomInterface, textCustomInterface); err != nil {
		tx.Rollback()
		return fmt.Errorf("[E_DB_WRITE] 保存文本自定义接口失败：%w", err)
	}
	if err := saveSettingTx(tx, settingTextCustomBaseURL, textCustomBaseURL); err != nil {
		tx.Rollback()
		return fmt.Errorf("[E_DB_WRITE] 保存文本 Base URL 失败：%w", err)
	}
	if err := saveSettingTx(tx, settingTextCustomAPIKey, textCustomAPIKey); err != nil {
		tx.Rollback()
		return fmt.Errorf("[E_DB_WRITE] 保存文本自定义 API Key 失败：%w", err)
	}
	if err := saveSettingTx(tx, settingImageArkAPIKey, imageAPIKey); err != nil {
		tx.Rollback()
		return fmt.Errorf("[E_DB_WRITE] 保存出图 API Key 失败：%w", err)
	}
	if err := saveSettingTx(tx, settingVideoArkAPIKey, videoAPIKey); err != nil {
		tx.Rollback()
		return fmt.Errorf("[E_DB_WRITE] 保存视频 API Key 失败：%w", err)
	}
	if err := saveSettingTx(tx, settingLegacyArkAPIKey, legacyAPIKey); err != nil {
		tx.Rollback()
		return fmt.Errorf("[E_DB_WRITE] 保存兼容 API Key 失败：%w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("[E_DB_WRITE] 保存设置失败：%w", err)
	}

	a.syncDefaultVolcClient()
	return nil
}

// GetSavedAPIKey retrieves a legacy-compatible API key from database or environment.
func (a *App) GetSavedAPIKey() string {
	return firstNonEmpty(a.getImageAPIKey(), a.getVideoAPIKey(), a.getLegacyAPIKey())
}

// UpdateAPIKey saves a legacy-compatible unified API key and updates both image/video settings.
func (a *App) UpdateAPIKey(apiKey string) error {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return fmt.Errorf("[E_APIKEY_EMPTY] API Key 不能为空")
	}
	return a.UpdateAppSettings(AppSettings{
		Text:  a.getAppSettingsData().Text,
		Image: ProviderAPISettings{APIKey: key},
		Video: ProviderAPISettings{APIKey: key},
	})
}

// HasAPIKey checks if an API key is configured
func (a *App) HasAPIKey() bool {
	return a.GetSavedAPIKey() != ""
}

// ============================================================
// Projects
// ============================================================

// ProjectStats holds aggregated statistics
type ProjectStats struct {
	TotalVideos     int            `json:"total_videos"`
	TotalTokenUsage int            `json:"total_token_usage"`
	TotalCost       float64        `json:"total_cost"`
	TotalSavings    float64        `json:"total_savings"`
	ModelVideoCount map[string]int `json:"model_video_count"`
}

// ProjectsData is the response for the projects list page
type ProjectsData struct {
	Projects []models.Project `json:"projects"`
	Stats    ProjectStats     `json:"stats"`
}

// GetProjects returns all projects with stats
func (a *App) GetProjects() (*ProjectsData, error) {
	var projects []models.Project
	models.DB.Order("created_at desc").Find(&projects)

	type statsRow struct {
		ModelID       string
		ServiceTier   string
		GenerateAudio bool
		VideoCount    int
		TokenUsage    int
	}

	var rows []statsRow
	models.DB.Model(&models.Take{}).
		Select("model_id, service_tier, generate_audio, COUNT(*) AS video_count, COALESCE(SUM(token_usage), 0) AS token_usage").
		Where("status = ?", "Succeeded").
		Group("model_id, service_tier, generate_audio").
		Scan(&rows)

	modelVideoCount := make(map[string]int)
	var totalTokenUsage int
	var totalVideos int
	var totalCost float64
	var totalSavings float64

	for _, row := range rows {
		modelVideoCount[row.ModelID] += row.VideoCount
		totalVideos += row.VideoCount
		totalTokenUsage += row.TokenUsage
		pricePerMillion := config.GetPricePerMillion(row.ModelID, row.ServiceTier, row.GenerateAudio)
		cost := (float64(row.TokenUsage) / 1000000.0) * pricePerMillion
		totalCost += cost
		platformPrice := config.GetPlatformPrice(row.ModelID) * float64(row.VideoCount)
		totalSavings += (platformPrice - cost)
	}

	return &ProjectsData{
		Projects: projects,
		Stats: ProjectStats{
			TotalVideos:     totalVideos,
			TotalTokenUsage: totalTokenUsage,
			TotalCost:       totalCost,
			TotalSavings:    totalSavings,
			ModelVideoCount: modelVideoCount,
		},
	}, nil
}

// CreateProjectParams holds parameters for creating a project
type CreateProjectParams struct {
	Name         string `json:"name"`
	ModelVersion string `json:"model_version"` // "v1.x" or "v2.0"
	AspectRatio  string `json:"aspect_ratio"`  // fixed at project creation
}

// CreateProject creates a new project with a model version
func (a *App) CreateProject(params CreateProjectParams) error {
	name := strings.TrimSpace(params.Name)
	if name == "" {
		return fmt.Errorf("项目名称不能为空")
	}
	if params.ModelVersion == "" {
		params.ModelVersion = models.ModelVersionV1
	}
	if params.AspectRatio == "" {
		params.AspectRatio = "16:9"
	}
	if !models.IsValidModelVersion(params.ModelVersion) {
		return fmt.Errorf("不支持的模型版本：%s", params.ModelVersion)
	}
	if err := models.DB.Create(&models.Project{
		Name:         name,
		ModelVersion: params.ModelVersion,
		AspectRatio:  params.AspectRatio,
	}).Error; err != nil {
		return fmt.Errorf("创建项目失败：%w", err)
	}
	return nil
}

// GetModelVersions returns the available model versions for project creation
func (a *App) GetModelVersions() []map[string]string {
	return []map[string]string{
		{"value": models.ModelVersionV2, "label": "Seedance 2.0", "description": "Next-gen model (coming soon)"},
		{"value": models.ModelVersionV1, "label": "Seedance 1.5 & earlier", "description": "Current stable models"},
	}
}

// DeleteProject deletes a project by ID
func (a *App) DeleteProject(id uint) error {
	if id == 0 {
		return fmt.Errorf("项目 ID 不能为空")
	}
	return models.DB.Transaction(func(tx *gorm.DB) error {
		var p models.Project
		if err := tx.First(&p, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("项目不存在")
			}
			return fmt.Errorf("查询项目失败：%w", err)
		}

		var storyboardIDs []uint
		if err := tx.Model(&models.Storyboard{}).
			Where("project_id = ?", id).
			Pluck("id", &storyboardIDs).Error; err != nil {
			return fmt.Errorf("查询项目分镜失败：%w", err)
		}
		if len(storyboardIDs) > 0 {
			if err := tx.Where("storyboard_id IN ?", storyboardIDs).Delete(&models.ShotFrameVersion{}).Error; err != nil {
				return fmt.Errorf("删除分镜帧失败：%w", err)
			}
			if err := tx.Where("storyboard_id IN ?", storyboardIDs).Delete(&models.Take{}).Error; err != nil {
				return fmt.Errorf("删除项目 Take 失败：%w", err)
			}
		}

		var catalogIDs []uint
		if err := tx.Model(&models.AssetCatalog{}).
			Where("project_id = ?", id).
			Pluck("id", &catalogIDs).Error; err != nil {
			return fmt.Errorf("查询项目资产失败：%w", err)
		}
		if len(catalogIDs) > 0 {
			if err := tx.Where("catalog_id IN ?", catalogIDs).Delete(&models.AssetVersion{}).Error; err != nil {
				return fmt.Errorf("删除资产版本失败：%w", err)
			}
		}

		if err := tx.Where("project_id = ?", id).Delete(&models.Storyboard{}).Error; err != nil {
			return fmt.Errorf("删除项目分镜失败：%w", err)
		}
		if err := tx.Where("project_id = ?", id).Delete(&models.AssetCatalog{}).Error; err != nil {
			return fmt.Errorf("删除项目资产失败：%w", err)
		}
		if err := tx.Delete(&p).Error; err != nil {
			return fmt.Errorf("删除项目失败：%w", err)
		}
		return nil
	})
}

// ============================================================
// Project Detail types
// ============================================================

// TakeResponse is the JSON-friendly take structure
type TakeResponse struct {
	ID                 uint      `json:"id"`
	StoryboardID       uint      `json:"storyboard_id"`
	Prompt             string    `json:"prompt"`
	FirstFramePath     string    `json:"first_frame_path"`
	LastFramePath      string    `json:"last_frame_path"`
	ModelID            string    `json:"model_id"`
	Ratio              string    `json:"ratio"`
	Duration           int       `json:"duration"`
	GenerateAudio      bool      `json:"generate_audio"`
	TaskID             string    `json:"task_id"`
	Status             string    `json:"status"`
	VideoURL           string    `json:"video_url"`
	LastFrameURL       string    `json:"last_frame_url"`
	LocalVideoPath     string    `json:"local_video_path"`
	LocalLastFramePath string    `json:"local_last_frame_path"`
	DownloadStatus     string    `json:"download_status"`
	ServiceTier        string    `json:"service_tier"`
	TokenUsage         int       `json:"token_usage"`
	ExpiresAfter       int64     `json:"expires_after"`
	IsGood             bool      `json:"is_good"`
	ChainFromPrev      bool      `json:"chain_from_prev"`
	GenerationMode     string    `json:"generation_mode"`
	CreatedAt          time.Time `json:"created_at"`
}

func takeToResponse(take *models.Take) TakeResponse {
	return TakeResponse{
		ID:                 take.ID,
		StoryboardID:       take.StoryboardID,
		Prompt:             take.Prompt,
		FirstFramePath:     take.FirstFramePath,
		LastFramePath:      take.LastFramePath,
		ModelID:            take.ModelID,
		Ratio:              take.Ratio,
		Duration:           take.Duration,
		GenerateAudio:      take.GenerateAudio,
		TaskID:             take.TaskID,
		Status:             take.Status,
		VideoURL:           services.GetEffectiveVideoURL(take),
		LastFrameURL:       services.GetEffectiveLastFrameURL(take),
		LocalVideoPath:     take.LocalVideoPath,
		LocalLastFramePath: take.LocalLastFramePath,
		DownloadStatus:     take.DownloadStatus,
		ServiceTier:        take.ServiceTier,
		TokenUsage:         take.TokenUsage,
		ExpiresAfter:       take.ExpiresAfter,
		IsGood:             take.IsGood,
		ChainFromPrev:      take.ChainFromPrev,
		GenerationMode:     take.GenerationMode,
		CreatedAt:          take.CreatedAt,
	}
}

// StoryboardData is the JSON-friendly storyboard structure
type StoryboardData struct {
	ID         uint           `json:"id"`
	ProjectID  uint           `json:"project_id"`
	Takes      []TakeResponse `json:"takes"`
	CreatedAt  time.Time      `json:"created_at"`
	ActiveTake *TakeResponse  `json:"active_take"`
}

// ProjectDetail is the project with storyboards
type ProjectDetail struct {
	ID           uint             `json:"id"`
	Name         string           `json:"name"`
	ModelVersion string           `json:"model_version"`
	AspectRatio  string           `json:"aspect_ratio"`
	CreatedAt    time.Time        `json:"created_at"`
	Storyboards  []StoryboardData `json:"storyboards"`
}

// ProjectDetailData is the response for the project detail page
type ProjectDetailData struct {
	Project              ProjectDetail  `json:"project"`
	Models               []config.Model `json:"models"`
	AudioSupportedModels []string       `json:"audio_supported_models"`
}

// GetProject returns project detail with storyboards and takes
func (a *App) GetProject(id uint) (*ProjectDetailData, error) {
	startedAt := time.Now()
	defer logPerf("project.open", startedAt, "project_id", id)

	var project models.Project
	err := models.DB.Preload("Storyboards", func(db *gorm.DB) *gorm.DB {
		return db.Order("id asc")
	}).Preload("Storyboards.Takes", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at asc")
	}).First(&project, id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("项目不存在")
		}
		return nil, fmt.Errorf("加载项目失败：%w", err)
	}

	var storyboards []StoryboardData
	for _, sb := range project.Storyboards {
		var takes []TakeResponse
		for i := range sb.Takes {
			takes = append(takes, takeToResponse(&sb.Takes[i]))
		}

		sbData := StoryboardData{
			ID:        sb.ID,
			ProjectID: sb.ProjectID,
			Takes:     takes,
			CreatedAt: sb.CreatedAt,
		}

		// Calculate active take: Good Take (latest) > Latest Created
		if len(takes) > 0 {
			var bestTake *TakeResponse
			for j := len(takes) - 1; j >= 0; j-- {
				if takes[j].IsGood {
					t := takes[j]
					bestTake = &t
					break
				}
			}
			if bestTake == nil {
				t := takes[len(takes)-1]
				bestTake = &t
			}
			sbData.ActiveTake = bestTake
		}

		storyboards = append(storyboards, sbData)
	}

	// Determine model version, default to v1.x for backward compatibility
	modelVersion := project.ModelVersion
	if modelVersion == "" {
		modelVersion = models.ModelVersionV1
	}
	aspectRatio := project.AspectRatio
	if aspectRatio == "" {
		aspectRatio = "16:9"
	}

	return &ProjectDetailData{
		Project: ProjectDetail{
			ID:           project.ID,
			Name:         project.Name,
			ModelVersion: modelVersion,
			AspectRatio:  aspectRatio,
			CreatedAt:    project.CreatedAt,
			Storyboards:  storyboards,
		},
		Models:               config.GetModels(),
		AudioSupportedModels: config.GetAudioSupportedModelIDs(),
	}, nil
}

// ============================================================
// Storyboards
// ============================================================

// CreateStoryboardParams holds parameters for creating a storyboard
type CreateStoryboardParams struct {
	ProjectID      uint   `json:"project_id"`
	Prompt         string `json:"prompt"`
	ModelID        string `json:"model_id"`
	Ratio          string `json:"ratio"`
	Duration       int    `json:"duration"`
	GenerateAudio  bool   `json:"generate_audio"`
	ServiceTier    string `json:"service_tier"`
	ExpiresAfter   int64  `json:"execution_expires_after"`
	FirstFramePath string `json:"first_frame_path"`
	LastFramePath  string `json:"last_frame_path"`
	ChainFromPrev  bool   `json:"chain_from_prev"`
	GenerationMode string `json:"generation_mode"`
}

// CreateStoryboard creates a new storyboard with initial take
func (a *App) CreateStoryboard(params CreateStoryboardParams) error {
	if params.ProjectID == 0 {
		return fmt.Errorf("project_id 不能为空")
	}
	if err := os.MkdirAll(config.UploadsDir(), 0755); err != nil {
		return fmt.Errorf("创建上传目录失败：%w", err)
	}

	if params.ServiceTier == "" {
		params.ServiceTier = "standard"
	}
	if params.GenerationMode == "" {
		params.GenerationMode = "standard"
	}

	var project models.Project
	if err := models.DB.First(&project, params.ProjectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("项目不存在")
		}
		return fmt.Errorf("查询项目失败：%w", err)
	}

	projectRatio := strings.TrimSpace(params.Ratio)
	if projectRatio == "" {
		if strings.TrimSpace(project.AspectRatio) != "" {
			projectRatio = project.AspectRatio
		}
	}
	if projectRatio == "" {
		projectRatio = "16:9"
	}
	if strings.TrimSpace(project.AspectRatio) != "" && projectRatio != project.AspectRatio {
		return fmt.Errorf("项目比例已锁定为 %s，无法使用 %s", project.AspectRatio, projectRatio)
	}

	if params.Duration != 0 && params.Duration != 5 && params.Duration != 10 {
		return fmt.Errorf("不支持的时长：%d（仅支持 5 或 10 秒）", params.Duration)
	}

	tx := models.DB.Begin()
	if tx.Error != nil {
		return fmt.Errorf("数据库事务启动失败：%w", tx.Error)
	}

	storyboard := models.Storyboard{ProjectID: params.ProjectID, CreatedAt: time.Now()}
	if err := tx.Create(&storyboard).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("创建分镜失败：%w", err)
	}

	take := models.Take{
		StoryboardID:   storyboard.ID,
		Prompt:         params.Prompt,
		ModelID:        params.ModelID,
		Ratio:          projectRatio,
		Duration:       params.Duration,
		GenerateAudio:  params.GenerateAudio,
		ServiceTier:    params.ServiceTier,
		ChainFromPrev:  params.ChainFromPrev,
		GenerationMode: params.GenerationMode,
		Status:         "Draft",
		CreatedAt:      time.Now(),
	}

	if params.ServiceTier == "flex" {
		if params.ExpiresAfter > 0 {
			take.ExpiresAfter = params.ExpiresAfter
		} else {
			take.ExpiresAfter = 86400
		}
	} else {
		take.ExpiresAfter = 0
	}

	// Use file paths directly (files already saved via SelectImageFile)
	if params.FirstFramePath != "" {
		take.FirstFramePath = params.FirstFramePath
	}
	if params.LastFramePath != "" {
		take.LastFramePath = params.LastFramePath
	}

	if err := tx.Create(&take).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("创建 Take 失败：%w", err)
	}
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("保存分镜失败：%w", err)
	}
	return nil
}

// DeleteStoryboard deletes a storyboard and returns its project ID
func (a *App) DeleteStoryboard(id uint) (uint, error) {
	var sb models.Storyboard
	if err := models.DB.First(&sb, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, fmt.Errorf("分镜不存在")
		}
		return 0, fmt.Errorf("查询分镜失败：%w", err)
	}
	projectID := sb.ProjectID
	if err := models.DB.Delete(&sb).Error; err != nil {
		return projectID, fmt.Errorf("删除分镜失败：%w", err)
	}
	return projectID, nil
}

// UpdateStoryboardParams holds parameters for updating a storyboard
type UpdateStoryboardParams struct {
	StoryboardID     uint   `json:"storyboard_id"`
	Prompt           string `json:"prompt"`
	ModelID          string `json:"model_id"`
	Ratio            string `json:"ratio"`
	Duration         int    `json:"duration"`
	GenerateAudio    bool   `json:"generate_audio"`
	ServiceTier      string `json:"service_tier"`
	ExpiresAfter     int64  `json:"execution_expires_after"`
	FirstFramePath   string `json:"first_frame_path"`
	LastFramePath    string `json:"last_frame_path"`
	DeleteFirstFrame bool   `json:"delete_first_frame"`
	DeleteLastFrame  bool   `json:"delete_last_frame"`
	ChainFromPrev    bool   `json:"chain_from_prev"`
	GenerationMode   string `json:"generation_mode"`
}

// UpdateStoryboard creates a new take version for the storyboard
func (a *App) UpdateStoryboard(params UpdateStoryboardParams) error {
	if params.StoryboardID == 0 {
		return fmt.Errorf("storyboard_id 不能为空")
	}
	if err := os.MkdirAll(config.UploadsDir(), 0755); err != nil {
		return fmt.Errorf("创建上传目录失败：%w", err)
	}

	var sb models.Storyboard
	if err := models.DB.Preload("Takes", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at asc")
	}).First(&sb, params.StoryboardID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("分镜不存在")
		}
		return fmt.Errorf("加载分镜失败：%w", err)
	}

	var prevTake models.Take
	if len(sb.Takes) > 0 {
		prevTake = sb.Takes[len(sb.Takes)-1]
	}

	newTake := models.Take{
		StoryboardID:   sb.ID,
		Prompt:         prevTake.Prompt,
		ModelID:        prevTake.ModelID,
		Ratio:          prevTake.Ratio,
		Duration:       prevTake.Duration,
		ServiceTier:    prevTake.ServiceTier,
		ExpiresAfter:   prevTake.ExpiresAfter,
		FirstFramePath: prevTake.FirstFramePath,
		LastFramePath:  prevTake.LastFramePath,
		ChainFromPrev:  prevTake.ChainFromPrev,
		GenerationMode: prevTake.GenerationMode,
		Status:         "Draft",
		CreatedAt:      time.Now(),
	}

	if params.Prompt != "" {
		newTake.Prompt = params.Prompt
	}
	if params.ModelID != "" {
		newTake.ModelID = params.ModelID
	}
	if params.Ratio != "" {
		newTake.Ratio = params.Ratio
	}
	if params.Duration > 0 {
		newTake.Duration = params.Duration
	}
	newTake.GenerateAudio = params.GenerateAudio
	newTake.ChainFromPrev = params.ChainFromPrev
	if params.GenerationMode != "" {
		newTake.GenerationMode = params.GenerationMode
	}
	if params.ServiceTier != "" {
		newTake.ServiceTier = params.ServiceTier
		if params.ServiceTier == "flex" {
			if params.ExpiresAfter > 0 {
				newTake.ExpiresAfter = params.ExpiresAfter
			} else if newTake.ExpiresAfter <= 0 {
				newTake.ExpiresAfter = 86400
			}
		} else {
			newTake.ExpiresAfter = 0
		}
	}

	// Handle deletion flags
	if params.DeleteFirstFrame {
		newTake.FirstFramePath = ""
	}
	if params.DeleteLastFrame {
		newTake.LastFramePath = ""
	}
	// In chain mode, empty first frame means "resolve from previous shot tail at generation time".
	if params.ChainFromPrev && params.FirstFramePath == "" {
		newTake.FirstFramePath = ""
	}

	// Handle new file paths (override copied paths)
	if params.FirstFramePath != "" {
		newTake.FirstFramePath = params.FirstFramePath
	}
	if params.LastFramePath != "" {
		newTake.LastFramePath = params.LastFramePath
	}

	if err := models.DB.Create(&newTake).Error; err != nil {
		return fmt.Errorf("保存 Take 失败：%w", err)
	}
	return nil
}

// ============================================================
// Takes
// ============================================================

// GenerateTakeVideo starts video generation for a take
func (a *App) GenerateTakeVideo(id uint) (map[string]interface{}, error) {
	if err := a.requireVideoAPIKey(); err != nil {
		return nil, err
	}

	var take models.Take
	if err := models.DB.First(&take, id).Error; err != nil {
		return nil, fmt.Errorf("take not found")
	}
	originalFirstFramePath := take.FirstFramePath
	originalLastFramePath := take.LastFramePath

	// Resolve storyboard metadata for prompt composition and frame fallback.
	var storyboard models.Storyboard
	_ = models.DB.First(&storyboard, take.StoryboardID).Error

	// Auto-resolve first frame from previous shot's tail if chain mode is enabled.
	if take.ChainFromPrev && take.FirstFramePath == "" {
		if chained := getChainedFirstFramePath(take.StoryboardID); chained != "" {
			take.FirstFramePath = chained
		}
	}
	// Auto-pick active shot frame versions when explicit frame paths are empty.
	if take.FirstFramePath == "" {
		if p := getActiveShotFramePath(take.StoryboardID, "start"); p != "" {
			take.FirstFramePath = p
		}
	}
	if take.LastFramePath == "" {
		if p := getActiveShotFramePath(take.StoryboardID, "end"); p != "" {
			take.LastFramePath = p
		}
	}
	// Persist frame fallbacks on this take so users can inspect and reuse them.
	if take.FirstFramePath != originalFirstFramePath || take.LastFramePath != originalLastFramePath {
		models.DB.Model(&take).Updates(map[string]interface{}{
			"first_frame_path": take.FirstFramePath,
			"last_frame_path":  take.LastFramePath,
		})
	}

	var firstFrameURL, lastFrameURL string
	encodedFrames := map[string]string{}
	if take.FirstFramePath != "" {
		b64, err := encodeTakeFrameImage(take.FirstFramePath, encodedFrames)
		if err != nil {
			return nil, fmt.Errorf("处理首帧失败：%w", err)
		}
		firstFrameURL = b64
	}
	if take.LastFramePath != "" {
		b64, err := encodeTakeFrameImage(take.LastFramePath, encodedFrames)
		if err != nil {
			return nil, fmt.Errorf("处理尾帧失败：%w", err)
		}
		lastFrameURL = b64
	}

	finalPrompt := take.Prompt
	if storyboard.ID > 0 {
		resolvedPrompt, err := composeTakePromptWithAssetRefs(storyboard, take.Prompt)
		if err != nil {
			return nil, err
		}
		finalPrompt = resolvedPrompt
	}

	if strings.TrimSpace(take.ModelID) == "" {
		return nil, fmt.Errorf("缺少模型 ID：请先在右侧“生成参数”里选择目标模型")
	}
	if strings.TrimSpace(finalPrompt) == "" {
		return nil, fmt.Errorf("提示词为空：请先填写视频提示词")
	}

	videoClient := a.volcService.BuildClient(a.getVideoAPIKey())
	taskID, err := a.volcService.CreateVideoTaskWithClient(
		videoClient,
		take.ModelID, finalPrompt, firstFrameURL, lastFrameURL,
		take.Ratio, take.Duration, take.GenerateAudio,
		take.ServiceTier, take.ExpiresAfter,
	)
	if err != nil {
		take.Status = "Failed"
		models.DB.Model(&take).Update("status", take.Status)
		a.emitTakeUpdated(take.ID)
		return nil, fmt.Errorf("提交生成任务失败：%v（请检查 API Key/网络/模型是否可用）", err)
	}

	take.TaskID = taskID
	take.Status = "Running"
	models.DB.Model(&take).Updates(map[string]interface{}{
		"task_id": take.TaskID,
		"status":  take.Status,
	})
	a.emitTakeUpdated(take.ID)

	return map[string]interface{}{
		"status":  "submitted",
		"task_id": taskID,
	}, nil
}

// TakeStatusResult holds the status polling result
type TakeStatusResult struct {
	Status         string `json:"status"`
	VideoURL       string `json:"video_url"`
	LastFrameURL   string `json:"last_frame_url"`
	PollInterval   int    `json:"poll_interval"`
	DownloadStatus string `json:"download_status"`
}

// GetTakeStatus polls the status of a take's video generation
func (a *App) GetTakeStatus(id uint) (*TakeStatusResult, error) {
	var take models.Take
	if err := models.DB.First(&take, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("Take 不存在")
		}
		return nil, fmt.Errorf("加载 Take 失败：%w", err)
	}
	original := take

	if take.TaskID == "" {
		return &TakeStatusResult{Status: take.Status}, nil
	}

	pollInterval := 3000
	if take.ServiceTier == "flex" {
		if time.Since(take.CreatedAt) > 10*time.Minute {
			pollInterval = 60000
		} else {
			pollInterval = 10000
		}
	}

	needsDownloadTrigger := false
	if !strings.EqualFold(take.Status, "Succeeded") && !strings.EqualFold(take.Status, "Failed") {
		videoClient := a.volcService.BuildClient(a.getVideoAPIKey())
		resp, err := a.volcService.GetTaskStatusWithClient(videoClient, take.TaskID)
		if err != nil {
			return &TakeStatusResult{
				Status:       take.Status,
				PollInterval: pollInterval,
			}, nil
		}

		previousStatus := take.Status
		if resp.Status != "" {
			switch strings.ToLower(resp.Status) {
			case "succeeded":
				take.Status = "Succeeded"
			case "failed":
				take.Status = "Failed"
			case "running":
				take.Status = "Running"
			case "queued":
				take.Status = "Queued"
			default:
				take.Status = resp.Status
			}
		}

		if take.Status == "Succeeded" {
			if resp.Content.VideoURL != "" {
				take.VideoURL = resp.Content.VideoURL
			}
			if resp.Content.LastFrameURL != "" {
				take.LastFrameURL = resp.Content.LastFrameURL
			}
			take.TokenUsage = resp.Usage.CompletionTokens

			if previousStatus != "Succeeded" && take.DownloadStatus != "completed" {
				take.DownloadStatus = "pending"
				needsDownloadTrigger = true
			}
		}
	}

	if take.Status != original.Status ||
		take.VideoURL != original.VideoURL ||
		take.LastFrameURL != original.LastFrameURL ||
		take.TokenUsage != original.TokenUsage ||
		take.DownloadStatus != original.DownloadStatus {
		models.DB.Model(&take).Updates(map[string]interface{}{
			"status":          take.Status,
			"video_url":       take.VideoURL,
			"last_frame_url":  take.LastFrameURL,
			"token_usage":     take.TokenUsage,
			"download_status": take.DownloadStatus,
		})
		a.emitTakeUpdated(take.ID)
	}

	if needsDownloadTrigger {
		services.DownloadTakeAssetsAsync(take.ID)
	}

	return &TakeStatusResult{
		Status:         take.Status,
		VideoURL:       services.GetEffectiveVideoURL(&take),
		LastFrameURL:   services.GetEffectiveLastFrameURL(&take),
		PollInterval:   pollInterval,
		DownloadStatus: take.DownloadStatus,
	}, nil
}

// GetTake returns a single take by ID
func (a *App) GetTake(id uint) (*TakeResponse, error) {
	var take models.Take
	if err := models.DB.First(&take, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("Take 不存在")
		}
		return nil, fmt.Errorf("加载 Take 失败：%w", err)
	}
	resp := takeToResponse(&take)
	return &resp, nil
}

// ListTakes returns all takes for a storyboard
func (a *App) ListTakes(storyboardID uint) ([]TakeResponse, error) {
	var takes []models.Take
	if err := models.DB.Where("storyboard_id = ?", storyboardID).Order("created_at asc").Find(&takes).Error; err != nil {
		return nil, fmt.Errorf("加载 Take 列表失败：%w", err)
	}
	var result []TakeResponse
	for i := range takes {
		result = append(result, takeToResponse(&takes[i]))
	}
	return result, nil
}

// ToggleGoodTake toggles the "good take" marker
func (a *App) ToggleGoodTake(id uint) (bool, error) {
	var take models.Take
	if err := models.DB.First(&take, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, fmt.Errorf("Take 不存在")
		}
		return false, fmt.Errorf("加载 Take 失败：%w", err)
	}

	newState := !take.IsGood
	if newState {
		if err := models.DB.Model(&models.Take{}).Where("storyboard_id = ? AND id != ?", take.StoryboardID, take.ID).Update("is_good", false).Error; err != nil {
			return false, fmt.Errorf("更新 Good Take 失败：%w", err)
		}
	}
	take.IsGood = newState
	if err := models.DB.Save(&take).Error; err != nil {
		return false, fmt.Errorf("保存 Take 失败：%w", err)
	}

	return take.IsGood, nil
}

// DeleteTakeResult holds the result of deleting a take
type DeleteTakeResult struct {
	Success           bool  `json:"success"`
	StoryboardDeleted bool  `json:"storyboard_deleted"`
	RemainingTakes    int64 `json:"remaining_takes"`
}

// DeleteTake deletes a take, and its storyboard if empty
func (a *App) DeleteTake(id uint) (*DeleteTakeResult, error) {
	var take models.Take
	if err := models.DB.First(&take, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("Take 不存在")
		}
		return nil, fmt.Errorf("加载 Take 失败：%w", err)
	}
	storyboardID := take.StoryboardID

	if err := models.DB.Delete(&take).Error; err != nil {
		return nil, fmt.Errorf("删除 Take 失败：%w", err)
	}

	var count int64
	models.DB.Model(&models.Take{}).Where("storyboard_id = ?", storyboardID).Count(&count)

	storyboardDeleted := false
	if count == 0 {
		if err := models.DB.Delete(&models.Storyboard{}, storyboardID).Error; err == nil {
			storyboardDeleted = true
		}
	}

	return &DeleteTakeResult{
		Success:           true,
		StoryboardDeleted: storyboardDeleted,
		RemainingTakes:    count,
	}, nil
}

// ============================================================
// Export
// ============================================================

// ExportProject exports project videos as a ZIP with FCPXML via save dialog
func (a *App) ExportProject(id uint) error {
	startedAt := time.Now()
	defer logPerf("project.export", startedAt, "project_id", id)

	var project models.Project
	if err := models.DB.Preload("Storyboards.Takes").First(&project, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("项目不存在")
		}
		return fmt.Errorf("加载项目失败：%w", err)
	}

	exports := services.PrepareExportData(project.Storyboards)
	if len(exports) == 0 {
		return fmt.Errorf("没有可导出的已成功视频（请先生成至少一个成功的 Take）")
	}

	filename := services.GetExportFilename(project.Name)

	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		DefaultFilename: filename,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "ZIP Files (*.zip)", Pattern: "*.zip"},
		},
	})
	if err != nil {
		return fmt.Errorf("打开保存对话框失败：%w", err)
	}
	if savePath == "" {
		return nil // User cancelled
	}

	file, err := os.Create(savePath)
	if err != nil {
		return fmt.Errorf("创建导出文件失败：%w", err)
	}
	defer file.Close()

	if err := services.CreateExportZIP(file, project.Name, exports); err != nil {
		return fmt.Errorf("导出失败：%w", err)
	}
	return nil
}

// ============================================================
// File Operations
// ============================================================

// SelectImageFile opens a native file dialog to select an image
func (a *App) SelectImageFile() (string, error) {
	result, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择图片",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Images (*.png, *.jpg, *.jpeg, *.gif, *.webp)", Pattern: "*.png;*.jpg;*.jpeg;*.gif;*.webp"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("打开文件选择框失败：%w", err)
	}
	if result == "" {
		return "", nil
	}
	return a.copyImageToUploads(result)
}

// CopyToUploads copies a local file to the uploads directory and returns the new path.
// Useful for "Use last frame as first frame" where the source is in downloads/.
func (a *App) CopyToUploads(srcPath string) (string, error) {
	ensureDir("uploads")

	// Strip leading slash if present (from URL paths like /downloads/xxx.png)
	srcPath = strings.TrimPrefix(srcPath, "/")
	// Resolve to absolute path in data dir
	srcPath = config.ToAbsolutePath(srcPath)

	if _, err := os.Stat(srcPath); err != nil {
		return "", fmt.Errorf("源文件不存在：%w", err)
	}

	ext := filepath.Ext(srcPath)
	if ext == "" {
		ext = ".png"
	}
	filename := uuid.New().String() + ext
	dst := filepath.Join(config.UploadsDir(), filename)

	srcFile, err := os.Open(srcPath)
	if err != nil {
		return "", fmt.Errorf("读取源文件失败：%w", err)
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return "", fmt.Errorf("创建目标文件失败：%w", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return "", fmt.Errorf("复制文件失败：%w", err)
	}

	// Return relative path for DB storage
	return config.ToRelativePath(dst), nil
}

// ============================================================
// Helper Functions
// ============================================================

func encodeTakeFrameImage(path string, cache map[string]string) (string, error) {
	if cached, ok := cache[path]; ok {
		return cached, nil
	}

	encoded, err := imageToBase64(path)
	if err != nil {
		return "", err
	}

	cache[path] = encoded
	return encoded, nil
}

func (a *App) copyImageToUploads(srcPath string) (string, error) {
	ensureDir("uploads")
	trimmed := strings.TrimSpace(srcPath)
	if trimmed == "" {
		return "", fmt.Errorf("图片路径不能为空")
	}
	candidate := trimmed
	if _, err := os.Stat(candidate); err != nil {
		candidate = config.ToAbsolutePath(trimmed)
	}
	srcFile, err := os.Open(candidate)
	if err != nil {
		return "", fmt.Errorf("读取源文件失败：%w", err)
	}
	defer srcFile.Close()

	filename := uuid.New().String() + filepath.Ext(candidate)
	dst := filepath.Join(config.UploadsDir(), filename)
	dstFile, err := os.Create(dst)
	if err != nil {
		return "", fmt.Errorf("创建目标文件失败：%w", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return "", fmt.Errorf("复制文件失败：%w", err)
	}
	return config.ToRelativePath(dst), nil
}

func imageToBase64(path string) (string, error) {
	// Resolve relative path to absolute in data directory
	absPath := config.ToAbsolutePath(path)
	info, err := os.Stat(absPath)
	if err != nil {
		return "", fmt.Errorf("打开图片失败：%w", err)
	}

	cacheKey := absPath
	if cached, ok := encodedImageCache.Load(cacheKey); ok {
		entry := cached.(encodedImageCacheEntry)
		if entry.ModTimeUnixNano == info.ModTime().UnixNano() && entry.Size == info.Size() {
			return entry.DataURL, nil
		}
	}

	bytes, err := os.ReadFile(absPath)
	if err != nil {
		return "", fmt.Errorf("读取图片失败：%w", err)
	}

	dataURL, err := buildImageDataURL(path, bytes)
	if err != nil {
		return "", err
	}

	encodedImageCache.Store(cacheKey, encodedImageCacheEntry{
		ModTimeUnixNano: info.ModTime().UnixNano(),
		Size:            info.Size(),
		DataURL:         dataURL,
	})
	return dataURL, nil
}

func imagePathToModelInput(path string) (model.Image, error) {
	dataURL, err := imageToBase64(path)
	if err != nil {
		return model.Image{}, err
	}
	commaIndex := strings.Index(dataURL, ",")
	if commaIndex < 0 || commaIndex == len(dataURL)-1 {
		return model.Image{}, fmt.Errorf("图片编码失败")
	}
	rawBase64 := dataURL[commaIndex+1:]
	return model.Image{
		B64Json: volcengine.String(rawBase64),
		Size:    model.GenerateImagesSizeAdaptive,
	}, nil
}

func buildImageDataURL(path string, raw []byte) (string, error) {
	mimeType := detectImageMimeType(path)

	cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(raw))
	if cfgErr != nil && len(raw) > maxFrameImageBytes {
		return "", fmt.Errorf("图片过大且无法解析，请先压缩后重试")
	}
	needsNormalize := cfgErr == nil && (cfg.Width > maxFrameImageDimension || cfg.Height > maxFrameImageDimension || len(raw) > maxFrameImageBytes)

	if !needsNormalize {
		b64 := base64.StdEncoding.EncodeToString(raw)
		return fmt.Sprintf("data:%s;base64,%s", mimeType, b64), nil
	}

	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf("解析图片失败：%w", err)
	}

	targetWidth, targetHeight := fitImageDimensions(img.Bounds().Dx(), img.Bounds().Dy(), maxFrameImageDimension)
	if targetWidth <= 0 || targetHeight <= 0 {
		return "", fmt.Errorf("图片尺寸非法")
	}

	processed := resizeImageNearest(img, targetWidth, targetHeight)
	buffer := bytes.NewBuffer(nil)
	if err := jpeg.Encode(buffer, processed, &jpeg.Options{Quality: 85}); err != nil {
		return "", fmt.Errorf("压缩图片失败：%w", err)
	}

	b64 := base64.StdEncoding.EncodeToString(buffer.Bytes())
	return fmt.Sprintf("data:image/jpeg;base64,%s", b64), nil
}

func detectImageMimeType(path string) string {
	mimeType := "image/png"
	lower := strings.ToLower(path)
	switch {
	case strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"):
		mimeType = "image/jpeg"
	case strings.HasSuffix(lower, ".png"):
		mimeType = "image/png"
	}
	return mimeType
}

func fitImageDimensions(width, height, maxDimension int) (int, int) {
	if width <= 0 || height <= 0 {
		return 0, 0
	}

	if width <= maxDimension && height <= maxDimension {
		return width, height
	}

	if width >= height {
		return maxDimension, max(1, maxDimension*height/width)
	}
	return max(1, maxDimension*width/height), maxDimension
}

func resizeImageNearest(src image.Image, width, height int) image.Image {
	if src.Bounds().Dx() == width && src.Bounds().Dy() == height {
		return src
	}

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	srcBounds := src.Bounds()
	srcWidth := srcBounds.Dx()
	srcHeight := srcBounds.Dy()

	for y := 0; y < height; y++ {
		srcY := srcBounds.Min.Y + (y * srcHeight / height)
		for x := 0; x < width; x++ {
			srcX := srcBounds.Min.X + (x * srcWidth / width)
			dst.Set(x, y, src.At(srcX, srcY))
		}
	}

	return dst
}

func ensureDir(dir string) {
	absDir := config.ToAbsolutePath(dir)
	if _, err := os.Stat(absDir); os.IsNotExist(err) {
		os.MkdirAll(absDir, 0755)
	}
}
