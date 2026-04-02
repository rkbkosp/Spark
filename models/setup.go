package models

import (
	"fmt"
	"log"
	"os"
	"seedance-client/config"
	"strings"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func InitDB() {
	var err error
	gormConfig := &gorm.Config{}
	if sqlitePerfEnabled() {
		gormConfig.Logger = gormLogger.New(
			log.New(os.Stdout, "[gorm] ", log.LstdFlags),
			gormLogger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  gormLogger.Warn,
				IgnoreRecordNotFoundError: true,
				Colorful:                  false,
			},
		)
	}

	DB, err = gorm.Open(sqlite.Open(config.DBPath()), gormConfig)
	if err != nil {
		panic("failed to connect database")
	}

	applySQLitePragmas()

	DB.AutoMigrate(
		&Project{},
		&Storyboard{},
		&Take{},
		&Setting{},
		&AssetCatalog{},
		&AssetVersion{},
		&ShotFrameVersion{},
	)

	// Migrate existing Storyboard data to Takes
	// We use raw SQL to avoid needing the old struct definition
	// Copy data from storyboards table to takes table for storyboards that don't have takes yet
	DB.Exec(`
		INSERT INTO takes (
			storyboard_id, prompt, first_frame_path, last_frame_path, model_id, 
			ratio, duration, generate_audio, task_id, status, video_url, 
			last_frame_url, service_tier, token_usage, expires_after, created_at, is_good
		)
		SELECT 
			id, prompt, first_frame_path, last_frame_path, model_id, 
			ratio, duration, generate_audio, task_id, status, video_url, 
			last_frame_url, service_tier, token_usage, expires_after, created_at, 0
		FROM storyboards 
		WHERE id NOT IN (SELECT DISTINCT storyboard_id FROM takes)
		  AND prompt IS NOT NULL AND prompt != '' -- Ensure we don't migrate empty/already migrated rows if columns cleared
	`)

	// Migrate existing projects without model_version to v1.x
	DB.Exec(`UPDATE projects SET model_version = ? WHERE model_version IS NULL OR model_version = ''`, ModelVersionV1)
	// Default fixed aspect ratio for legacy projects
	DB.Exec(`UPDATE projects SET aspect_ratio = '16:9' WHERE aspect_ratio IS NULL OR aspect_ratio = ''`)

	// Initialize shot order/duration defaults for legacy rows
	DB.Exec(`UPDATE storyboards SET shot_order = id WHERE shot_order IS NULL OR shot_order = 0`)
	DB.Exec(`UPDATE storyboards SET estimated_duration = 5 WHERE estimated_duration IS NULL OR estimated_duration = 0`)
	DB.Exec(`UPDATE storyboards SET start_frame_prompt = frame_content WHERE (start_frame_prompt IS NULL OR start_frame_prompt = '') AND frame_content IS NOT NULL AND frame_content != ''`)
	DB.Exec(`UPDATE storyboards SET end_frame_prompt = frame_content WHERE (end_frame_prompt IS NULL OR end_frame_prompt = '') AND frame_content IS NOT NULL AND frame_content != ''`)
	DB.Exec(`UPDATE storyboards SET video_prompt = frame_content WHERE (video_prompt IS NULL OR video_prompt = '') AND frame_content IS NOT NULL AND frame_content != ''`)
	DB.Exec(`UPDATE storyboards SET needs_end_frame = 1 WHERE needs_end_frame IS NULL`)
	DB.Exec(`UPDATE storyboards SET needs_tail_chain = 0 WHERE needs_tail_chain IS NULL`)
	DB.Exec(`UPDATE takes SET generation_mode = 'standard' WHERE generation_mode IS NULL OR generation_mode = ''`)

	ensureSQLiteIndexes()
}

func applySQLitePragmas() {
	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA temp_store=MEMORY;",
	}

	for _, pragma := range pragmas {
		if err := DB.Exec(pragma).Error; err != nil {
			panic(fmt.Sprintf("failed to apply sqlite pragma %q: %v", pragma, err))
		}
	}
}

func ensureSQLiteIndexes() {
	statements := []string{
		"CREATE INDEX IF NOT EXISTS idx_takes_status_storyboard_created ON takes(status, storyboard_id, created_at);",
		"CREATE INDEX IF NOT EXISTS idx_storyboards_project_order ON storyboards(project_id, shot_order);",
		"CREATE INDEX IF NOT EXISTS idx_shot_frame_versions_storyboard_frame_version ON shot_frame_versions(storyboard_id, frame_type, version_no);",
		"CREATE INDEX IF NOT EXISTS idx_asset_versions_catalog_version_created ON asset_versions(catalog_id, version_no, created_at);",
	}

	for _, statement := range statements {
		if err := DB.Exec(statement).Error; err != nil {
			panic(fmt.Sprintf("failed to ensure sqlite index %q: %v", statement, err))
		}
	}
}

func sqlitePerfEnabled() bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv("SPARK_PROFILE")))
	return value == "1" || value == "true" || value == "yes" || value == "on"
}
