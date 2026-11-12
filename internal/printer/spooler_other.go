//go:build !windows

package printer

import "fmt"

// SendRaw no tiene ruta de impresión en POSIX: el binario de GymPro se
// distribuye solo para Windows, donde vive winspool.drv.
func SendRaw(printerName string, _ []byte) error {
	return fmt.Errorf("la impresión térmica requiere Windows (impresora %q)", printerName)
}
