package services

import (
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateThumbSet(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source.png")

	src := image.NewRGBA(image.Rect(0, 0, 1600, 800))
	draw.Draw(src, src.Bounds(), &image.Uniform{C: color.RGBA{R: 40, G: 120, B: 200, A: 255}}, image.Point{}, draw.Src)

	f, err := os.Create(srcPath)
	require.NoError(t, err)
	require.NoError(t, png.Encode(f, src))
	require.NoError(t, f.Close())

	widths := []int{100, 400, 1500}
	require.NoError(t, generateThumbSet(srcPath, widths))

	for _, width := range widths {
		cachePath := thumbCachePath(srcPath, width)
		cache, err := os.Open(cachePath)
		require.NoError(t, err)

		cfg, err := jpeg.DecodeConfig(cache)
		require.NoError(t, cache.Close())
		require.NoError(t, err)
		assert.Equal(t, width, cfg.Width)
		assert.Equal(t, width/2, cfg.Height)
	}

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		assert.NotContains(t, entry.Name(), ".tmp-")
	}
}

func TestThumbnailServiceQueueFullDoesNotBlock(t *testing.T) {
	svc := NewThumbnailService()
	svc.queue = make(chan string, 1)

	assert.True(t, svc.enqueue("first.jpg"))
	assert.False(t, svc.enqueue("second.jpg"))
	assert.Equal(t, "first.jpg", <-svc.queue)
}

func TestRemoveThumbnailCacheRemovesAllWidths(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source.png")

	cachePaths := []string{
		thumbCachePath(srcPath, 100),
		thumbCachePath(srcPath, 400),
		thumbCachePath(srcPath, 800),
		thumbCachePath(srcPath, 1500),
	}
	for _, cachePath := range cachePaths {
		require.NoError(t, os.WriteFile(cachePath, []byte("cache"), 0o644))
	}

	unrelated := filepath.Join(dir, "other.thumb_w100.jpg")
	require.NoError(t, os.WriteFile(unrelated, []byte("keep"), 0o644))

	require.NoError(t, removeThumbnailCache(srcPath))
	for _, cachePath := range cachePaths {
		assert.NoFileExists(t, cachePath)
	}
	assert.FileExists(t, unrelated)
}
