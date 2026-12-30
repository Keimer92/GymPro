//go:build android

package services

import (
	"encoding/json"
	"errors"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// downloadAndInstallAndroid delega la descarga en el servicio nativo en primer
// plano (notificación de progreso, botón Cancelar e instalación automática al
// terminar), el mismo flujo que usa ELA Academy. Devuelve "background" para
// que la UI muestre que la descarga sigue en segundo plano.
func (s *UpdateService) downloadAndInstallAndroid(manifest *updateManifest) (string, error) {
	if manifest == nil {
		return "", errors.New("no hay una actualización pendiente")
	}
	if strings.TrimSpace(manifest.URL) == "" {
		return "", errors.New("el manifiesto no incluye una URL de descarga")
	}
	payload, err := json.Marshal(map[string]any{
		"updateUrl":    manifest.URL,
		"fileName":     androidUpdateFileName(manifest.URL, manifest.Version),
		"sha256":       manifest.SHA256,
		"versionLabel": manifest.Version,
		"title":        "Actualizando GymPro",
		"text":         "Preparando descarga...",
	})
	if err != nil {
		return "", err
	}
	application.Android.StartForegroundService(string(payload))
	return "background", nil
}

func androidUpdateFileName(rawURL, version string) string {
	name := filepath.Base(rawURL)
	if decoded, err := url.PathUnescape(name); err == nil {
		name = decoded
	}
	if name == "" || name == "." || name == "/" || name == ".." ||
		!strings.HasSuffix(strings.ToLower(name), ".apk") {
		name = "GymPro-v" + version + ".apk"
	}
	return name
}
