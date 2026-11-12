package printer

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// receiptWidth es el ancho usado por Rust: 42 caracteres "para ir a lo seguro"
// en papel de 80mm.
const receiptWidth = 42

// BuildReceiptBytes porta el cuerpo de print_receipt_html: construye el recibo
// ESC/POS completo a partir del HTML generado por el frontend. Es una función
// pura (sin spooler) para poder compararla contra secuencias de bytes exactas.
func BuildReceiptBytes(htmlContent string) []byte {
	esc := NewBuilder(receiptWidth)

	receipt, settings := ParseReceiptFromHTML(htmlContent)

	// Logo: se imprime centrado si viene en el JSON.
	if receipt.LogoBase64 != "" {
		esc.Center()
		esc.PrintLogoFromBase64(receipt.LogoBase64)
		esc.Left()
	} else {
		esc.Feed(1)
	}

	// Nombre del gimnasio: extra grande, negrita y centrado.
	esc.Center()
	esc.ExtraLarge()
	esc.Bold(true)
	esc.Text(strings.ToUpper(settings.GymName))
	esc.Bold(false)
	esc.NormalFont()
	esc.Left()

	// Cabecera con el id del recibo entre dobles líneas.
	esc.Feed(1)
	esc.DoubleLine()
	esc.Bold(true)
	esc.TextCentered(fmt.Sprintf("%s #%s", settings.HeaderText, firstBytes(receipt.ID, 8)))
	esc.Bold(false)
	esc.DoubleLine()

	esc.TextCentered(receipt.DateFormatted)
	esc.Feed(1)

	if len(receipt.Items) > 0 {
		// Venta de productos.
		esc.Bold(true)
		esc.Text("CANT     DESC                    TOTAL")
		esc.Bold(false)
		esc.DashedLine()
		for _, item := range receipt.Items {
			desc := item.Description
			if len(desc) > 22 {
				desc = firstBytes(desc, 19)
			}
			line := fmt.Sprintf("%d %s C$ %7.2f", item.Quantity, padRightRunes(desc, 22), item.Total)
			esc.Text(line)
		}
		esc.DashedLine()
	} else {
		// Membresía.
		esc.TextBold(fmt.Sprintf("CODIGO CLIENTE:  %s", strings.ToUpper(firstBytes(receipt.MemberID, 8))))
		esc.TextBold(fmt.Sprintf("PLAN:            %s", receipt.PlanName))
		esc.TextBold(fmt.Sprintf("CLIENTE:         %s", receipt.MemberName))
		if receipt.Weight != "" {
			esc.TextBold(fmt.Sprintf("PESO:            %s lb", receipt.Weight))
		}
	}

	esc.Feed(1)
	esc.DottedLine()

	esc.Text(fmt.Sprintf("Subtotal:        C$ %.2f", receipt.Amount+receipt.Discount))
	if receipt.Discount > 0 {
		esc.Bold(true)
		esc.Text(fmt.Sprintf("Descuento:      -C$ %.2f", receipt.Discount))
		esc.Bold(false)
	}
	esc.DoubleLine()

	esc.DoubleWidth(true)
	esc.DoubleHeight(true)
	esc.Bold(true)
	esc.Text(fmt.Sprintf("TOTAL:   C$ %.2f", receipt.Amount))
	esc.Bold(false)
	esc.DoubleHeight(false)
	esc.DoubleWidth(false)
	esc.Feed(1)
	esc.DoubleLine()

	if receipt.ExpiryDate != "" {
		esc.Feed(1)
		esc.TextCentered("PROXIMO DIA DE PAGO:")
		esc.Feed(1)
		esc.ExtraLarge()
		esc.Bold(true)
		esc.TextCentered(receipt.NextDayName)
		esc.TextCentered(receipt.NextDayFull)
		esc.Bold(false)
		esc.NormalFont()
		esc.Feed(1)
		esc.DoubleLine()
		esc.Feed(1)
	}

	// Pie: dirección (separada por | o saltos de línea), teléfono y mensaje final.
	for _, line := range splitLines(settings.Address) {
		if strings.TrimSpace(line) != "" {
			esc.TextCentered(strings.TrimSpace(line))
		}
	}
	esc.TextBoldCentered(settings.Phone)
	esc.Feed(1)

	for _, line := range splitLines(settings.FooterText) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		esc.DoubleHeight(true)
		esc.Bold(true)
		esc.TextCentered(strings.ToUpper(strings.TrimSpace(line)))
		esc.Bold(false)
		esc.DoubleHeight(false)
	}

	esc.Feed(6)
	esc.Cut()

	return esc.Finish()
}

// splitLines porta el `if contains('|') { split('|') } else { split('\n') }`
// del original (los separadores alternativos del otro caso se conservan vacíos).
func splitLines(s string) []string {
	if strings.Contains(s, "|") {
		return strings.Split(s, "|")
	}
	return strings.Split(s, "\n")
}

// firstBytes equivale a &s[..n.min(len)]: corte por bytes sin partir rune,
// porque en Rust un corte en mitad de una secuencia UTF-8 provocaría un panic.
func firstBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// padRightRunes equivale a {:.22} de Rust, que alinea por caracteres (runas) y
// no por bytes como haría %-22s de Go.
func padRightRunes(s string, width int) string {
	pad := width - utf8.RuneCountInString(s)
	if pad <= 0 {
		return s
	}
	return s + strings.Repeat(" ", pad)
}
