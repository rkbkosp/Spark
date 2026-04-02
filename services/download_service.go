package services

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"seedance-client/config"
	"seedance-client/models"
	"time"

	"github.com/google/uuid"
)

const startupDownloadScanLimit = 100

var takeUpdatedEmitter func(uint)

func RegisterTakeUpdatedEmitter(fn func(uint)) {
	takeUpdatedEmitter = fn
}

func emitTakeUpdated(takeID uint) {
	if takeUpdatedEmitter != nil {
		takeUpdatedEmitter(takeID)
	}
}

// ensureDownloadsDir creates the downloads directory if it doesn't exist
func ensureDownloadsDir() {
	dir := config.DownloadsDir()
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		os.MkdirAll(dir, 0755)
	}
}

// DownloadAsset downloads a file from URL and saves it locally
func DownloadAsset(url string, ext string) (string, error) {
	ensureDownloadsDir()
	startedAt := time.Now()

	filename := uuid.New().String() + ext
	localPath := filepath.Join(config.DownloadsDir(), filename)

	if err := DownloadURLToFile(url, localPath); err != nil {
		log.Printf("[perf] label=download.failed duration_ms=%d url=%s error=%v", time.Since(startedAt).Milliseconds(), url, err)
		return "", fmt.Errorf("failed to download: %w", err)
	}

	// Return relative path for DB storage
	return config.ToRelativePath(localPath), nil
}

// DownloadTakeAssets downloads video and last frame for a take
func DownloadTakeAssets(take *models.Take) error {
	if take.Status != "Succeeded" || take.VideoURL == "" {
		return nil
	}

	// Skip if already completed
	if take.DownloadStatus == "completed" {
		// Verify files exist
		if take.LocalVideoPath != "" {
			if _, err := os.Stat(config.ToAbsolutePath(take.LocalVideoPath)); err == nil {
				return nil // Already downloaded and exists
			}
		}
	}

	// Mark as downloading
	take.DownloadStatus = "downloading"
	models.DB.Model(take).Update("download_status", take.DownloadStatus)
	emitTakeUpdated(take.ID)

	// Download video
	if take.VideoURL != "" && take.LocalVideoPath == "" {
		localPath, err := DownloadAsset(take.VideoURL, ".mp4")
		if err != nil {
			take.DownloadStatus = "failed"
			models.DB.Model(take).Update("download_status", take.DownloadStatus)
			emitTakeUpdated(take.ID)
			return fmt.Errorf("video download failed: %w", err)
		}
		take.LocalVideoPath = localPath
	}

	// Download last frame
	if take.LastFrameURL != "" && take.LocalLastFramePath == "" {
		localPath, err := DownloadAsset(take.LastFrameURL, ".png")
		if err != nil {
			// Video downloaded but frame failed - still mark partial success
			log.Printf("Last frame download failed for take %d: %v", take.ID, err)
		} else {
			take.LocalLastFramePath = localPath
		}
	}

	take.DownloadStatus = "completed"
	updates := map[string]interface{}{
		"download_status":  take.DownloadStatus,
		"local_video_path": take.LocalVideoPath,
	}
	if take.LocalLastFramePath != "" {
		updates["local_last_frame_path"] = take.LocalLastFramePath
	}
	models.DB.Model(take).Updates(updates)
	emitTakeUpdated(take.ID)
	return nil
}

// DownloadTakeAssetsAsync downloads assets in background
func DownloadTakeAssetsAsync(takeID uint) {
	go func() {
		var take models.Take
		if err := models.DB.First(&take, takeID).Error; err != nil {
			log.Printf("Failed to find take %d for download: %v", takeID, err)
			return
		}
		if err := DownloadTakeAssets(&take); err != nil {
			log.Printf("Failed to download assets for take %d: %v", takeID, err)
		} else {
			log.Printf("Downloaded assets for take %d", takeID)
		}
	}()
}

func loadStartupDownloadCandidates(limit int) []models.Take {
	if limit <= 0 {
		limit = startupDownloadScanLimit
	}

	var takes []models.Take
	models.DB.
		Where(
			"status = ? AND (download_status IN ? OR download_status = '' OR local_video_path = '' OR local_last_frame_path = '')",
			"Succeeded",
			[]string{"pending", "failed", "downloading"},
		).
		Order("created_at desc").
		Limit(limit).
		Find(&takes)

	return takes
}

// ScanAndDownloadMissing scans a bounded set of succeeded takes and downloads missing assets.
func ScanAndDownloadMissing(limit int) {
	log.Printf("Starting asset scan (limit=%d)...", limit)

	takes := loadStartupDownloadCandidates(limit)

	downloadCount := 0
	for _, take := range takes {
		needsDownload := false

		// Check if video needs download
		if take.VideoURL != "" {
			if take.LocalVideoPath == "" {
				needsDownload = true
			} else if _, err := os.Stat(config.ToAbsolutePath(take.LocalVideoPath)); os.IsNotExist(err) {
				needsDownload = true
				take.LocalVideoPath = "" // Reset so it gets re-downloaded
			}
		}

		// Check if last frame needs download
		if take.LastFrameURL != "" {
			if take.LocalLastFramePath == "" {
				needsDownload = true
			} else if _, err := os.Stat(config.ToAbsolutePath(take.LocalLastFramePath)); os.IsNotExist(err) {
				needsDownload = true
				take.LocalLastFramePath = "" // Reset
			}
		}

		// Check pending/failed downloads
		if take.DownloadStatus == "pending" || take.DownloadStatus == "failed" || take.DownloadStatus == "" {
			needsDownload = true
		}

		if needsDownload {
			if err := DownloadTakeAssets(&take); err != nil {
				log.Printf("Scan: failed to download take %d: %v", take.ID, err)
			} else {
				downloadCount++
			}
		}
	}

	log.Printf("Asset scan complete. Downloaded %d assets.", downloadCount)
}

// StartBackgroundDownloader starts the background asset scanner
func StartBackgroundDownloader() {
	ensureDownloadsDir()

	// Run initial scan after a short delay
	go func() {
		time.Sleep(2 * time.Second)
		ScanAndDownloadMissing(startupDownloadScanLimit)
	}()
}

// GetEffectiveVideoURL returns local path if available, otherwise remote URL
func GetEffectiveVideoURL(take *models.Take) string {
	if take.LocalVideoPath != "" {
		absPath := config.ToAbsolutePath(take.LocalVideoPath)
		if _, err := os.Stat(absPath); err == nil {
			return "/" + take.LocalVideoPath
		}
	}
	return take.VideoURL
}

// GetEffectiveLastFrameURL returns local path if available, otherwise remote URL
func GetEffectiveLastFrameURL(take *models.Take) string {
	if take.LocalLastFramePath != "" {
		absPath := config.ToAbsolutePath(take.LocalLastFramePath)
		if _, err := os.Stat(absPath); err == nil {
			return "/" + take.LocalLastFramePath
		}
	}
	return take.LastFrameURL
}
