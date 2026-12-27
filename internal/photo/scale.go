package photo

import (
	"image"
	"image/draw"
)

// Why: golang.org/x/image/draw's good scalers hold 32 bytes for every source
// row times target column, 400 MB for a 48-megapixel photo. This holds one row
// at a time. Each pixel of the result is the average of the source pixels it
// covers, weighted by how much of each it covers.
func shrink(src image.Image, longSide int) *image.RGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := fit(w, h, longSide)
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	row := image.NewRGBA(image.Rect(0, 0, w, 1))
	rowSum := make([]uint64, 3*dw)
	sum := make([]uint64, 3*dw)
	area := uint64(w) * uint64(h)

	for y := range h {
		draw.Draw(row, row.Rect, image.White, image.Point{}, draw.Src)
		draw.Draw(row, row.Rect, src, src.Bounds().Min.Add(image.Pt(0, y)), draw.Over)

		clear(rowSum)
		for x := range w {
			dx := x * dw / w
			here, next := split(x, dw, w)
			for c := range 3 {
				v := uint64(row.Pix[4*x+c])
				rowSum[3*dx+c] += v * here
				if next > 0 {
					rowSum[3*dx+3+c] += v * next
				}
			}
		}

		dy := y * dh / h
		here, next := split(y, dh, h)
		for i, v := range rowSum {
			sum[i] += v * here
		}
		if (y+1)*dh < (dy+1)*h {
			continue
		}
		out := dst.Pix[dy*dst.Stride:]
		for x := range dw {
			for c := range 3 {
				out[4*x+c] = uint8((sum[3*x+c] + area/2) / area)
			}
			out[4*x+3] = 0xff
		}
		for i, v := range rowSum {
			sum[i] = v * next
		}
	}
	return dst
}

// Why: with n source pixels shrunk to dn, source pixel i covers i*dn to
// (i+1)*dn on a line where each target pixel is n long. Whole numbers, so the
// weights add up exactly. As dn <= n, it covers at most two target pixels.
func split(i, dn, n int) (here, next uint64) {
	end := (i*dn/n + 1) * n
	over := max(0, (i+1)*dn-end)
	return uint64(dn - over), uint64(over)
}

func fit(w, h, longSide int) (int, int) {
	long := max(w, h)
	if long <= longSide {
		return w, h
	}
	scale := func(n int) int { return max(1, (n*longSide+long/2)/long) }
	return scale(w), scale(h)
}
