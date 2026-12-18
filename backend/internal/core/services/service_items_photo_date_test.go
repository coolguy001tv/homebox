package services

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/hay-kot/homebox/backend/internal/data/repo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPhotoDateFromFilename(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		want     string
	}{
		{name: "xiaomi heic", filename: "IMG_20261206_105844.HEIC", want: "2026-12-06"},
		{name: "xiaomi lowercase jpg", filename: "img_20261206_105844.jpg", want: "2026-12-06"},
		{name: "wechat export", filename: "mmexport1796218581960.jpg", want: "2026-12-02"},
		{name: "wechat export uppercase", filename: "MMEXPORT1796218581960.JPG", want: "2026-12-02"},
		{name: "invalid month", filename: "IMG_20261306_105844.HEIC", want: ""},
		{name: "invalid time", filename: "IMG_20261206_256000.HEIC", want: ""},
		{name: "too short wechat timestamp", filename: "mmexport123.jpg", want: ""},
		{name: "unrelated filename", filename: "photo.jpg", want: ""},
		{name: "empty filename", filename: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, photoDateFromFilename(tt.filename))
		})
	}
}

func TestParseEXIFDate(t *testing.T) {
	tests := []struct {
		value string
		want  string
		ok    bool
	}{
		{value: "2026:12:06 10:58:44", want: "2026-12-06", ok: true},
		{value: "2026:12:06 10:58:44\x00", want: "2026-12-06", ok: true},
		{value: " 2026:12:06 10:58:44 ", want: "2026-12-06", ok: true},
		{value: "2026:12:06", want: "2026-12-06", ok: true},
		{value: "0000:00:00 00:00:00", ok: false},
		{value: "2026:13:06 10:58:44", ok: false},
		{value: "not a date", ok: false},
		{value: "", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			got, ok := parseEXIFDate(tt.value)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPhotoDateForAttachment(t *testing.T) {
	t.Run("heic exif date", func(t *testing.T) {
		path := filepath.Join("testdata", "photo-exif.heic")
		assert.Equal(t, "2026-12-06", photoDateForAttachment(path, "photo-exif.heic"))
	})

	t.Run("filename fallback", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "IMG_20261206_105844.jpg")
		require.NoError(t, os.WriteFile(path, []byte("not an image"), 0o600))
		assert.Equal(t, "2026-12-06", photoDateForAttachment(path, filepath.Base(path)))
	})

	t.Run("unavailable date", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "photo.jpg")
		require.NoError(t, os.WriteFile(path, []byte("not an image"), 0o600))
		assert.Equal(t, "", photoDateForAttachment(path, filepath.Base(path)))
	})

	t.Run("no exif falls back to filename", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "mmexport1796218581960.jpg")
		require.NoError(t, os.WriteFile(path, []byte("not an image"), 0o600))
		assert.Equal(t, "2026-12-02", photoDateForAttachment(path, filepath.Base(path)))
	})
}

func TestItemService_AttachmentAddSuggestsPhotoDate(t *testing.T) {
	loc, err := tRepos.Locations.Create(context.Background(), tGroup.ID, repo.LocationCreate{
		Name:        "suggested-date-location",
		Description: "test",
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Locations.DeleteByGroup(context.Background(), tGroup.ID, loc.ID)
	})

	itm, err := tSvc.Items.Create(tCtx, repo.ItemCreate{
		Name:        "suggested-date-item",
		Description: "test",
		LocationID:  loc.ID,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Items.Delete(context.Background(), itm.ID)
	})

	f, err := os.Open(filepath.Join("testdata", "photo-exif.heic"))
	require.NoError(t, err)
	defer f.Close()

	after, err := tSvc.Items.AttachmentAdd(tCtx, itm.ID, "photo-exif.heic", "photo", f)
	require.NoError(t, err)
	require.Len(t, after.Attachments, 1)
	assert.Equal(t, "2026-12-06", after.SuggestedPurchaseTime)
	// The hint is not persisted and must not change the stored purchase date.
	assert.Equal(t, "", after.PurchaseTime.String())

	stored, err := tRepos.Items.GetOneByGroup(context.Background(), tGroup.ID, itm.ID)
	require.NoError(t, err)
	assert.Equal(t, "", stored.SuggestedPurchaseTime)
	assert.Equal(t, "", stored.PurchaseTime.String())

	err = tSvc.Items.AttachmentDelete(context.Background(), tGroup.ID, itm.ID, after.Attachments[0].ID)
	require.NoError(t, err)
}

func TestImportService_ImportAttachmentSuggestsPhotoDate(t *testing.T) {
	importDir := t.TempDir()
	source := filepath.Join(importDir, "IMG_20261206_105844.HEIC")
	data, err := os.ReadFile(filepath.Join("testdata", "photo-exif.heic"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(source, data, 0o600))

	loc, err := tRepos.Locations.Create(context.Background(), tGroup.ID, repo.LocationCreate{
		Name:        "import-suggested-date-location",
		Description: "test",
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Locations.DeleteByGroup(context.Background(), tGroup.ID, loc.ID)
	})

	itm, err := tSvc.Items.Create(tCtx, repo.ItemCreate{
		Name:        "import-suggested-date-item",
		Description: "test",
		LocationID:  loc.ID,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Items.Delete(context.Background(), itm.ID)
	})

	svc := &ImportService{
		repo:       tRepos,
		importDirs: []string{importDir},
		thumbnails: tSvc.Thumbnails,
	}

	after, err := svc.ImportAttachment(tCtx, itm.ID, source, "photo")
	require.NoError(t, err)
	require.Len(t, after.Attachments, 1)
	assert.Equal(t, "2026-12-06", after.SuggestedPurchaseTime)
	assert.Equal(t, "", after.PurchaseTime.String())

	err = tSvc.Items.AttachmentDelete(context.Background(), tGroup.ID, itm.ID, after.Attachments[0].ID)
	require.NoError(t, err)
}
