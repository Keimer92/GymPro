//go:build !windows

package services

// GymPro es una app de Windows; en otras plataformas el arranque automático no
// se ofrece (AutoStartService.supported queda en false).
func autostartCommand() (string, error) { return "", nil }

func setAutostart(bool, string) error { return nil }
