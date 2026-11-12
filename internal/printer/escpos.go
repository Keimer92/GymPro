package printer

import (
	"bytes"
	"encoding/base64"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strings"
)

// Builder es el puerto de EscPosBuilder (commands/printer.rs): acumula los bytes
// ESC/POS del recibo. Es puro (no toca el spooler) para poder probarse.
type Builder struct {
	data  []byte
	width int // caracteres por línea (42 para 80mm, como en Rust)
}

// NewBuilder crea el builder y envía la inicialización, igual que Rust.
func NewBuilder(width int) *Builder {
	b := &Builder{width: width}
	b.Init()
	return b
}

// Init: ESC @ (reset) + ESC 2 (interlineado 1/6").
func (b *Builder) Init() {
	b.data = append(b.data, 0x1B, 0x40) // ESC @
	b.data = append(b.data, 0x1B, 0x32) // ESC 2
}

// Center: ESC a 1.
func (b *Builder) Center() { b.data = append(b.data, 0x1B, 'a', 1) }

// Left: ESC a 0.
func (b *Builder) Left() { b.data = append(b.data, 0x1B, 'a', 0) }

// Right: ESC a 2.
func (b *Builder) Right() { b.data = append(b.data, 0x1B, 'a', 2) }

// FontA: ESC M 0 (12x24).
func (b *Builder) FontA() { b.data = append(b.data, 0x1B, 'M', 0) }

// FontB: ESC M 1 (9x17).
func (b *Builder) FontB() { b.data = append(b.data, 0x1B, 'M', 1) }

// ExtraLarge: Font A + doble alto + doble ancho.
func (b *Builder) ExtraLarge() {
	b.FontA()
	b.DoubleHeight(true)
	b.DoubleWidth(true)
}

// ExtraTall: Font A + doble alto (solo más alto, no más ancho).
func (b *Builder) ExtraTall() {
	b.FontA()
	b.DoubleHeight(true)
}

// NormalFont: vuelve a Font B con tamaño normal.
func (b *Builder) NormalFont() {
	b.FontB()
	b.DoubleHeight(false)
	b.DoubleWidth(false)
}

// Bold: ESC E n.
func (b *Builder) Bold(on bool) {
	b.data = append(b.data, 0x1B, 'E', boolByte(on))
}

// DoubleHeight: ESC ! n (0x10 = doble alto).
func (b *Builder) DoubleHeight(on bool) {
	b.data = append(b.data, 0x1B, '!')
	if on {
		b.data = append(b.data, 0x10)
	} else {
		b.data = append(b.data, 0x00)
	}
}

// DoubleWidth: GS ! n (0x10 = doble ancho).
func (b *Builder) DoubleWidth(on bool) {
	b.data = append(b.data, 0x1D, '!')
	if on {
		b.data = append(b.data, 0x10)
	} else {
		b.data = append(b.data, 0x00)
	}
}

// Text escribe la línea con el mapeo Latin-1 → ASCII del original y un salto.
func (b *Builder) Text(text string) {
	for _, r := range text {
		b.data = append(b.data, mapLatin1(r))
	}
	b.data = append(b.data, '\n')
}

// TextCentered: centrado + texto + volver a la izquierda.
func (b *Builder) TextCentered(text string) {
	b.Center()
	b.Text(text)
	b.Left()
}

// TextBold: negrita + texto + quita negrita.
func (b *Builder) TextBold(text string) {
	b.Bold(true)
	b.Text(text)
	b.Bold(false)
}

// TextBoldCentered: centrado + negrita + texto.
func (b *Builder) TextBoldCentered(text string) {
	b.Center()
	b.Bold(true)
	b.Text(text)
	b.Bold(false)
	b.Left()
}

// Separator repite ch count veces y salta línea.
func (b *Builder) Separator(ch rune, count int) {
	b.Text(strings.Repeat(string(ch), count))
}

// DashedLine: guiones al ancho de la hoja.
func (b *Builder) DashedLine() { b.Separator('-', b.width) }

// DoubleLine: iguales al ancho de la hoja.
func (b *Builder) DoubleLine() { b.Separator('=', b.width) }

// DottedLine: puntos al ancho de la hoja.
func (b *Builder) DottedLine() { b.Separator('.', b.width) }

// Cut: GS V 0 (corte completo).
func (b *Builder) Cut() { b.data = append(b.data, 0x1D, 'V', 0x00) }

// Feed envía n saltos de línea.
func (b *Builder) Feed(n int) {
	for i := 0; i < n; i++ {
		b.data = append(b.data, '\n')
	}
}

// PrintLogoFromBase64 convierte la imagen (data URL o base64 puro) a mapa de
// bits monocromo y la envía como raster GS v 0, en bloques de hasta 255 filas.
// Si algo no decodifica, omite el logo sin error (igual que Rust).
func (b *Builder) PrintLogoFromBase64(base64Data string) {
	payload := base64Data
	if i := strings.IndexByte(base64Data, ','); i >= 0 {
		payload = base64Data[i+1:]
	}

	decoded, err := decodeBase64Lenient(payload)
	if err != nil {
		return
	}

	img, _, err := image.Decode(bytes.NewReader(decoded))
	if err != nil {
		return
	}

	// 384 px de ancho es el ancho seguro para impresoras de 80mm.
	resized := resizeToFit(img, rasterMaxWidth, rasterMaxHeight)
	w, h := resized.Bounds().Dx(), resized.Bounds().Dy()
	if w == 0 || h == 0 {
		return
	}

	byteWidth := (w + 7) / 8

	for row := 0; row < h; {
		rowsLeft := h - row
		if rowsLeft > rasterMaxRows {
			rowsLeft = rasterMaxRows
		}

		b.data = append(b.data,
			0x1D,                                // GS
			'v',                                 // v
			'0',                                 // 0
			0,                                   // m = 0 (normal)
			byte(byteWidth), byte(byteWidth>>8), // xL, xH
			byte(rowsLeft), byte(rowsLeft>>8), // yL, yH
		)

		for y := 0; y < rowsLeft; y++ {
			for bx := 0; bx < byteWidth; bx++ {
				var out byte
				for bit := 0; bit < 8; bit++ {
					px := bx*8 + bit
					py := row + y
					if px < w && py < h {
						// NRGBAAt da canales sin premultiplicar, como to_rgba8() de Rust.
						c := resized.NRGBAAt(px, py)
						lum := (uint16(c.R) + uint16(c.G) + uint16(c.B)) / 3
						if c.A > 128 && lum < 128 {
							out |= 1 << (7 - bit)
						}
					}
				}
				b.data = append(b.data, out)
			}
		}
		row += rowsLeft
	}

	b.data = append(b.data, '\n')
}

// Finish devuelve los bytes acumulados.
func (b *Builder) Finish() []byte { return b.data }

func boolByte(on bool) byte {
	if on {
		return 1
	}
	return 0
}

// mapLatin1 replica el mapeo de la versión Rust: vocales acentuadas y eñe sin
// acento, signos de apertura como espacio, resto no ASCII como '?'.
func mapLatin1(r rune) byte {
	switch r {
	case 'á', 'Á':
		return 'a'
	case 'é', 'É':
		return 'e'
	case 'í', 'Í':
		return 'i'
	case 'ó', 'Ó':
		return 'o'
	case 'ú', 'Ú':
		return 'u'
	case 'ñ', 'Ñ':
		return 'n'
	case '¡', '¿':
		return ' '
	}
	if r < 0x80 {
		return byte(r)
	}
	return '?'
}

func decodeBase64Lenient(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if data, err := base64.StdEncoding.DecodeString(s); err == nil {
		return data, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}
