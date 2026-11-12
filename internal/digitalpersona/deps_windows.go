//go:build windows

package digitalpersona

import (
	"path/filepath"
	"syscall"
)

// dpfpdd.dll importa DPFPApi.dll y dpfj.dll importa wsq1000.dll. Cuando el SDK
// está instalado esas dos viven en System32 y Windows las encuentra sola; con
// los DLLs copiados en libs/ (equipo sin instalar) el loader no las busca junto
// al módulo que se carga por ruta, así que se precargan desde esa carpeta.
// LoadLibrary sobre un módulo ya cargado devuelve el mismo handle sin coste.
var siblingDependencies = []string{"DPFPApi.dll", "wsq1000.dll"}

func preloadSiblingDeps(path string) {
	dir := filepath.Dir(path)
	for _, dep := range siblingDependencies {
		full := filepath.Join(dir, dep)
		if !fileExists(full) {
			continue
		}
		_ = syscall.NewLazyDLL(full).Load()
	}
}
