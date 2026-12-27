package photo

import (
	"bytes"
	"encoding/binary"
	"image"
)

var exifHeader = []byte("Exif\x00\x00")

// Why: this steps over stray bytes and a scan's data to the next marker, as
// image/jpeg does, so a crafted file can't look baseline here and progressive
// there, or hide scans.
func scanJPEG(data []byte) (exif []byte, progressive bool, scans int) {
	const (
		sof2 = 0xc2
		rst0 = 0xd0
		rst7 = 0xd7
		eoi  = 0xd9
		sos  = 0xda
		app1 = 0xe1
	)
	for data = data[2:]; len(data) >= 4; {
		if data[0] != 0xff || data[1] == 0xff {
			data = data[1:]
			continue
		}
		marker := data[1]
		data = data[2:]
		if marker == 0 || rst0 <= marker && marker <= rst7 {
			continue
		}
		if marker == eoi {
			break
		}
		n := int(binary.BigEndian.Uint16(data))
		if n < 2 || n > len(data) {
			break
		}
		segment := data[2:n]
		data = data[n:]
		switch marker {
		case sof2:
			progressive = true
		case sos:
			scans++
		case app1:
			if tiff, ok := bytes.CutPrefix(segment, exifHeader); ok && exif == nil {
				exif = tiff
			}
		}
	}
	return exif, progressive, scans
}

func pngEXIF(data []byte) []byte {
	const signature, crc = 8, 4
	for data = data[signature:]; len(data) >= 8; {
		n, name := uint64(binary.BigEndian.Uint32(data)), string(data[4:8])
		data = data[8:]
		if n+crc > uint64(len(data)) {
			break
		}
		if name == "eXIf" {
			return data[:n]
		}
		data = data[n+crc:]
	}
	return nil
}

func webpEXIF(data []byte) []byte {
	const riffHeader = 12
	for data = data[riffHeader:]; len(data) >= 8; {
		name, n := string(data[:4]), uint64(binary.LittleEndian.Uint32(data[4:]))
		data = data[8:]
		if n > uint64(len(data)) {
			break
		}
		if name == "EXIF" {
			return bytes.TrimPrefix(data[:n], exifHeader)
		}
		data = data[min(n+n%2, uint64(len(data))):]
	}
	return nil
}

func orientation(tiff []byte) int {
	const (
		unturned       = 1
		orientationTag = 0x0112
		short          = 3
		entrySize      = 12
	)
	if len(tiff) < 8 {
		return unturned
	}
	var order binary.ByteOrder
	switch string(tiff[:4]) {
	case "II*\x00":
		order = binary.LittleEndian
	case "MM\x00*":
		order = binary.BigEndian
	default:
		return unturned
	}
	start := uint64(order.Uint32(tiff[4:]))
	if start+2 > uint64(len(tiff)) {
		return unturned
	}
	count := order.Uint16(tiff[start:])
	entries := tiff[start+2:]
	for range count {
		if len(entries) < entrySize {
			break
		}
		if order.Uint16(entries) == orientationTag && order.Uint16(entries[2:]) == short {
			if o := int(order.Uint16(entries[8:])); 1 <= o && o <= 8 {
				return o
			}
			return unturned
		}
		entries = entries[entrySize:]
	}
	return unturned
}

func turn(src *image.RGBA, from int) *image.RGBA {
	if from == 1 {
		return src
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if from >= 5 {
		dst = image.NewRGBA(image.Rect(0, 0, h, w))
	}
	for y := range h {
		for x := range w {
			dx, dy := x, y
			switch from {
			case 2:
				dx = w - 1 - x
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dy = h - 1 - y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.SetRGBA(dx, dy, src.RGBAAt(x, y))
		}
	}
	return dst
}
