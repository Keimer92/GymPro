//go:build windows

package services

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// runInstaller lanza el instalador NSIS en modo silencioso. "runas" pide
// elevación cuando la app está instalada en Program Files; si el usuario
// cancela el UAC, ShellExecute devuelve error y no se cierra la aplicación.
func runInstaller(path string) error {
	if err := w32.ShellExecute(0, "runas", path, "/S", "", w32.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("no se pudo iniciar el instalador: %w", err)
	}
	return nil
}
