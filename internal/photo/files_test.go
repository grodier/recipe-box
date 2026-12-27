package photo_test

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"slices"
	"strings"
	"testing"
)

func insert(file []byte, at int, s string) []byte {
	return slices.Insert(slices.Clone(file), at, []byte(s)...)
}

func withSegment(jpeg []byte, marker byte, content string) []byte {
	segment := binary.BigEndian.AppendUint16([]byte{0xff, marker}, uint16(len(content)+2))
	return insert(jpeg, 2, string(segment)+content)
}

func withJPEGSize(t *testing.T, jpeg []byte, w, h uint16) []byte {
	t.Helper()
	at := max(bytes.Index(jpeg, []byte("\xff\xc0\x00")), bytes.Index(jpeg, []byte("\xff\xc2\x00")))
	if at < 0 {
		t.Fatal("no frame header in the JPEG")
	}
	out := slices.Clone(jpeg)
	binary.BigEndian.PutUint16(out[at+5:], h)
	binary.BigEndian.PutUint16(out[at+7:], w)
	return out
}

func withRepeatedLastScan(jpeg []byte, times int) []byte {
	scan := jpeg[bytes.LastIndex(jpeg, []byte("\xff\xda")) : len(jpeg)-2]
	return insert(jpeg, len(jpeg)-2, strings.Repeat(string(scan), times))
}

const pngHeaderEnd = 33

func withChunk(png []byte, name, content string) []byte {
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(content)))
	chunk = append(chunk, name+content...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))
	return insert(png, pngHeaderEnd, string(chunk))
}

func withPNGSize(png []byte, w, h uint32) []byte {
	out := slices.Clone(png)
	binary.BigEndian.PutUint32(out[16:], w)
	binary.BigEndian.PutUint32(out[20:], h)
	binary.BigEndian.PutUint32(out[pngHeaderEnd-4:], crc32.ChecksumIEEE(out[12:pngHeaderEnd-4]))
	return out
}

func orientationTIFF(order binary.AppendByteOrder, orientation uint16) string {
	b := []byte("II*\x00")
	if order == binary.AppendByteOrder(binary.BigEndian) {
		b = []byte("MM\x00*")
	}
	b = order.AppendUint32(b, 8)
	b = order.AppendUint16(b, 1)
	b = order.AppendUint16(b, 0x0112)
	b = order.AppendUint16(b, 3)
	b = order.AppendUint32(b, 1)
	b = order.AppendUint16(b, orientation)
	b = order.AppendUint16(b, 0)
	return string(order.AppendUint32(b, 0))
}
