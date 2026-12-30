//go:build !android

package services

import "errors"

// downloadAndInstallAndroid solo existe en builds de Android; en escritorio
// DownloadAndInstall sigue el flujo de descarga + instalador del sistema.
func (s *UpdateService) downloadAndInstallAndroid(*updateManifest) (string, error) {
	return "", errors.New("la actualización en segundo plano solo está disponible en Android")
}
