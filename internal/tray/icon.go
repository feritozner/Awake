//go:build windows

package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"unsafe"

	"awake/internal/winapi"
)

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func blendOver(bg, fg color.NRGBA, coverage float64) color.NRGBA {
	srcA := (float64(fg.A) / 255.0) * clamp01(coverage)
	if srcA <= 0 {
		return bg
	}
	dstA := float64(bg.A) / 255.0
	outA := srcA + dstA*(1.0-srcA)
	if outA <= 0 {
		return color.NRGBA{}
	}
	outR := (float64(fg.R)*srcA + float64(bg.R)*dstA*(1.0-srcA)) / outA
	outG := (float64(fg.G)*srcA + float64(bg.G)*dstA*(1.0-srcA)) / outA
	outB := (float64(fg.B)*srcA + float64(bg.B)*dstA*(1.0-srcA)) / outA
	return color.NRGBA{
		R: uint8(math.Round(outR)),
		G: uint8(math.Round(outG)),
		B: uint8(math.Round(outB)),
		A: uint8(math.Round(outA * 255.0)),
	}
}

func roundedRectSDF(px, py, cx, cy, halfW, halfH, radius float64) float64 {
	qx := math.Abs(px-cx) - (halfW - radius)
	qy := math.Abs(py-cy) - (halfH - radius)
	outX := math.Max(qx, 0)
	outY := math.Max(qy, 0)
	outside := math.Hypot(outX, outY)
	inside := math.Min(math.Max(qx, qy), 0)
	return outside + inside - radius
}

func renderIconImage(active bool) *image.NRGBA {
	const size = 64
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	cx, cy := 31.5, 31.5

	bgFill := color.NRGBA{R: 15, G: 23, B: 42, A: 248}
	bgBorder := color.NRGBA{R: 51, G: 65, B: 85, A: 255}
	trackCol := color.NRGBA{R: 51, G: 65, B: 85, A: 190}
	arcStart := color.NRGBA{R: 16, G: 185, B: 129, A: 255}
	arcEnd := color.NRGBA{R: 52, G: 211, B: 153, A: 255}
	tipDot := color.NRGBA{R: 236, G: 253, B: 245, A: 255}
	pauseRing := color.NRGBA{R: 100, G: 116, B: 139, A: 210}
	pauseBar := color.NRGBA{R: 245, G: 158, B: 11, A: 255}

	ringRadius := 18.5
	ringHalfThickness := 3.4

	tipAngle := 0.35 * math.Pi
	tipX := cx + ringRadius*math.Cos(tipAngle)
	tipY := cy + ringRadius*math.Sin(tipAngle)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			px, py := float64(x), float64(y)
			var col color.NRGBA

			dBadge := roundedRectSDF(px, py, cx, cy, 29.0, 29.0, 14.0)
			if dBadge < 1.0 {
				cov := clamp01(0.5 - dBadge)
				col = blendOver(col, bgFill, cov)

				borderDist := math.Abs(dBadge + 0.8)
				if borderDist < 1.3 {
					col = blendOver(col, bgBorder, clamp01(1.3-borderDist)*0.75)
				}
			}

			dx := px - cx
			dy := py - cy
			dist := math.Hypot(dx, dy)
			ringDist := math.Abs(dist - ringRadius)

			if active {
				if ringDist < ringHalfThickness+1.0 {
					cov := clamp01(ringHalfThickness + 0.5 - ringDist)
					col = blendOver(col, trackCol, cov)
				}

				if ringDist < ringHalfThickness+1.0 {
					ang := math.Atan2(dy, dx)
					rel := tipAngle - ang
					for rel < 0 {
						rel += 2 * math.Pi
					}
					for rel >= 2*math.Pi {
						rel -= 2 * math.Pi
					}
					arcLength := 1.45 * math.Pi
					if rel <= arcLength {
						t := 1.0 - (rel / arcLength)
						arcCol := color.NRGBA{
							R: uint8(float64(arcStart.R)*(1-t) + float64(arcEnd.R)*t),
							G: uint8(float64(arcStart.G)*(1-t) + float64(arcEnd.G)*t),
							B: uint8(float64(arcStart.B)*(1-t) + float64(arcEnd.B)*t),
							A: uint8(80 + 175*t),
						}
						cov := clamp01(ringHalfThickness + 0.5 - ringDist)
						col = blendOver(col, arcCol, cov)
					}
				}

				tipDist := math.Hypot(px-tipX, py-tipY)
				if tipDist < 5.2 {
					col = blendOver(col, tipDot, clamp01(4.7-tipDist))
				}
			} else {
				if ringDist < 2.8+1.0 {
					cov := clamp01(2.8 + 0.5 - ringDist)
					col = blendOver(col, pauseRing, cov)
				}

				dLeftBar := roundedRectSDF(px, py, cx-4.8, cy, 2.4, 8.5, 1.6)
				if dLeftBar < 1.0 {
					col = blendOver(col, pauseBar, clamp01(0.5-dLeftBar))
				}
				dRightBar := roundedRectSDF(px, py, cx+4.8, cy, 2.4, 8.5, 1.6)
				if dRightBar < 1.0 {
					col = blendOver(col, pauseBar, clamp01(0.5-dRightBar))
				}
			}

			img.SetNRGBA(x, y, col)
		}
	}

	return img
}

func CreateTrayIcon(active bool) uintptr {
	img := renderIconImage(active)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err == nil {
		pngBytes := buf.Bytes()
		hIcon, _, _ := winapi.ProcCreateIconFromResourceEx.Call(
			uintptr(unsafe.Pointer(&pngBytes[0])),
			uintptr(len(pngBytes)),
			1,
			0x00030000,
			0,
			0,
			0,
		)
		if hIcon != 0 {
			return hIcon
		}
	}

	const size = 64
	bmi := winapi.BitmapInfo{
		BmiHeader: winapi.BitmapInfoHeader{
			BiSize:     uint32(unsafe.Sizeof(winapi.BitmapInfoHeader{})),
			BiWidth:    size,
			BiHeight:   -size,
			BiPlanes:   1,
			BiBitCount: 32,
		},
	}
	var bits unsafe.Pointer
	hColor, _, _ := winapi.ProcCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hColor == 0 || bits == nil {
		return 0
	}
	defer winapi.ProcDeleteObject.Call(hColor)

	dst := unsafe.Slice((*byte)(bits), size*size*4)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			c := img.NRGBAAt(x, y)
			i := (y*size + x) * 4
			dst[i+0] = c.B
			dst[i+1] = c.G
			dst[i+2] = c.R
			dst[i+3] = c.A
		}
	}

	maskBytes := make([]byte, (size*size)/8)
	hMask, _, _ := winapi.ProcCreateBitmap.Call(size, size, 1, 1, uintptr(unsafe.Pointer(&maskBytes[0])))
	if hMask == 0 {
		return 0
	}
	defer winapi.ProcDeleteObject.Call(hMask)

	ii := winapi.IconInfo{
		FIcon:    1,
		HbmMask:  hMask,
		HbmColor: hColor,
	}
	hIcon, _, _ := winapi.ProcCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return hIcon
}
