package photo_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/grodier/recipe-box/internal/photo"
)

var (
	red   = color.RGBA{255, 0, 0, 255}
	blue  = color.RGBA{0, 0, 255, 255}
	white = color.RGBA{255, 255, 255, 255}
)

func TestResizeSizes(t *testing.T) {
	tests := []struct {
		name           string
		w, h           int
		fullW, fullH   int
		thumbW, thumbH int
	}{
		{"landscape", 4000, 3000, 2048, 1536, 400, 300},
		{"portrait", 1500, 3000, 1024, 2048, 200, 400},
		{"exactly full size", 2048, 1024, 2048, 1024, 400, 200},
		{"between the two sizes", 1000, 500, 1000, 500, 400, 200},
		{"smaller than a thumbnail", 100, 50, 100, 50, 100, 50},
		{"one pixel high", 5000, 1, 2048, 1, 400, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			full, thumbnail := resize(t, jpegOf(t, filled(tt.w, tt.h, blue)))
			checkPhoto(t, "full", full, tt.fullW, tt.fullH, map[image.Point]color.RGBA{{}: blue, {X: tt.fullW - 1, Y: tt.fullH - 1}: blue})
			checkPhoto(t, "thumbnail", thumbnail, tt.thumbW, tt.thumbH, map[image.Point]color.RGBA{{}: blue, {X: tt.thumbW - 1, Y: tt.thumbH - 1}: blue})
		})
	}
}

func TestResizeAcceptsJPEGPNGAndWebP(t *testing.T) {
	halves := filled(40, 20, red)
	draw.Draw(halves, image.Rect(20, 0, 40, 20), image.NewUniform(blue), image.Point{}, draw.Src)

	files := map[string][]byte{
		"JPEG":             jpegOf(t, halves),
		"progressive JPEG": testdata(t, "progressive.jpg"),
		"CMYK JPEG":        testdata(t, "cmyk.jpg"),
		"PNG":              pngOf(t, halves),
		"WebP":             testdata(t, "lossy.webp"),
	}
	for name, file := range files {
		t.Run(name, func(t *testing.T) {
			full, _ := resize(t, file)
			checkPhoto(t, "full", full, 40, 20, map[image.Point]color.RGBA{{X: 8, Y: 10}: red, {X: 32, Y: 10}: blue})
		})
	}
}

func TestResizeAveragesDetail(t *testing.T) {
	stripes := filled(4096, 64, white)
	for x := 0; x < 4096; x += 2 {
		draw.Draw(stripes, image.Rect(x, 0, x+1, 64), image.Black, image.Point{}, draw.Src)
	}
	full, thumbnail := resize(t, pngOf(t, stripes))
	grey := color.RGBA{128, 128, 128, 255}
	checkPhoto(t, "full", full, 2048, 32, map[image.Point]color.RGBA{{X: 0, Y: 0}: grey, {X: 1001, Y: 16}: grey})
	checkPhoto(t, "thumbnail", thumbnail, 400, 6, map[image.Point]color.RGBA{{X: 0, Y: 0}: grey, {X: 201, Y: 3}: grey})
}

func TestResizeRefusesOtherTypes(t *testing.T) {
	var animated bytes.Buffer
	if err := gif.Encode(&animated, filled(10, 10, red), nil); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"GIF":           animated.String(),
		"HEIC":          "\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic",
		"SVG":           `<svg xmlns="http://www.w3.org/2000/svg"/>`,
		"an empty file": "",
	}
	for name, file := range files {
		t.Run(name, func(t *testing.T) {
			checkRefused(t, strings.NewReader(file), "Photos must be JPEG, PNG or WebP")
		})
	}
}

// Why: the layouts are the EXIF specification's table of orientations, which
// says where the photo's first row and column are when it's upright.
func TestResizeTurnsUpright(t *testing.T) {
	upright := []string{
		"RG",
		"BK",
		"YM",
	}
	stored := map[int][]string{
		1: {"RG", "BK", "YM"},
		2: {"GR", "KB", "MY"},
		3: {"MY", "KB", "GR"},
		4: {"YM", "BK", "RG"},
		5: {"RBY", "GKM"},
		6: {"GKM", "RBY"},
		7: {"MKG", "YBR"},
		8: {"YBR", "MKG"},
	}
	colors := map[byte]color.RGBA{
		'R': red, 'G': {0, 255, 0, 255}, 'B': blue,
		'K': {0, 0, 0, 255}, 'Y': {255, 255, 0, 255}, 'M': {255, 0, 255, 255},
	}
	const block = 32
	want := map[image.Point]color.RGBA{}
	for y, row := range upright {
		for x := range len(row) {
			want[image.Pt(x*block+block/2, y*block+block/2)] = colors[row[x]]
		}
	}

	for orientation, layout := range stored {
		img := image.NewRGBA(image.Rect(0, 0, len(layout[0])*block, len(layout)*block))
		for y, row := range layout {
			for x := range len(row) {
				draw.Draw(img, image.Rect(x*block, y*block, (x+1)*block, (y+1)*block), image.NewUniform(colors[row[x]]), image.Point{}, draw.Src)
			}
		}
		for _, order := range []binary.AppendByteOrder{binary.BigEndian, binary.LittleEndian} {
			tiff := orientationTIFF(order, uint16(orientation))
			full, thumbnail := resize(t, withSegment(jpegOf(t, img), 0xe1, "Exif\x00\x00"+tiff))
			checkPhoto(t, "full JPEG", full, 2*block, 3*block, want)
			checkPhoto(t, "JPEG thumbnail", thumbnail, 2*block, 3*block, want)

			full, _ = resize(t, withChunk(pngOf(t, img), "eXIf", tiff))
			checkPhoto(t, "full PNG", full, 2*block, 3*block, want)
		}
	}

	full, _ := resize(t, testdata(t, "rotated.webp"))
	checkPhoto(t, "full WebP", full, 20, 40, map[image.Point]color.RGBA{{X: 10, Y: 8}: red, {X: 10, Y: 32}: blue})
}

func TestResizeIgnoresBrokenEXIF(t *testing.T) {
	good := orientationTIFF(binary.BigEndian, 6)
	broken := map[string]string{
		"empty":                    "",
		"not TIFF":                 "nonsense, but long enough",
		"table past the end":       "MM\x00*\xff\xff\xff\xff" + good[8:],
		"more entries than bytes":  "MM\x00*\x00\x00\x00\x08\xff\xff\x01\x00\x00\x03",
		"cut off in the entry":     good[:len(good)-8],
		"orientation out of range": orientationTIFF(binary.BigEndian, 9),
	}
	for name, tiff := range broken {
		t.Run(name, func(t *testing.T) {
			file := withSegment(jpegOf(t, filled(40, 20, red)), 0xe1, "Exif\x00\x00"+tiff)
			full, _ := resize(t, file)
			checkPhoto(t, "full", full, 40, 20, nil)
		})
	}
}

func TestResizeDropsMetadata(t *testing.T) {
	const place = "GPS 41.8902N 12.4922E"
	exif := "Exif\x00\x00" + orientationTIFF(binary.BigEndian, 1) + place
	img := filled(40, 20, red)

	inJPEG := jpegOf(t, img)
	inJPEG = withSegment(inJPEG, 0xfe, place)
	inJPEG = withSegment(inJPEG, 0xe1, "http://ns.adobe.com/xap/1.0/\x00"+place)
	inJPEG = withSegment(inJPEG, 0xe1, exif)
	inPNG := withChunk(pngOf(t, img), "eXIf", exif[6:])
	inPNG = withChunk(inPNG, "tEXt", "Comment\x00"+place)

	for name, file := range map[string][]byte{"JPEG": inJPEG, "PNG": inPNG, "WebP": testdata(t, "rotated.webp")} {
		t.Run(name, func(t *testing.T) {
			full, thumbnail := resize(t, file)
			for _, out := range [][]byte{full, thumbnail} {
				for _, s := range []string{place, "Exif", "MM\x00*", "II*\x00", "ns.adobe.com"} {
					if bytes.Contains(out, []byte(s)) {
						t.Errorf("the stored JPEG still has %q", s)
					}
				}
			}
		})
	}
}

func TestResizePutsWhiteBehindTransparency(t *testing.T) {
	halfClear := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	draw.Draw(halfClear, image.Rect(0, 0, 20, 20), image.NewUniform(red), image.Point{}, draw.Src)

	files := map[string][]byte{
		"PNG":           pngOf(t, halfClear),
		"lossless WebP": testdata(t, "transparent.webp"),
		"lossy WebP":    testdata(t, "transparent-lossy.webp"),
	}
	for name, file := range files {
		t.Run(name, func(t *testing.T) {
			full, _ := resize(t, file)
			checkPhoto(t, "full", full, 40, 20, map[image.Point]color.RGBA{{X: 8, Y: 10}: red, {X: 34, Y: 10}: white})
		})
	}
}

func TestResizeRefusesTooManyPixels(t *testing.T) {
	const (
		message    = "This photo has too many pixels. Try a smaller copy."
		unreadable = "This photo couldn't be read. Try another copy."
	)
	baseline := jpegOf(t, filled(16, 16, red))
	progressive := testdata(t, "progressive.jpg")

	// Why: these files hold only a few pixels, so one that passes the limit is
	// refused as unreadable instead.
	tests := []struct {
		name    string
		file    []byte
		message string
	}{
		{"a phone's 48-megapixel JPEG passes", withJPEGSize(t, baseline, 8064, 6048), unreadable},
		{"35-megapixel greyscale JPEG passes", withJPEGSize(t, jpegOf(t, image.NewGray(image.Rect(0, 0, 16, 16))), 7000, 5000), unreadable},
		{"60-megapixel JPEG", withJPEGSize(t, baseline, 10000, 6000), message},
		{"progressive 12-megapixel JPEG passes", withJPEGSize(t, progressive, 4000, 3000), unreadable},
		{"progressive 24-megapixel JPEG", withJPEGSize(t, progressive, 6000, 4000), message},
		{"progressive JPEG after stray bytes", insert(withJPEGSize(t, progressive, 6000, 4000), 2, "\xff\x00\x00\xff\xd0"), message},
		{"24-megapixel CMYK JPEG", withJPEGSize(t, testdata(t, "cmyk.jpg"), 6000, 4000), message},
		{"12-megapixel PNG passes", withPNGSize(pngOf(t, filled(16, 16, red)), 4000, 3000), unreadable},
		{"24-megapixel PNG", withPNGSize(pngOf(t, filled(16, 16, red)), 6000, 4000), message},
		{"PNG claiming the most pixels it can", withPNGSize(pngOf(t, filled(16, 16, red)), 1<<31-1, 1<<31-1), unreadable},
		{"PNG claiming 2.5 gigapixels", withPNGSize(pngOf(t, filled(16, 16, red)), 50000, 50000), message},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRefused(t, bytes.NewReader(tt.file), tt.message)
		})
	}
}

func TestResizeRefusesTooManyScans(t *testing.T) {
	progressive := testdata(t, "progressive.jpg")
	full, _ := resize(t, withRepeatedLastScan(progressive, 50))
	checkPhoto(t, "50 more scans", full, 40, 20, nil)
	checkRefused(t, bytes.NewReader(withRepeatedLastScan(progressive, 101)), "This photo couldn't be read. Try another copy.")

	baseline := jpegOf(t, filled(40, 20, red))
	full, _ = resize(t, withRepeatedLastScan(baseline, 3))
	checkPhoto(t, "4 baseline scans", full, 40, 20, nil)
	checkRefused(t, bytes.NewReader(withRepeatedLastScan(baseline, 4)), "This photo couldn't be read. Try another copy.")
}

func TestResizeRefusesTooManyBytes(t *testing.T) {
	file := io.MultiReader(bytes.NewReader(jpegOf(t, filled(16, 16, red))), zeros{})
	checkRefused(t, file, "Photos must not be larger than 25 MB")
}

func TestResizeRefusesCutOffFiles(t *testing.T) {
	img := filled(400, 300, red)
	files := map[string][]byte{
		"JPEG": jpegOf(t, img),
		"PNG":  pngOf(t, img),
		"WebP": testdata(t, "lossy.webp"),
	}
	for name, file := range files {
		t.Run(name, func(t *testing.T) {
			checkRefused(t, bytes.NewReader(file[:len(file)/2]), "This photo couldn't be read. Try another copy.")
		})
	}
}

func TestResizeFailedReadIsNotARefusal(t *testing.T) {
	_, _, err := photo.Resize(iotest.ErrReader(io.ErrUnexpectedEOF))
	var refused photo.RefusedError
	if !errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &refused) {
		t.Errorf("Resize error = %v, want the reader's own error", err)
	}
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func resize(t *testing.T, file []byte) (full, thumbnail []byte) {
	t.Helper()
	full, thumbnail, err := photo.Resize(bytes.NewReader(file))
	if err != nil {
		t.Fatalf("Resize: %v", err)
	}
	return full, thumbnail
}

func checkRefused(t *testing.T, r io.Reader, message string) {
	t.Helper()
	_, _, err := photo.Resize(r)
	var refused photo.RefusedError
	if !errors.As(err, &refused) || refused.Error() != message {
		t.Errorf("Resize error = %v, want a refusal with %q", err, message)
	}
}

func checkPhoto(t *testing.T, name string, file []byte, w, h int, want map[image.Point]color.RGBA) {
	t.Helper()
	img, err := jpeg.Decode(bytes.NewReader(file))
	if err != nil {
		t.Fatalf("%s: not a JPEG: %v", name, err)
	}
	if got := img.Bounds().Size(); got != image.Pt(w, h) {
		t.Fatalf("%s is %v, want %dx%d", name, got, w, h)
	}
	for p, c := range want {
		got := color.RGBAModel.Convert(img.At(p.X, p.Y)).(color.RGBA)
		if !near(got.R, c.R) || !near(got.G, c.G) || !near(got.B, c.B) {
			t.Errorf("%s at %v is %v, want about %v", name, p, got, c)
		}
	}
}

func near(a, b uint8) bool {
	return max(a, b)-min(a, b) <= 12
}

func filled(w, h int, c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Rect, image.NewUniform(c), image.Point{}, draw.Src)
	return img
}

func jpegOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func pngOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func testdata(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
