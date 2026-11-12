//go:build windows

package printer

import (
	"fmt"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	"gympro/internal/models"
)

var (
	modWinspoolEnum        = syscall.NewLazyDLL("winspool.drv")
	procEnumPrintersW      = modWinspoolEnum.NewProc("EnumPrintersW")
	procGetDefaultPrinterW = modWinspoolEnum.NewProc("GetDefaultPrinterW")
)

const (
	printerEnumLocal       = 0x00000002
	printerEnumConnections = 0x00000004
)

// printerInfo4W es PRINTER_INFO_4: el nivel más barato, solo el nombre (y el
// servidor, que no nos interesa). El padding cierra el struct a 24 bytes en 64.
type printerInfo4W struct {
	printerName *uint16
	serverName  *uint16
	attributes  uint32
	_           uint32
}

// ListPrinters porta get_printers.
//
// DESVIACIÓN: Rust recorría el registro (las subclaves de
// HKLM\...\Print\Printers, más dos rutas HKCU que no tienen subclaves y por
// tanto nunca aportaban nada) y leía el valor "Device" de
// HKCU\...\CurrentVersion\Windows para la predeterminada. EnumPrintersW y
// GetDefaultPrinterW son la API oficial que devuelve exactamente el mismo
// conjunto: impresoras instaladas del equipo y conexiones de red.
func ListPrinters() ([]models.PrinterInfo, error) {
	var needed, returned uint32
	if ret, _, _ := procEnumPrintersW.Call(
		uintptr(printerEnumLocal|printerEnumConnections),
		0,
		4,
		0,
		0,
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	); ret == 0 && needed == 0 {
		return []models.PrinterInfo{}, nil
	}

	buf := make([]byte, needed)
	ret, _, e := procEnumPrintersW.Call(
		uintptr(printerEnumLocal|printerEnumConnections),
		0,
		4,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(needed),
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	)
	if ret == 0 {
		return nil, fmt.Errorf("no se pudo enumerar las impresoras (%s)", winErrText(e))
	}

	defaultName := defaultPrinter()
	entrySize := unsafe.Sizeof(printerInfo4W{})
	printers := make([]models.PrinterInfo, 0, returned)
	for i := 0; i < int(returned); i++ {
		info := *(*printerInfo4W)(unsafe.Pointer(&buf[uintptr(i)*entrySize]))
		name := utf16PtrToString(info.printerName)
		if name == "" {
			continue
		}
		printers = append(printers, models.PrinterInfo{
			Name:      name,
			IsDefault: name == defaultName,
			// Rust nunca llenó este campo; el frontend no lo usa.
			PaperWidthMM: nil,
		})
	}

	// Orden alfabético sin distinguir mayúsculas, como el original.
	sort.SliceStable(printers, func(i, j int) bool {
		return strings.ToLower(printers[i].Name) < strings.ToLower(printers[j].Name)
	})
	return printers, nil
}

// defaultPrinter equivale al valor "Device" ("Nombre,Driver,Puerto") que leía
// Rust del registro, pero vía la API que usa el propio shell.
func defaultPrinter() string {
	size := uint32(256)
	for attempt := 0; attempt < 3; attempt++ {
		buf := make([]uint16, size)
		ret, _, _ := procGetDefaultPrinterW.Call(
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(unsafe.Pointer(&size)),
		)
		if ret != 0 {
			return strings.TrimSpace(syscall.UTF16ToString(buf))
		}
		// Al fallar, size trae los caracteres necesarios (incluido el nulo).
		if size <= uint32(len(buf)) {
			return ""
		}
	}
	return ""
}

// utf16PtrToString lee una cadena UTF-16 terminada en nulo devuelta por el
// spooler (los buffers compartidos del API no tienen longitud explícita).
func utf16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	var length int
	for length = 0; ; length++ {
		if *(*uint16)(unsafe.Add(unsafe.Pointer(p), uintptr(length)*2)) == 0 {
			break
		}
	}
	return syscall.UTF16ToString(unsafe.Slice(p, length))
}
