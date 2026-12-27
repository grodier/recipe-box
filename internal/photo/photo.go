// Package photo turns the photos people upload into the JPEGs the app stores.
package photo

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"runtime"
	"sync"

	_ "golang.org/x/image/webp"
)

const (
	fullSize      = 2048
	thumbnailSize = 400

	maxBytes = 25_000_000
	// Why: decoding takes up to 24 bytes a pixel, and production has 512 MB in
	// all.
	maxPixels = 13_000_000
	// Why: these take at most 3 bytes a pixel, and phones make them with 50
	// megapixels.
	maxPlainJPEGPixels = 52_000_000
	// Why: a progressive JPEG's scan can cost a few bytes and still visit every
	// pixel, so a small file could keep the decoder busy for hours. Real ones
	// have about 10.
	maxScans = 100
	// Why: any other JPEG needs at most one scan for each of its colors.
	maxPlainJPEGScans = 4
)

// A RefusedError is why a photo can't be used, worded for the person who
// chose it. Any other error from Resize isn't about the photo.
type RefusedError string

const (
	errWrongType     RefusedError = "Photos must be JPEG, PNG or WebP"
	errTooManyBytes  RefusedError = "Photos must not be larger than 25 MB"
	errTooManyPixels RefusedError = "This photo has too many pixels. Try a smaller copy."
	errUnreadable    RefusedError = "This photo couldn't be read. Try another copy."
)

func (e RefusedError) Error() string { return string(e) }

// Why: one decode can take about 300 MB, so two at once could run the server
// out of memory.
var decoding sync.Mutex

// Resize reads a JPEG, PNG or WebP and returns two JPEGs of it: full, at most
// 2048px on its long side, and thumbnail, at most 400px. Neither is larger
// than the original. Both are turned upright, have white where the original
// was transparent, and carry none of its metadata, such as where it was taken.
func Resize(r io.Reader) (full, thumbnail []byte, err error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, nil, fmt.Errorf("read photo: %w", err)
	}
	if len(data) > maxBytes {
		return nil, nil, errTooManyBytes
	}

	img, err := decode(data)
	if err != nil {
		return nil, nil, err
	}
	if full, err = encode(img); err != nil {
		return nil, nil, err
	}
	if thumbnail, err = encode(shrink(img, thumbnailSize)); err != nil {
		return nil, nil, err
	}
	return full, thumbnail, nil
}

func decode(data []byte) (*image.RGBA, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if errors.Is(err, image.ErrFormat) {
		return nil, errWrongType
	}
	if err != nil || config.Width < 1 || config.Height < 1 {
		return nil, errUnreadable
	}

	var exif []byte
	limit := maxPixels
	switch format {
	case "jpeg":
		var progressive bool
		var scans int
		exif, progressive, scans = scanJPEG(data)
		if scans > maxScans || !progressive && scans > maxPlainJPEGScans {
			return nil, errUnreadable
		}
		if !progressive && (config.ColorModel == color.YCbCrModel || config.ColorModel == color.GrayModel) {
			limit = maxPlainJPEGPixels
		}
	case "png":
		exif = pngEXIF(data)
	case "webp":
		exif = webpEXIF(data)
	default:
		return nil, errWrongType
	}
	if int64(config.Width)*int64(config.Height) > int64(limit) {
		return nil, errTooManyPixels
	}

	decoding.Lock()
	defer decoding.Unlock()
	// Why: the last photo's memory is only garbage until a collection, and the
	// server can't hold it and this one's.
	runtime.GC()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errUnreadable
	}
	if format == "webp" {
		toFullRange(img)
	}
	return turn(shrink(img, fullSize), orientation(exif)), nil
}

// Why: lossy WebP stores brightness as 16 to 235 and color as 16 to 240, but
// the webp package returns those numbers as if they were 0 to 255, so white
// comes out grey (golang.org/x/image/webp has no option for it).
func toFullRange(img image.Image) {
	var planes *image.YCbCr
	switch img := img.(type) {
	case *image.YCbCr:
		planes = img
	case *image.NYCbCrA:
		planes = &img.YCbCr
	default:
		return
	}
	var luma, chroma [256]uint8
	for i := range 256 {
		luma[i] = uint8(min(255, max(0, (i-16)*255/219)))
		chroma[i] = uint8(min(255, max(0, 128+(i-128)*255/224)))
	}
	for i, v := range planes.Y {
		planes.Y[i] = luma[v]
	}
	for i := range planes.Cb {
		planes.Cb[i], planes.Cr[i] = chroma[planes.Cb[i]], chroma[planes.Cr[i]]
	}
}

func encode(img image.Image) ([]byte, error) {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, fmt.Errorf("encode photo: %w", err)
	}
	return b.Bytes(), nil
}
