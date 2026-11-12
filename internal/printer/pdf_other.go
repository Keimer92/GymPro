//go:build !windows

package printer

import "fmt"

// PrintPDF depende del shell de Windows (Start-Process -Verb Print) y de
// System.Drawing, así que fuera de Windows no hay equivalente.
func PrintPDF(path string, _ *string) error {
	return fmt.Errorf("imprimir PDFs/imagenes requiere Windows (archivo %q)", path)
}
