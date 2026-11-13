package services

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gympro/internal/apperr"
)

// AutoStartService controla si GymPro arranca junto con Windows.
//
// Sólo está operativo en builds de release: en desarrollo el ejecutable vive
// en una carpeta temporal de compilación y registrar esa ruta dejaría una
// entrada rota en el sistema.
type AutoStartService struct {
	supported bool
}

// AutoStartStatus es lo que consume Configuración → Datos.
type AutoStartStatus struct {
	Supported bool   `json:"supported"`
	Enabled   bool   `json:"enabled"`
	Path      string `json:"path"`
}

func NewAutoStartService() *AutoStartService {
	return &AutoStartService{supported: buildIsRelease() && runtime.GOOS == "windows"}
}

func (s *AutoStartService) Status() (*AutoStartStatus, error) {
	status := &AutoStartStatus{Supported: s.supported}
	if !s.supported {
		return status, nil
	}
	path, err := executablePath()
	if err != nil {
		return nil, err
	}
	status.Path = path
	stored, err := autostartCommand()
	if err != nil {
		return nil, apperr.Internal("No se pudo leer el arranque automático: %v", err)
	}
	status.Enabled = sameCommand(stored, path)
	return status, nil
}

func (s *AutoStartService) SetEnabled(enabled bool) (*AutoStartStatus, error) {
	if !s.supported {
		return nil, apperr.Validation("El arranque automático sólo está disponible en la versión instalada")
	}
	path, err := executablePath()
	if err != nil {
		return nil, err
	}
	if err := setAutostart(enabled, path); err != nil {
		return nil, apperr.Internal("No se pudo actualizar el arranque automático: %v", err)
	}
	return s.Status()
}

func executablePath() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", apperr.Internal("No se pudo resolver la ruta del ejecutable: %v", err)
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	return path, nil
}

// sameCommand compara la entrada del registro con la ruta actual del binario:
// si el usuario movió la carpeta, la entrada vieja queda obsoleta y se reporta
// como desactivada.
func sameCommand(stored, exePath string) bool {
	stored = strings.Trim(strings.TrimSpace(stored), `"`)
	if stored == "" {
		return false
	}
	return strings.EqualFold(filepath.Clean(stored), filepath.Clean(exePath))
}
