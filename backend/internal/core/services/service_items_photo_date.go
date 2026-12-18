package services

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gen2brain/heic"
)

const photoDateLayout = "2006-01-02"

var (
	// Xiaomi/Android camera style: IMG_20261206_105844.HEIC
	cameraFilenameDateRe = regexp.MustCompile(`(?i)^IMG_(\d{8})_(\d{6})`)
	// WeChat export style: mmexport1796218581960.jpg (13-digit epoch milliseconds)
	wechatFilenameDateRe = regexp.MustCompile(`(?i)^mmexport(\d{13})`)
	// HomeBox keeps date-only values on UTC+8 calendar dates.
	utc8Zone = time.FixedZone("UTC+8", 8*60*60)
)

// photoDateForAttachment derives a date-only purchase date hint (YYYY-MM-DD)
// for a newly inserted photo. It prefers the EXIF DateTimeOriginal of
// HEIC/HEIF files and falls back to well-known filename patterns. An empty
// string means that no usable date could be obtained; callers must not treat
// that as an error.
func photoDateForAttachment(path, filename string) string {
	if date, ok := photoDateFromHEIC(path, filename); ok {
		return date
	}
	return photoDateFromFilename(filename)
}

func photoDateFromHEIC(path, filename string) (string, bool) {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".heic", ".heif":
	default:
		return "", false
	}

	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer func() { _ = f.Close() }()

	exif, err := heic.DecodeExif(f)
	if err != nil || exif == nil {
		return "", false
	}

	return parseEXIFDate(exif.DateTimeOriginal)
}

func parseEXIFDate(value string) (string, bool) {
	value = strings.TrimSpace(strings.TrimRight(value, "\x00"))
	if value == "" {
		return "", false
	}

	for _, layout := range []string{"2006:01:02 15:04:05", "2006:01:02"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t.Format(photoDateLayout), true
		}
	}
	return "", false
}

func photoDateFromFilename(filename string) string {
	base := filepath.Base(filename)

	if m := cameraFilenameDateRe.FindStringSubmatch(base); m != nil {
		if t, err := time.Parse("20060102 150405", m[1]+" "+m[2]); err == nil {
			return t.Format(photoDateLayout)
		}
	}

	if m := wechatFilenameDateRe.FindStringSubmatch(base); m != nil {
		ms, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			return ""
		}
		return time.UnixMilli(ms).In(utc8Zone).Format(photoDateLayout)
	}

	return ""
}
