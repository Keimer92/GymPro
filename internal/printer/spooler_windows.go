//go:build windows

package printer

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	modWinspool          = syscall.NewLazyDLL("winspool.drv")
	procOpenPrinterW     = modWinspool.NewProc("OpenPrinterW")
	procStartDocPrinterW = modWinspool.NewProc("StartDocPrinterW")
	procStartPagePrinter = modWinspool.NewProc("StartPagePrinter")
	procWritePrinter     = modWinspool.NewProc("WritePrinter")
	procEndPagePrinter   = modWinspool.NewProc("EndPagePrinter")
	procEndDocPrinter    = modWinspool.NewProc("EndDocPrinter")
	procClosePrinter     = modWinspool.NewProc("ClosePrinter")
)

// docInfo1W replica DOC_INFO_1W: tres punteros a cadenas UTF-16. El datatipo
// "RAW" le dice al spooler que no pase nada por el controlador.
type docInfo1W struct {
	docName    *uint16
	outputFile *uint16
	dataType   *uint16
}

// SendRaw envía los bytes ESC/POS directamente al spooler de Windows, sin
// diálogos ni renderizado: la ruta rápida que usaba el comando Rust.
func SendRaw(printerName string, data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("no hay datos que imprimir")
	}

	namePtr, err := syscall.UTF16PtrFromString(printerName)
	if err != nil {
		return fmt.Errorf("nombre de impresora inválido: %w", err)
	}
	docName, err := syscall.UTF16PtrFromString("GymPro Receipt")
	if err != nil {
		return err
	}
	dataType, err := syscall.UTF16PtrFromString("RAW")
	if err != nil {
		return err
	}

	var handle uintptr
	if ret, _, e := procOpenPrinterW.Call(
		uintptr(unsafe.Pointer(namePtr)),
		uintptr(unsafe.Pointer(&handle)),
		0,
	); ret == 0 || handle == 0 {
		return fmt.Errorf("no se pudo abrir la impresora %q (%s)", printerName, winErrText(e))
	}
	defer procClosePrinter.Call(handle)

	info := docInfo1W{docName: docName, outputFile: nil, dataType: dataType}
	docID, _, e := procStartDocPrinterW.Call(
		handle,
		1,
		uintptr(unsafe.Pointer(&info)),
	)
	if docID == 0 {
		return fmt.Errorf("no se pudo iniciar el documento (%s)", winErrText(e))
	}

	if ret, _, e := procStartPagePrinter.Call(handle); ret == 0 {
		procEndDocPrinter.Call(handle)
		return fmt.Errorf("no se pudo iniciar la página (%s)", winErrText(e))
	}

	var written uint32
	ret, _, e := procWritePrinter.Call(
		handle,
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
		uintptr(unsafe.Pointer(&written)),
	)
	runtime.KeepAlive(data)
	if ret == 0 || written == 0 {
		procEndPagePrinter.Call(handle)
		procEndDocPrinter.Call(handle)
		return fmt.Errorf("la impresora no aceptó los datos (%s, escritos: %d)", winErrText(e), written)
	}

	procEndPagePrinter.Call(handle)
	procEndDocPrinter.Call(handle)
	return nil
}

// winErrText convierte el GetLastError que devuelven las LazyProc en un texto
// útil; un Errno 0 significa que no hubo error real.
func winErrText(e error) string {
	errno, ok := e.(syscall.Errno)
	if !ok || errno == 0 {
		return "código de error desconocido"
	}
	return errno.Error()
}
