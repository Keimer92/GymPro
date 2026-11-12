package printer

import (
	"image"
	"image/color"
	"math"
)

const (
	rasterMaxWidth  = 384 // puntos de línea segura en impresoras de 80mm
	rasterMaxHeight = 200 // alto máximo del logo, como img.resize(384, 200, ...)
	rasterMaxRows   = 255 // filas máximas por bloque GS v 0 (yL/yH de 8 bits)
)

// resizeToFit equivale a DynamicImage::resize(384, 200, Lanczos3) de la crate
// image 0.24: escala conservando la proporción ajustando a min(wRatio, hRatio)
// con redondeo "round half away from zero" y sin producir nunca 0 px.
//
// DESVIACIÓN: la biblioteca estándar de Go no incluye Lanczos3, así que el
// remuestreo se hace con un filtro de área (box) que soporta tanto reducir como
// ampliar. Las dimensiones de salida y el muestreo alfanumérico son idénticos.
func resizeToFit(src image.Image, maxWidth, maxHeight int) *image.NRGBA {
	base := toNRGBA(src)
	w, h := base.Bounds().Dx(), base.Bounds().Dy()
	if w == 0 || h == 0 {
		return base
	}

	wRatio := float64(maxWidth) / float64(w)
	hRatio := float64(maxHeight) / float64(h)
	ratio := math.Min(wRatio, hRatio)

	nw := int(math.Round(float64(w) * ratio))
	nh := int(math.Round(float64(h) * ratio))
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	if nw == w && nh == h {
		return base
	}

	return boxResample(base, nw, nh)
}

// toNRGBA normaliza cualquier image.Image a NRGBA (alpha sin premultiplicar,
// como to_rgba8() de Rust) con el origen en (0, 0).
func toNRGBA(src image.Image) *image.NRGBA {
	b := src.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.SetNRGBA(x, y, color.NRGBAModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA))
		}
	}
	return out
}

// boxResample promedia ponderadamente el área de cada píxel destino sobre la
// imagen fuente.
func boxResample(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	srcW, srcH := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))

	scaleX := float64(srcW) / float64(dstW)
	scaleY := float64(srcH) / float64(dstH)

	for dy := 0; dy < dstH; dy++ {
		fy0 := float64(dy) * scaleY
		fy1 := float64(dy+1)*scaleY - 1e-9
		y0 := int(math.Floor(fy0))
		y1 := int(math.Ceil(fy1))
		if y0 < 0 {
			y0 = 0
		}
		if y1 > srcH {
			y1 = srcH
		}
		if y1 <= y0 {
			y1 = min(y0+1, srcH)
		}

		for dx := 0; dx < dstW; dx++ {
			fx0 := float64(dx) * scaleX
			fx1 := float64(dx+1)*scaleX - 1e-9
			x0 := int(math.Floor(fx0))
			x1 := int(math.Ceil(fx1))
			if x0 < 0 {
				x0 = 0
			}
			if x1 > srcW {
				x1 = srcW
			}
			if x1 <= x0 {
				x1 = min(x0+1, srcW)
			}

			var r, g, b, a, weight float64
			for y := y0; y < y1; y++ {
				oy := math.Min(fy1, float64(y+1)) - math.Max(fy0, float64(y))
				if oy <= 0 {
					oy = 1
				}
				for x := x0; x < x1; x++ {
					ox := math.Min(fx1, float64(x+1)) - math.Max(fx0, float64(x))
					if ox <= 0 {
						ox = 1
					}
					wt := ox * oy
					c := src.NRGBAAt(x, y)
					r += float64(c.R) * wt
					g += float64(c.G) * wt
					b += float64(c.B) * wt
					a += float64(c.A) * wt
					weight += wt
				}
			}
			if weight == 0 {
				continue
			}
			out.SetNRGBA(dx, dy, color.NRGBA{
				R: uint8(clamp255(r / weight)),
				G: uint8(clamp255(g / weight)),
				B: uint8(clamp255(b / weight)),
				A: uint8(clamp255(a / weight)),
			})
		}
	}
	return out
}

func clamp255(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return math.Round(v)
}
