//go:build windows

package services

import (
	"fmt"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// runInstaller lanza el instalador NSIS en modo silencioso. "runas" pide
// elevación cuando la app está instalada en Program Files; si el usuario
// cancela el UAC, ShellExecute devuelve error y no se cierra la aplicación.
//
// El instalador corre dentro de un PowerShell elevado que espera a que este
// proceso termine antes de ejecutar NSIS: NSIS no puede sobrescribir un .exe
// en uso y la app tarda ~1 s en salir después de lanzarlo.
func runInstaller(path string) error {
	escaped := strings.ReplaceAll(path, "'", "''")
	script := fmt.Sprintf(
		"Wait-Process -Id %d -ErrorAction SilentlyContinue; "+
			"Start-Process -FilePath '%s' -ArgumentList '/S'",
		os.Getpid(), escaped,
	)
	args := `-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -Command "` + script + `"`
	if err := w32.ShellExecute(0, "runas", "powershell.exe", args, "", w32.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("no se pudo iniciar el instalador: %w", err)
	}
	return nil
}
