package services

import (
	"archive/zip"
	"context"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"seedance-client/config"
	"seedance-client/models"
	"sort"
	"strings"
	"sync"
)

// FCPXML 1.9 compatible structures for DaVinci Resolve
type FCPXML struct {
	XMLName   xml.Name  `xml:"fcpxml"`
	Version   string    `xml:"version,attr"`
	Resources Resources `xml:"resources"`
	Library   Library   `xml:"library"`
}

type Resources struct {
	Format Format  `xml:"format"`
	Assets []Asset `xml:"asset"`
}

type Format struct {
	ID            string `xml:"id,attr"`
	Name          string `xml:"name,attr"`
	FrameDuration string `xml:"frameDuration,attr"`
	Width         int    `xml:"width,attr"`
	Height        int    `xml:"height,attr"`
}

type Asset struct {
	ID       string   `xml:"id,attr"`
	Name     string   `xml:"name,attr"`
	Start    string   `xml:"start,attr"`
	Duration string   `xml:"duration,attr"`
	HasVideo int      `xml:"hasVideo,attr"`
	HasAudio int      `xml:"hasAudio,attr"`
	Format   string   `xml:"format,attr"`
	MediaRep MediaRep `xml:"media-rep"`
}

type MediaRep struct {
	Kind string `xml:"kind,attr"`
	Src  string `xml:"src,attr"`
}

type Library struct {
	Event Event `xml:"event"`
}

type Event struct {
	Name    string  `xml:"name,attr"`
	Project Project `xml:"project"`
}

type Project struct {
	Name     string   `xml:"name,attr"`
	Sequence Sequence `xml:"sequence"`
}

type Sequence struct {
	Format   string `xml:"format,attr"`
	Duration string `xml:"duration,attr"`
	TcStart  string `xml:"tcStart,attr,omitempty"`
	TcFormat string `xml:"tcFormat,attr,omitempty"`
	Spine    Spine  `xml:"spine"`
}

type Spine struct {
	AssetClips []AssetClip `xml:"asset-clip"`
}

type AssetClip struct {
	Name     string `xml:"name,attr"`
	Offset   string `xml:"offset,attr"`
	Duration string `xml:"duration,attr"`
	Start    string `xml:"start,attr,omitempty"`
	Ref      string `xml:"ref,attr"`
	Format   string `xml:"format,attr,omitempty"`
}

// ExportData holds information about files to be included in the export
type ExportData struct {
	Filename string
	// VideoURL may be a remote URL (http/https) or a local path (absolute or relative to data dir).
	VideoURL string
	Duration int
}

// sanitizeFilename removes special characters and limits length for filenames
func sanitizeFilename(s string) string {
	// Replace non-alphanumeric characters (except spaces) with underscores
	reg := regexp.MustCompile(`[^a-zA-Z0-9\s\p{Han}]`)
	s = reg.ReplaceAllString(s, "")
	// Replace spaces with underscores
	s = strings.ReplaceAll(s, " ", "_")
	// Limit to 30 characters
	if len(s) > 30 {
		s = s[:30]
	}
	// Remove trailing underscores
	s = strings.TrimRight(s, "_")
	if s == "" {
		s = "video"
	}
	return s
}

// GenerateFCPXML creates FCPXML 1.9 content for DaVinci Resolve
func GenerateFCPXML(projectName string, exports []ExportData, width, height int, frameDuration string) ([]byte, error) {
	// Create format
	format := Format{
		ID:            "r0",
		Name:          fmt.Sprintf("FFVideoFormat%dp", height),
		FrameDuration: frameDuration,
		Width:         width,
		Height:        height,
	}

	// Create assets and clips
	var assets []Asset
	var assetClips []AssetClip
	var offsetSeconds int

	for i, exp := range exports {
		assetID := fmt.Sprintf("r%d", i+1)
		clipName := strings.TrimSuffix(exp.Filename, ".mp4")

		// Asset
		asset := Asset{
			ID:       assetID,
			Name:     clipName,
			Start:    "0s",
			Duration: fmt.Sprintf("%ds", exp.Duration),
			HasVideo: 1,
			HasAudio: 1,
			Format:   "r0",
			MediaRep: MediaRep{
				Kind: "original-media",
				Src:  "./" + exp.Filename,
			},
		}
		assets = append(assets, asset)

		// AssetClip
		assetClip := AssetClip{
			Name:     clipName,
			Offset:   fmt.Sprintf("%ds", offsetSeconds),
			Duration: fmt.Sprintf("%ds", exp.Duration),
			Ref:      assetID,
			Format:   "r0",
		}
		assetClips = append(assetClips, assetClip)

		offsetSeconds += exp.Duration
	}

	fcpxml := FCPXML{
		Version: "1.9",
		Resources: Resources{
			Format: format,
			Assets: assets,
		},
		Library: Library{
			Event: Event{
				Name: "AI_Generated",
				Project: Project{
					Name: projectName,
					Sequence: Sequence{
						Format:   "r0",
						Duration: fmt.Sprintf("%ds", offsetSeconds),
						TcStart:  "0s",
						TcFormat: "NDF",
						Spine: Spine{
							AssetClips: assetClips,
						},
					},
				},
			},
		},
	}

	// Marshal with XML header
	output, err := xml.MarshalIndent(fcpxml, "", "    ")
	if err != nil {
		return nil, err
	}

	header := []byte(xml.Header + "<!DOCTYPE fcpxml>\n")
	return append(header, output...), nil
}

// PrepareExportData generates the list of files to export from succeeded storyboards
func PrepareExportData(storyboards []models.Storyboard) []ExportData {
	var exports []ExportData
	index := 1

	ordered := make([]models.Storyboard, 0, len(storyboards))
	ordered = append(ordered, storyboards...)
	// Ensure timeline order follows storyboard order.
	// Prefer ShotOrder when set; otherwise keep a stable fallback by ID.
	sort.SliceStable(ordered, func(i, j int) bool {
		a, b := ordered[i], ordered[j]
		aOrder, bOrder := a.ShotOrder, b.ShotOrder
		if aOrder > 0 && bOrder > 0 {
			return aOrder < bOrder
		}
		if aOrder > 0 {
			return true
		}
		if bOrder > 0 {
			return false
		}
		return a.ID < b.ID
	})

	for _, sb := range ordered {
		// Each storyboard exports exactly one material:
		// 1) latest succeeded GoodTake with a resolvable source
		// 2) otherwise latest succeeded take with a resolvable source
		var latestGood *models.Take
		var latestAny *models.Take

		better := func(a, b *models.Take) bool {
			if b == nil {
				return true
			}
			if a.CreatedAt.After(b.CreatedAt) {
				return true
			}
			if a.CreatedAt.Equal(b.CreatedAt) && a.ID > b.ID {
				return true
			}
			return false
		}

		for i := range sb.Takes {
			take := &sb.Takes[i]
			if take.Status != "Succeeded" {
				continue
			}

			videoSource := ""
			if take.LocalVideoPath != "" {
				abs := config.ToAbsolutePath(take.LocalVideoPath)
				if _, err := os.Stat(abs); err == nil {
					videoSource = abs
				}
			}
			if videoSource == "" {
				videoSource = strings.TrimSpace(take.VideoURL)
			}
			if videoSource == "" {
				continue
			}

			// Keep the chosen take pointers only; source is re-derived below to avoid duplication.
			if take.IsGood {
				if better(take, latestGood) {
					latestGood = take
				}
			}
			if better(take, latestAny) {
				latestAny = take
			}
		}

		chosen := latestGood
		if chosen == nil {
			chosen = latestAny
		}
		if chosen == nil {
			continue
		}

		videoSource := ""
		if chosen.LocalVideoPath != "" {
			abs := config.ToAbsolutePath(chosen.LocalVideoPath)
			if _, err := os.Stat(abs); err == nil {
				videoSource = abs
			}
		}
		if videoSource == "" {
			videoSource = strings.TrimSpace(chosen.VideoURL)
		}
		if videoSource == "" {
			continue
		}

		// Create filename: {index}_{shotNo?}_{sanitized_prompt}.mp4
		promptPart := sanitizeFilename(chosen.Prompt)
		shotNoRaw := strings.TrimSpace(sb.ShotNo)
		shotPart := ""
		if shotNoRaw != "" {
			shotPart = sanitizeFilename(shotNoRaw)
		}
		var filename string
		if shotPart != "" {
			filename = fmt.Sprintf("%03d_%s_%s.mp4", index, shotPart, promptPart)
		} else {
			filename = fmt.Sprintf("%03d_%s.mp4", index, promptPart)
		}

		exports = append(exports, ExportData{
			Filename: filename,
			VideoURL: videoSource,
			Duration: chosen.Duration,
		})
		index++
	}

	return exports
}

// CreateExportZIP creates a ZIP file containing all videos and FCPXML
func CreateExportZIP(w io.Writer, projectName string, exports []ExportData) error {
	zipWriter := zip.NewWriter(w)
	defer zipWriter.Close()

	remoteCache, cleanup, err := prefetchRemoteExportSources(exports, 3)
	if err != nil {
		return err
	}
	defer cleanup()

	// Default properties
	width, height := 1280, 720
	frameDuration := "100/2400s" // 24fps default

	// Inspect the first video to get properties if available
	if len(exports) > 0 {
		firstSrc := strings.TrimSpace(exports[0].VideoURL)
		if isHTTPURL(firstSrc) {
			if cachedPath, ok := remoteCache[firstSrc]; ok {
				if f, err := os.Open(cachedPath); err == nil {
					defer f.Close()
					w, h, fd, err := GetVideoProperties(f)
					if err == nil {
						width = w
						height = h
						frameDuration = fd
					}
				}
			}
		} else {
			abs := resolveLocalPath(firstSrc)
			if abs != "" {
				if f, err := os.Open(abs); err == nil {
					defer f.Close()
					w, h, fd, err := GetVideoProperties(f)
					if err == nil {
						width = w
						height = h
						frameDuration = fd
					}
				}
			}
		}
	}

	// Generate and add FCPXML
	fcpxmlData, err := GenerateFCPXML(projectName, exports, width, height, frameDuration)
	if err != nil {
		return fmt.Errorf("failed to generate FCPXML: %w", err)
	}

	fcpxmlFile, err := zipWriter.Create("project.fcpxml")
	if err != nil {
		return fmt.Errorf("failed to create fcpxml in zip: %w", err)
	}
	if _, err := fcpxmlFile.Write(fcpxmlData); err != nil {
		return fmt.Errorf("failed to write fcpxml: %w", err)
	}

	// Add each video (remote download or local file copy)
	for _, exp := range exports {
		if err := addVideoToZip(zipWriter, exp.Filename, exp.VideoURL, remoteCache); err != nil {
			return fmt.Errorf("failed to add video %s: %w", exp.Filename, err)
		}
	}

	return nil
}

// GetVideoProperties attempts to parse MP4 atoms to find resolution and frame rate
func GetVideoProperties(r io.ReadSeeker) (int, int, string, error) {
	// Simple atom walker
	buf := make([]byte, 8)
	var timescale uint32
	var width, height int

	// Reset seeker
	r.Seek(0, io.SeekStart)

	// We need to find moov -> trak -> mdia -> mdhd (for timescale)
	// and moov -> trak -> tkhd (for width/height)
	// For FPS, standard FCPXML notation is "100/{fps*100}s" or similar.
	// Actually FCPXML uses integer math. 25fps = 100/2500s. 24fps = 100/2400s.
	// timescale / sample_duration = fps.

	// Since full parsing is complex, we will search for specific atoms by walking.

	// Helper to read atoms
	readAtom := func() (string, int64, error) {
		if _, err := io.ReadFull(r, buf); err != nil {
			return "", 0, err
		}
		size := uint32(binary.BigEndian.Uint32(buf[0:4]))
		name := string(buf[4:8])
		var size64 int64 = int64(size)
		if size == 1 {
			// Extended size
			sysBuf := make([]byte, 8)
			if _, err := io.ReadFull(r, sysBuf); err != nil {
				return "", 0, err
			}
			size64 = int64(binary.BigEndian.Uint64(sysBuf))
		}
		return name, size64, nil
	}

	// Recursive finder is hard without struct definitions.
	// We will implement a simplified scanner that looks for 'moov' and reads it into memory if small enough,
	// or seeks into it.

	// Better approach: Use a proper function that takes a limit.

	fileSize, _ := r.Seek(0, io.SeekEnd)
	r.Seek(0, io.SeekStart)

	var parseAtoms func(offset int64, limit int64) error
	parseAtoms = func(offset int64, limit int64) error {
		current := offset
		for current < offset+limit {
			if _, err := r.Seek(current, io.SeekStart); err != nil {
				return err
			}
			name, size, err := readAtom()
			if err != nil {
				return err
			}

			if size == 0 {
				// Extend to end of file
				size = fileSize - current
			}

			payloadStart := current + 8
			if size == 1 {
				payloadStart += 8
			}
			payloadSize := size - (payloadStart - current)

			switch name {
			case "moov", "trak", "mdia", "minf", "stbl":
				// Container atoms, recurse
				if err := parseAtoms(payloadStart, payloadSize); err != nil {
					return err
				}
			case "mdhd":
				// Media Header
				// Version 1 byte, Flags 3 bytes
				// Creation time 4/8, Mod time 4/8, Timescale 4, Duration 4/8
				r.Seek(payloadStart, io.SeekStart)
				header := make([]byte, 4)
				io.ReadFull(r, header)
				version := header[0]

				if version == 1 {
					r.Seek(payloadStart+4+8+8, io.SeekStart) // Skip version+flags + create + mod (8 bytes each)
				} else {
					r.Seek(payloadStart+4+4+4, io.SeekStart) // Skip version+flags + create + mod (4 bytes each)
				}

				// Read Timescale
				io.ReadFull(r, header)
				timescale = binary.BigEndian.Uint32(header)

				// Read Duration (just for reference, not strict for FPS)
				if version == 1 {
					durBuf := make([]byte, 8)
					io.ReadFull(r, durBuf)
					// duration = uint64...
				} else {
					io.ReadFull(r, header)
					// duration = binary.BigEndian.Uint32(header)
				}

			case "tkhd":
				// Track Header
				// Version 1, Flags 3
				// create/mod...
				// Width/Height are at fixed offsets
				// version 0: 84 bytes matrix structure at end-ish
				// We need to look up spec.
				// Width and height are 16.16 fixed point values at the end of tkhd.
				// For version 0: duration is at offset 20 (4 bytes), reserved 12 bytes, layer 2, alt group 2, vol 2, reserved 2, matrix 36 bytes, width 4 bytes, height 4 bytes.
				// Offset to width: 4(ver/flags) + 4(create) + 4(mod) + 4(trackid) + 4(reserved) + 4(duration) + 8(reserved) + 2(layer) + 2(alt) + 2(vol) + 2(reserved) + 36(matrix) = 76 bytes?
				// Let's rely on standard offsets relative to payload.

				r.Seek(payloadStart, io.SeekStart)
				verBuf := make([]byte, 1)
				io.ReadFull(r, verBuf)
				version := verBuf[0]

				// Skip to width/height
				// Ver 0: Width at offset 76 (from start of tkhd data, excluding headers?)
				// Let's count bytes carefully.
				// struct {
				//   ver(1), flags(3)
				//   creation(4), mod(4), track(4), reserved(4), duration(4)
				//   reserved(8), layer(2), alt(2), vol(2), reserved(2)
				//   matrix(36)
				//   width(4), height(4)
				// }
				// 1+3+4+4+4+4+4 + 8+2+2+2+2 + 36 = 76.
				// Width is at 76, Height at 80.

				// Ver 1: creation(8), mod(8), track(4), reserved(4), duration(8)
				// 1+3+8+8+4+4+8 + ... same ...
				// 1+3+8+8+4+4+8 + 8+2+2+2+2 + 36 = 88.

				var seekOffset int64 = 76
				if version == 1 {
					seekOffset = 88
				}

				r.Seek(payloadStart+seekOffset, io.SeekStart)
				dimBuf := make([]byte, 8)
				if _, err := io.ReadFull(r, dimBuf); err == nil {
					wFixed := binary.BigEndian.Uint32(dimBuf[0:4])
					hFixed := binary.BigEndian.Uint32(dimBuf[4:8])
					width = int(wFixed >> 16)
					height = int(hFixed >> 16)
				}

			case "stts":
				// Time-to-sample
				// Used to calculate frame duration
				// ver(1), flags(3), count(4)
				// entries: count, duration
				// We assume constant frame rate, so first entry is enough.

				// Only if we haven't found a valid fps yet?
				// But we need to match it with timescale found in the SAME trak > mdia.
				// This implies we should track context.
				// For simplicity, we assume the first video track's properties apply.

				r.Seek(payloadStart+4, io.SeekStart) // Skip ver/flags
				countBuf := make([]byte, 4)
				io.ReadFull(r, countBuf)
				// count := binary.BigEndian.Uint32(countBuf)

				// Read first entry
				// sample_count(4), sample_delta(4)
				entryBuf := make([]byte, 8)
				io.ReadFull(r, entryBuf)
				// sampleCount := binary.BigEndian.Uint32(entryBuf[0:4])
				sampleDelta := binary.BigEndian.Uint32(entryBuf[4:8])

				if timescale > 0 && sampleDelta > 0 {
					// Found it!
					// Normalize frame duration
					return fmt.Errorf("FOUND_FPS:%s", matchFrameDuration(timescale, sampleDelta))
				}
			}

			current += size
		}
		return nil
	}

	// Run parser
	err := parseAtoms(0, fileSize)

	// Check if specialized error returned (hacky flow control but simple)
	frameDuration := "100/2500s" // Default fallback if not found
	if err != nil && strings.HasPrefix(err.Error(), "FOUND_FPS:") {
		frameDuration = strings.TrimPrefix(err.Error(), "FOUND_FPS:")
		err = nil
	}

	if width == 0 {
		width = 1280
	}
	if height == 0 {
		height = 720
	}

	return width, height, frameDuration, nil
}

// addVideoToZip downloads a video and adds it to the ZIP
func addVideoToZip(zw *zip.Writer, filename, url string, remoteCache map[string]string) error {
	src := strings.TrimSpace(url)
	videoFile, err := zw.Create(filename)
	if err != nil {
		return err
	}

	if isHTTPURL(src) {
		if cachedPath, ok := remoteCache[src]; ok {
			src = cachedPath
		} else {
			return downloadURLToWriter(context.Background(), src, videoFile)
		}
	}

	abs := resolveLocalPath(src)
	if abs == "" {
		return fmt.Errorf("invalid local video source: %q", src)
	}
	file, err := os.Open(abs)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.Copy(videoFile, file)
	return err
}

func isHTTPURL(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// resolveLocalPath converts a potentially relative/served path into an absolute filesystem path.
// Accepts:
// - absolute paths (/Users/...)
// - data-dir relative paths (downloads/xxx.mp4)
// - served paths (/downloads/xxx.mp4)
func resolveLocalPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	// If it looks like a URL path (e.g. /downloads/xxx.mp4), treat it as data-dir relative.
	if strings.HasPrefix(p, "/downloads/") || strings.HasPrefix(p, "/uploads/") {
		p = strings.TrimPrefix(p, "/")
	}
	abs := config.ToAbsolutePath(p)
	if _, err := os.Stat(abs); err == nil {
		return abs
	}
	return ""
}

// ExportProjectToZip is a convenience function that handles the full export process
func ExportProjectToZip(w io.Writer, project models.Project) error {
	exports := PrepareExportData(project.Storyboards)

	if len(exports) == 0 {
		return fmt.Errorf("no succeeded videos available for export")
	}

	return CreateExportZIP(w, project.Name, exports)
}

// GetExportFilename returns a safe filename for the ZIP download
func GetExportFilename(projectName string) string {
	safe := sanitizeFilename(projectName)
	return safe + "_export.zip"
}

// Cleanup removes temporary files (if we ever need a temp dir approach in future)
func Cleanup(tempDir string) error {
	if tempDir != "" {
		return os.RemoveAll(tempDir)
	}
	return nil
}

// GetTempDir creates a temporary directory for export operations
func GetTempDir() (string, error) {
	return os.MkdirTemp("", "seedance-export-*")
}

// DownloadVideo downloads a video to a local file
func DownloadVideo(url, destPath string) error {
	return DownloadURLToFile(url, destPath)
}

func prefetchRemoteExportSources(exports []ExportData, maxConcurrency int) (map[string]string, func(), error) {
	cache := map[string]string{}
	remoteSources := make([]string, 0)
	seen := map[string]struct{}{}
	for _, exp := range exports {
		src := strings.TrimSpace(exp.VideoURL)
		if !isHTTPURL(src) {
			continue
		}
		if _, ok := seen[src]; ok {
			continue
		}
		seen[src] = struct{}{}
		remoteSources = append(remoteSources, src)
	}

	if len(remoteSources) == 0 {
		return cache, func() {}, nil
	}

	if maxConcurrency <= 0 {
		maxConcurrency = 1
	}

	tempDir, err := os.MkdirTemp("", "spark-export-cache-*")
	if err != nil {
		return nil, func() {}, fmt.Errorf("failed to create export cache dir: %w", err)
	}

	cleanup := func() {
		_ = os.RemoveAll(tempDir)
	}

	var (
		firstErr error
		mu       sync.Mutex
		wg       sync.WaitGroup
		sem      = make(chan struct{}, maxConcurrency)
	)

	for index, src := range remoteSources {
		wg.Add(1)
		go func(source string, i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			filename := filepath.Join(tempDir, fmt.Sprintf("%03d.mp4", i))
			if err := DownloadVideo(source, filename); err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("failed to prefetch export source %s: %w", source, err)
				}
				mu.Unlock()
				return
			}

			mu.Lock()
			cache[source] = filename
			mu.Unlock()
		}(src, index)
	}

	wg.Wait()
	if firstErr != nil {
		cleanup()
		return nil, func() {}, firstErr
	}

	return cache, cleanup, nil
}

// CopyFileToZip copies a local file into a zip archive
func CopyFileToZip(zw *zip.Writer, srcPath, destName string) error {
	file, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer file.Close()

	w, err := zw.Create(destName)
	if err != nil {
		return err
	}

	_, err = io.Copy(w, file)
	return err
}

// GetVideoFilename creates the export filename for a storyboard
func GetVideoFilename(index int, prompt string) string {
	sanitized := sanitizeFilename(prompt)
	return fmt.Sprintf("%03d_%s.mp4", index, sanitized)
}

// EnsureDir creates directory if it doesn't exist
func EnsureDir(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return os.MkdirAll(dir, 0755)
	}
	return nil
}

// WriteToFile writes content to a file
func WriteToFile(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := EnsureDir(dir); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0644)
}

// Helper to normalize FPS to standard video rates
func matchFrameDuration(timescale, sampleDelta uint32) string {
	fps := float64(timescale) / float64(sampleDelta)

	// Standard rates tolerance
	tolerance := 0.01

	type StandardRate struct {
		FPS      float64
		Duration string
	}

	rates := []StandardRate{
		{23.976, "1001/24000s"},
		{24.0, "100/2400s"},
		{25.0, "100/2500s"},
		{29.97, "1001/30000s"},
		{30.0, "100/3000s"},
		{50.0, "100/5000s"},
		{59.94, "1001/60000s"},
		{60.0, "100/6000s"},
	}

	for _, r := range rates {
		if math.Abs(fps-r.FPS) < tolerance {
			return r.Duration
		}
	}

	// Fallback to raw exact fraction
	return fmt.Sprintf("%d/%ds", sampleDelta, timescale)
}
