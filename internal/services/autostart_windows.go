//go:build windows

package services

import (
	"errors"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	autoStartRegistryKey   = `Software\Microsoft\Windows\CurrentVersion\Run`
	autoStartRegistryValue = "GymPro"
)

// autostartCommand devuelve el comando registrado para este usuario, o "" si
// no hay entrada. Vive en HKCU\...\Run, así que no requiere permisos de admin
// ni toca el arranque de otros usuarios de la máquina.
func autostartCommand() (string, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, autoStartRegistryKey, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	defer key.Close()

	value, _, err := key.GetStringValue(autoStartRegistryValue)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(value), nil
}

func setAutostart(enabled bool, exePath string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, autoStartRegistryKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	if !enabled {
		if err := key.DeleteValue(autoStartRegistryValue); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	// Entre comillas: la ruta instalada puede contener espacios
	// (p. ej. C:\Program Files\GymPro\GymPro.exe).
	return key.SetStringValue(autoStartRegistryValue, `"`+exePath+`"`)
}
