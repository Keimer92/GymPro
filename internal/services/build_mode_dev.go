//go:build !production

package services

// buildIsRelease distingue el binario instalado (build con -tags production)
// del que corre `wails3 dev`.
func buildIsRelease() bool { return false }
