package services

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	// Register additional image decoders (blank imports trigger init())
	_ "github.com/gen2brain/heic"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// ThumbnailQuality is the JPEG quality for generated thumbnails (1-100).
const ThumbnailQuality = 85

const thumbnailQueueSize = 32

var attachmentThumbnailWidths = []int{100, 400, 1500}

// ThumbnailService prewarms attachment thumbnails with one bounded background worker.
// shortcut: queued jobs are lost on restart, request-time generation is the fallback.
type ThumbnailService struct {
	queue chan string
	locks thumbSourceLocks
}

// NewThumbnailService creates a thumbnail prewarm queue.
func NewThumbnailService() *ThumbnailService {
	return &ThumbnailService{
		queue: make(chan string, thumbnailQueueSize),
		locks: thumbSourceLocks{
			entries: make(map[string]*thumbSourceLock),
		},
	}
}

// Run processes thumbnail prewarm jobs serially until the process exits.
func (svc *ThumbnailService) Run() {
	for srcPath := range svc.queue {
		if err := svc.ensure(srcPath, attachmentThumbnailWidths); err != nil {
			log.Warn().
				Err(err).
				Str("src", srcPath).
				Msg("failed to prewarm attachment thumbnails")
		}
	}
}

// Enqueue schedules attachment thumbnail prewarming without blocking the caller.
func (svc *ThumbnailService) Enqueue(srcPath string) {
	if svc == nil || srcPath == "" || !imageExtensions[strings.ToLower(filepath.Ext(srcPath))] {
		return
	}

	if !svc.enqueue(srcPath) {
		log.Warn().
			Str("src", srcPath).
			Int("capacity", cap(svc.queue)).
			Msg("attachment thumbnail queue is full; relying on request-time generation")
	}
}

func (svc *ThumbnailService) enqueue(srcPath string) bool {
	select {
	case svc.queue <- srcPath:
		return true
	default:
		return false
	}
}

func (svc *ThumbnailService) ensure(srcPath string, widths []int) error {
	if svc == nil {
		return generateThumbSet(srcPath, widths)
	}

	unlock := svc.lockSource(srcPath)
	defer unlock()

	return generateThumbSet(srcPath, widths)
}

func (svc *ThumbnailService) lockSource(srcPath string) func() {
	if svc == nil {
		return func() {}
	}

	return svc.locks.lock(srcPath)
}

type thumbSourceLock struct {
	mu   sync.Mutex
	refs int
}

type thumbSourceLocks struct {
	mu      sync.Mutex
	entries map[string]*thumbSourceLock
}

func (locks *thumbSourceLocks) lock(srcPath string) func() {
	locks.mu.Lock()
	entry := locks.entries[srcPath]
	if entry == nil {
		entry = &thumbSourceLock{}
		locks.entries[srcPath] = entry
	}
	entry.refs++
	locks.mu.Unlock()

	entry.mu.Lock()

	return func() {
		entry.mu.Unlock()

		locks.mu.Lock()
		entry.refs--
		if entry.refs == 0 {
			delete(locks.entries, srcPath)
		}
		locks.mu.Unlock()
	}
}

// Thumbnail returns the filesystem path to a thumbnail of the given width.
// If the thumbnail already exists on disk it is returned immediately.
// Otherwise the source image is decoded, resized, encoded as JPEG, and cached.
func (svc *ItemService) Thumbnail(ctx context.Context, attachmentID uuid.UUID, width int) (string, error) {
	doc, err := svc.AttachmentPath(ctx, attachmentID)
	if err != nil {
		return "", fmt.Errorf("thumbnail: get attachment: %w", err)
	}

	srcPath := doc.Path

	if width <= 0 {
		return srcPath, nil
	}

	cachePath := thumbCachePath(srcPath, width)

	if _, err := os.Stat(cachePath); err == nil {
		return cachePath, nil
	}

	if err := svc.thumbnails.ensure(srcPath, []int{width}); err != nil {
		log.Err(err).
			Str("src", srcPath).
			Str("cache", cachePath).
			Int("width", width).
			Msg("failed to generate thumbnail, falling back to original")
		return srcPath, nil
	}

	return cachePath, nil
}

// thumbCachePath derives the cache filename for a given source path and width.
func thumbCachePath(srcPath string, width int) string {
	ext := strings.ToLower(filepath.Ext(srcPath))
	base := strings.TrimSuffix(srcPath, ext)
	return fmt.Sprintf("%s.thumb_w%d.jpg", base, width)
}

func thumbCacheGlob(srcPath string) string {
	ext := strings.ToLower(filepath.Ext(srcPath))
	base := strings.TrimSuffix(srcPath, ext)
	return fmt.Sprintf("%s.thumb_w*.jpg", base)
}

func removeThumbnailCache(srcPath string) error {
	matches, err := filepath.Glob(thumbCacheGlob(srcPath))
	if err != nil {
		return err
	}

	for _, match := range matches {
		if err := os.Remove(match); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}

	return nil
}

type thumbTarget struct {
	path  string
	width int
}

func generateThumbSet(srcPath string, widths []int) error {
	targets := make([]thumbTarget, 0, len(widths))
	for _, width := range widths {
		if width <= 0 {
			continue
		}

		cachePath := thumbCachePath(srcPath, width)
		if _, err := os.Stat(cachePath); err == nil {
			continue
		}
		targets = append(targets, thumbTarget{path: cachePath, width: width})
	}

	return generateThumbs(srcPath, targets)
}

// generateThumb reads srcPath, resizes to the given width (height proportional),
// and writes a JPEG to cachePath.
func generateThumb(srcPath, cachePath string, width int) error {
	return generateThumbs(srcPath, []thumbTarget{{path: cachePath, width: width}})
}

func generateThumbs(srcPath string, targets []thumbTarget) error {
	if len(targets) == 0 {
		return nil
	}

	src, err := imaging.Open(srcPath, imaging.AutoOrientation(true))
	if err != nil {
		return fmt.Errorf("open source: %w", err)
	}

	bounds := src.Bounds()
	for _, target := range targets {
		img := src
		if bounds.Dx() > target.width {
			img = imaging.Resize(src, target.width, 0, imaging.Lanczos)
		}

		if err := saveJPEG(img, target.path); err != nil {
			return err
		}
	}

	return nil
}

// saveJPEG encodes img as a JPEG file at the given path with the default quality.
func saveJPEG(img image.Image, path string) error {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create cache file: %w", err)
	}
	tempPath := f.Name()
	defer func() {
		_ = f.Close()
		_ = os.Remove(tempPath)
	}()

	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: ThumbnailQuality}); err != nil {
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	if err := os.Rename(tempPath, path); err != nil {
		// Another generator may have published the same cache after our stat check.
		if _, statErr := os.Stat(path); statErr == nil {
			return nil
		}
		return fmt.Errorf("publish cache file: %w", err)
	}

	return nil
}
