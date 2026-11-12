package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestSafeFileName(t *testing.T) {
	cases := []struct {
		in, ext, want string
	}{
		{"Reporte_Ingresos.pdf", "pdf", "Reporte_Ingresos.pdf"},
		{`..\..\Windows\system32\x.pdf`, "pdf", "x.pdf"},
		{"../../etc/passwd", "pdf", "passwd.pdf"},
		{"..", "pdf", "archivo.pdf"},
		{`a<b>c:d"e|f?g*h.pdf`, "pdf", "a-b-c-d-e-f-g-h.pdf"},
		{"sin extension", "pdf", "sin extension.pdf"},
		{"recibo.exe", "png", "recibo.png"},
		{"whatsapp_receipt_abcd1234", "png", "whatsapp_receipt_abcd1234.png"},
	}
	for _, c := range cases {
		if got := safeFileName(c.in, c.ext); got != c.want {
			t.Errorf("safeFileName(%q, %q) = %q, se esperaba %q", c.in, c.ext, got, c.want)
		}
	}
}

func TestSaveReportPDFWritesInsideReportsDir(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	// Un archivo de prueba con nombre único: se borra al terminar.
	name := "GymProTest_Report.pdf"
	pdf := "%PDF-1.4\n%%EOF\n"

	file, err := (&CoreService{}).SaveReportPDF(name, base64.StdEncoding.EncodeToString([]byte(pdf)))
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(file)

	if got := filepath.Dir(file); got != filepath.Join(home, "Documents", reportsFolderName) {
		t.Errorf("ruta fuera de la carpeta de reportes: %s", got)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != pdf {
		t.Errorf("contenido escrito no coincide: %q", string(data))
	}
}

func TestSaveReportPDFDataURLPrefix(t *testing.T) {
	name := "GymProTest_DataURL.pdf"
	b64 := base64.StdEncoding.EncodeToString([]byte("%PDF-1.4"))
	file, err := (&CoreService{}).SaveReportPDF(name, "data:application/pdf;base64,"+b64)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(file)
	if filepath.Base(file) != name {
		t.Errorf("nombre final inesperado: %s", file)
	}
}

func TestTempFileRoundTrip(t *testing.T) {
	name := "whatsapp_receipt_deadbeef.png"
	b64 := base64.StdEncoding.EncodeToString([]byte("PNG-fake"))

	file, err := (&CoreService{}).SaveTempFileBase64(name, "data:image/png;base64,"+b64)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(file) != name {
		t.Errorf("nombre final inesperado: %s", file)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal(err)
	}

	// DeleteTempFile solo acepta rutas dentro del directorio temporal de GymPro.
	escaped := filepath.Join(filepath.Dir(file), "..", "..", "sain.txt")
	if err := (&CoreService{}).DeleteTempFile(escaped); err == nil {
		t.Error("DeleteTempFile permitió borrar fuera de la carpeta temporal")
	}
	if err := (&CoreService{}).DeleteTempFile(file); err != nil {
		t.Errorf("no se pudo borrar el archivo temporal: %v", err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Error("el archivo sigue existiendo tras el borrado")
	}
}
