package printer_test

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gympro/internal/printer"
)

// receiptHTML arma el mismo comentario <!--receipt_data:{...}--> que emiten
// PaymentsPage/SalesPage.
func receiptHTML(payload string) string {
	return "<!DOCTYPE html><html><head><!--receipt_data:" + payload + "--></head><body></body></html>"
}

const membershipPayload = `{
	"logo": "",
	"settings": {
		"gymName": "Malpaisillo Gym",
		"headerText": "RECIBO",
		"address": "Ferreteria Narvaez 2C. al Oeste.|Barrio Malpaisillo",
		"phone": "Tel.: 8624 - 2306",
		"footerText": "¡Gracias por tu preferencia!"
	},
	"data": {
		"id": "0f9e8d7c-6b5a-4321-8765-43210fedcba",
		"memberId": "1234567890abcdef",
		"memberName": "José Peña",
		"planName": "Mensualidad",
		"amount": 150,
		"discount": 25.5,
		"date": "2026-03-19T18:08:15",
		"expiryDate": "2026-04-18",
		"weight": 70.5
	}
}`

func TestParseReceiptFromHTMLDefaults(t *testing.T) {
	receipt, settings := printer.ParseReceiptFromHTML("<html><body>sin datos</body></html>")

	if receipt.ID != "UNKNOWN" || receipt.MemberID != "---" || receipt.PlanName != "Personalizado" {
		t.Errorf("respaldo de recibo: %+v", receipt)
	}
	if settings.GymName != "MALPAISILLO GYM" || settings.Phone != "Tel.: 8624 - 2306" {
		t.Errorf("respaldo de ajustes: %+v", settings)
	}
	// La fecha de respaldo es "ahora", pero el formato es el de Rust.
	if !strings.Contains(receipt.DateFormatted, "/") || !strings.Contains(receipt.DateFormatted, "M") {
		t.Errorf("fecha con formato inesperado: %q", receipt.DateFormatted)
	}
}

func TestParseReceiptFromHTMLMembership(t *testing.T) {
	receipt, settings := printer.ParseReceiptFromHTML(receiptHTML(membershipPayload))

	checks := []struct {
		field string
		got   string
		want  string
	}{
		{"ID", receipt.ID, "0f9e8d7c-6b5a-4321-8765-43210fedcba"},
		{"MemberID", receipt.MemberID, "1234567890abcdef"},
		{"MemberName", receipt.MemberName, "José Peña"},
		{"DateFormatted", receipt.DateFormatted, "19/MAR/2026 06:08 PM"},
		{"NextDayName", receipt.NextDayName, "DOMINGO"},
		{"NextDayFull", receipt.NextDayFull, "19/ABRIL/2026"},
		{"Weight", receipt.Weight, "70.5"},
		{"Address", settings.Address, "Ferreteria Narvaez 2C. al Oeste.|Barrio Malpaisillo"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %q, queremos %q", c.field, c.got, c.want)
		}
	}

	if receipt.Amount != 150 || receipt.Discount != 25.5 {
		t.Errorf("montos: amount=%v discount=%v", receipt.Amount, receipt.Discount)
	}
	if len(receipt.Items) != 0 {
		t.Errorf("una membresía no trae artículos: %+v", receipt.Items)
	}
}

func TestParseReceiptFromHTMLSaleItems(t *testing.T) {
	payload := `{"data": {"id": "abc", "items": [
		{"quantity": 2, "description": "Agua", "total": 30},
		{"description": "Proteína", "total": 400}
	]}}`
	receipt, _ := printer.ParseReceiptFromHTML(receiptHTML(payload))

	if len(receipt.Items) != 2 {
		t.Fatalf("artículos = %d, queremos 2", len(receipt.Items))
	}
	// quantity ausente cae al respaldo de Rust: 1.
	if receipt.Items[1].Quantity != 1 || receipt.Items[1].Description != "Proteína" {
		t.Errorf("segundo artículo: %+v", receipt.Items[1])
	}
}

func TestBuildReceiptBytesMembershipLayout(t *testing.T) {
	data := printer.BuildReceiptBytes(receiptHTML(membershipPayload))

	if !bytes.HasPrefix(data, []byte{0x1B, 0x40, 0x1B, 0x32}) {
		t.Error("falta la inicialización ESC @ + ESC 2")
	}
	if !bytes.HasSuffix(data, append([]byte("\n\n\n\n\n\n"), 0x1D, 'V', 0x00)) {
		t.Error("el recibo no termina en feed(6) + corte GS V 0")
	}

	text := string(data)
	for _, want := range []string{
		"MALPAISILLO GYM",
		"RECIBO #0f9e8d7c",
		"19/MAR/2026 06:08 PM",
		"CODIGO CLIENTE:  12345678",
		"PLAN:            Mensualidad",
		"CLIENTE:         Jose Pena", // plegado Latin-1 de "José Peña"
		"PESO:            70.5 lb",
		"Subtotal:        C$ 175.50",
		"Descuento:      -C$ 25.50",
		"TOTAL:   C$ 150.00",
		"PROXIMO DIA DE PAGO:",
		"DOMINGO",
		"19/ABRIL/2026",
		"Barrio Malpaisillo",
		"GRACIAS POR TU PREFERENCIA!",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("el recibo no contiene %q", want)
		}
	}

	// Los separadores usan el ancho de 42 columnas de Rust.
	if !strings.Contains(text, strings.Repeat("=", 42)+"\n") {
		t.Error("falta la doble línea de 42 columnas")
	}
	if !strings.Contains(text, strings.Repeat(".", 42)+"\n") {
		t.Error("falta la línea punteada de 42 columnas")
	}

	// Vencimiento 2026-04-18 → el pago es el 19, que es domingo. Si saliera
	// sábado se estaría usando la fecha de vencimiento en lugar de la siguiente.
	if strings.Contains(text, "SABADO") {
		t.Error("el próximo día de pago se calculó con la fecha de vencimiento, no con la siguiente")
	}
}

func TestBuildReceiptBytesSaleItems(t *testing.T) {
	payload := `{"settings": {"gymName": "Gym"}, "data": {"id": "zz", "amount": 430, "items": [
		{"quantity": 2, "description": "Agua mineral con gas grande", "total": 30},
		{"quantity": 1, "description": "Proteina", "total": 400}
	]}}`
	text := string(printer.BuildReceiptBytes(receiptHTML(payload)))

	if !strings.Contains(text, "CANT     DESC                    TOTAL") {
		t.Error("falta el encabezado de la tabla de venta")
	}
	if strings.Contains(text, "CODIGO CLIENTE") {
		t.Error("una venta no debe imprimir el bloque de membresía")
	}

	// La descripción de 27 caracteres se recorta a 19 y la columna se rellena a
	// 22: "2 " + 22 + " C$ " + 7 = 35 por línea.
	line := findLine(t, text, "Agua mineral")
	if len(line) != 35 {
		t.Errorf("ancho de fila = %d, queremos 35 (%q)", len(line), line)
	}
	if !strings.HasPrefix(line, "2 Agua mineral con ga") {
		t.Errorf("recorte de descripción: %q", line)
	}
	if !strings.HasSuffix(line, "C$   30.00") {
		t.Errorf("columna de total: %q", line)
	}

	short := findLine(t, text, "Proteina")
	if len(short) != 35 || !strings.HasPrefix(short, "1 Proteina") || !strings.HasSuffix(short, "C$  400.00") {
		t.Errorf("fila corta: %q", short)
	}
}

// findLine devuelve la única línea de la impresión que contiene needle.
func findLine(t *testing.T, text, needle string) string {
	t.Helper()
	var found []string
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, needle) {
			found = append(found, line)
		}
	}
	if len(found) != 1 {
		t.Fatalf("líneas con %q: %#v", needle, found)
	}
	return found[0]
}

func TestBuildReceiptBytesLogoRaster(t *testing.T) {
	// 40x10 con ratio min(384/40, 200/10) = 9.6 → 384x96, es decir 48 bytes de
	// ancho por 96 filas.
	img := image.NewNRGBA(image.Rect(0, 0, 40, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 40; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())

	payload := `{"logo": "` + dataURL + `", "data": {"id": "x"}}`
	out := printer.BuildReceiptBytes(receiptHTML(payload))

	i := bytes.Index(out, []byte{0x1D, 'v', '0', 0})
	if i < 0 {
		t.Fatal("no se encontró la cabecera GS v 0 del raster")
	}
	if !bytes.Contains(out[:i], []byte{0x1B, 'a', 1}) {
		t.Error("el logo debe imprimirse centrado (ESC a 1)")
	}
	widthBytes := int(out[i+4]) | int(out[i+5])<<8
	rows := int(out[i+6]) | int(out[i+7])<<8
	if widthBytes != 48 || rows != 96 {
		t.Errorf("raster = %d bytes de ancho x %d filas, queremos 48 x 96", widthBytes, rows)
	}
	// Todos los píxeles son oscuros y opacos: cada byte del bloque debe ser 0xFF.
	block := out[i+8 : i+8+widthBytes*rows]
	for _, b := range block {
		if b != 0xFF {
			t.Fatalf("el raster salió con huecos (byte %#x)", b)
		}
	}
}

func TestReadFileAsBase64DataURL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logo.PNG")
	if err := os.WriteFile(path, []byte{1, 2, 3}, 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := printer.ReadFileAsBase64("file:///" + filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "data:image/png;base64,") {
		t.Errorf("data URL inesperada: %q", got)
	}

	if _, err := printer.ReadFileAsBase64(filepath.Join(dir, "no-existe.png")); err == nil {
		t.Error("un archivo inexistente debe devolver error")
	}
}
