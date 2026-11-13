//go:build !windows

package services

import (
	"os/exec"
)

// runInstaller abre el paquete descargado en plataformas no Windows. GymPro es
// una aplicación de escritorio para Windows; esto sólo mantiene el paquete
// compilable en los demás targets.
func runInstaller(path string) error {
	cmd := exec.Command(path)
	return cmd.Start()
}
