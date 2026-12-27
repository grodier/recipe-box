// Package photo turns the photos people upload into the JPEGs the app stores.
package photo

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"sync"

	"golang.org/x/image/webp"
)

const (
	fullSize      = 2048
	thumbnailSize = 400

	maxBytes = 25_000_000
	// Why: production has 512 MB in all. This fits a phone's 50-megapixel JPEG.
	maxDecodedBytes = 210_000_000
)

// A RefusedError is why a photo can't be used, worded for the person who
// chose it. Any other error from Resize isn't about the photo.
type RefusedError string

const (
	ErrType         RefusedError = "Photos must be JPEG, PNG or WebP"
	ErrTooManyBytes RefusedError = "Photos must not be larger than 25 MB"
	// ErrTooManyPixels refuses a photo that would take too much memory to
	// decode, however small its file. The limit is about 50 megapixels, and
	// lower for formats that decode to more bytes a pixel.
	ErrTooManyPixels RefusedError = "This photo has too many pixels. Try a smaller copy."
	ErrUnreadable    RefusedError = "This photo couldn't be read. Try another copy."
)

func (e RefusedError) Error() string { return string(e) }

// Why: one decode can take up to maxDecodedBytes, so two at once could run the
// server out of memory.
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
		return nil, nil, ErrTooManyBytes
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
	var (
		readConfig    func(io.Reader) (image.Config, error)
		readImage     func(io.Reader) (image.Image, error)
		exif          []byte
		bytesPerPixel int
	)
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg":
		readConfig, readImage = jpeg.DecodeConfig, jpeg.Decode
		var progressive bool
		exif, progressive = scanJPEG(data)
		bytesPerPixel = 4
		// Why: a progressive JPEG also keeps a 4-byte coefficient for each of
		// its samples until the last scan.
		if progressive {
			bytesPerPixel = 16
		}
	case "image/png":
		readConfig, readImage = png.DecodeConfig, png.Decode
		exif = pngEXIF(data)
		// Why: an interlaced PNG is decoded in passes, then copied together.
		bytesPerPixel = 8
	case "image/webp":
		readConfig, readImage = webp.DecodeConfig, decodeWebP
		exif = webpEXIF(data)
		// Why: transparency is decoded as a second image.
		bytesPerPixel = 8
	default:
		return nil, ErrType
	}

	config, err := readConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 {
		return nil, ErrUnreadable
	}
	switch config.ColorModel {
	case color.RGBA64Model, color.NRGBA64Model, color.CMYKModel:
		bytesPerPixel *= 2
	case color.RGBAModel:
		// Why: a JPEG stored as RGB or CMYK is decoded, then converted.
		if contentType == "image/jpeg" {
			bytesPerPixel *= 2
		}
	}
	if int64(config.Width)*int64(config.Height) > int64(maxDecodedBytes/bytesPerPixel) {
		return nil, ErrTooManyPixels
	}

	decoding.Lock()
	defer decoding.Unlock()
	img, err := readImage(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnreadable
	}
	return upright(shrink(img, fullSize), orientation(exif)), nil
}

// Why: lossy WebP stores brightness as 16 to 235 and color as 16 to 240, but
// the webp package returns those numbers as if they were 0 to 255, so white
// comes out grey (golang.org/x/image/webp has no option for it).
func decodeWebP(r io.Reader) (image.Image, error) {
	img, err := webp.Decode(r)
	if err != nil {
		return nil, err
	}
	switch img := img.(type) {
	case *image.YCbCr:
		stretch(img)
	case *image.NYCbCrA:
		stretch(&img.YCbCr)
	}
	return img, nil
}

func stretch(img *image.YCbCr) {
	var luma, chroma [256]uint8
	for i := range 256 {
		luma[i] = uint8(min(255, max(0, (i-16)*255/219)))
		chroma[i] = uint8(min(255, max(0, 128+(i-128)*255/224)))
	}
	for i, v := range img.Y {
		img.Y[i] = luma[v]
	}
	for i := range img.Cb {
		img.Cb[i], img.Cr[i] = chroma[img.Cb[i]], chroma[img.Cr[i]]
	}
}

func encode(img image.Image) ([]byte, error) {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, fmt.Errorf("encode photo: %w", err)
	}
	return b.Bytes(), nil
}
