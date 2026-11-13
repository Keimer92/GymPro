package services

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gympro/internal/appcfg"
	"gympro/internal/apperr"
)

const (
	autoStartPreferenceEnabled  = "enabled"
	autoStartPreferenceDisabled = "disabled"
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
	// El toggle también marca la preferencia: si el usuario lo apaga, no debe
	// volver a encenderse en el siguiente arranque.
	preference := autoStartPreferenceDisabled
	if enabled {
		preference = autoStartPreferenceEnabled
	}
	if err := writeAutoStartMarker(preference); err != nil {
		return nil, apperr.Internal("No se pudo guardar la preferencia de arranque: %v", err)
	}
	return s.Status()
}

// EnsureDefault deja el arranque automático activado por defecto en la versión
// instalada. Un apagado explícito del usuario se respeta para siempre; si nunca
// lo tocó (o si el registro perdió la entrada, o el .exe cambió de ruta), se
// vuelve a registrar.
func (s *AutoStartService) EnsureDefault() error {
	if !s.supported || autoStartPreference() == autoStartPreferenceDisabled {
		return nil
	}
	path, err := executablePath()
	if err != nil {
		return err
	}
	stored, err := autostartCommand()
	if err != nil {
		return err
	}
	if !sameCommand(stored, path) {
		if err := setAutostart(true, path); err != nil {
			return err
		}
	}
	return writeAutoStartMarker(autoStartPreferenceEnabled)
}

func autoStartMarkerPath() string {
	return filepath.Join(appcfg.AppDataDir(), "autostart.initialized")
}

// autoStartPreference devuelve "enabled", "disabled" o "" si el usuario nunca
// tocó el toggle. El archivo es la única forma de distinguir "nunca
// configurado" de "lo apagó", porque en ambos casos no hay entrada en el
// registro.
func autoStartPreference() string {
	data, err := os.ReadFile(autoStartMarkerPath())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func writeAutoStartMarker(preference string) error {
	marker := autoStartMarkerPath()
	if err := os.MkdirAll(filepath.Dir(marker), 0o755); err != nil {
		return err
	}
	return os.WriteFile(marker, []byte(preference), 0o644)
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
