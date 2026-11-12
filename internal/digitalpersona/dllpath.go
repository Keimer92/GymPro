package digitalpersona

import (
	"os"
	"path/filepath"
)

// getDllPath replica la función Rust del mismo nombre: devuelve la primera
// ruta candidata que exista en disco, y si ninguna existe devuelve el
// fallback "libs/<dll>" para que la carga intente igualmente (LoadLibrary
// resuelve las rutas relativas contra el CWD y el directorio del exe).
//
// Orden original de Rust: src-tauri/libs, libs, <exe>/libs,
// <exe>/resources/libs, <exe>/<dll>. El candidato <exe>/../libs es añadido
// nuestro: en Wails el exe vive en bin/ y desde ahí el repo root queda un
// nivel arriba, caso que Tauri resolvía con target/debug.
func getDllPath(filename, exeDir string, exists func(string) bool) string {
	candidates := dllPathCandidates(filename, exeDir)
	for _, c := range candidates {
		if exists(c) {
			return c
		}
	}
	// Fallback: "libs/<dll>" (índice 1), igual que Rust.
	return candidates[1]
}

func dllPathCandidates(filename, exeDir string) []string {
	return []string{
		filepath.Join("src-tauri", "libs", filename),
		filepath.Join("libs", filename),
		filepath.Join(exeDir, "libs", filename),
		filepath.Join(exeDir, "resources", "libs", filename),
		filepath.Join(exeDir, filename),
		filepath.Join(exeDir, "..", "libs", filename),
	}
}

// loadOrder replica la lista con la que Rust intenta LoadLibrary tras
// resolver la ruta: la ruta resuelta, dos relativas fijas, el nombre pelado
// (búsqueda estándar de Windows) y las rutas del SDK instalado. includeBin
// solo aplica a dpfpdd.dll, que en Rust probaba también Program Files\Bin.
func loadOrder(filename, resolved string, includeBin bool) []string {
	paths := []string{
		resolved,
		filepath.Join("src-tauri", "libs", filename),
		filepath.Join("libs", filename),
		filename,
		filepath.Join(`C:\Program Files\DigitalPersona\U.are.U SDK\Windows\Lib\x64`, filename),
	}
	if includeBin {
		paths = append(paths, filepath.Join(`C:\Program Files\DigitalPersona\Bin`, filename))
	}
	paths = append(paths, filepath.Join(`C:\Windows\System32`, filename))
	return paths
}

// ResolveDllPath es el punto de entrada usado por las implementaciones
// por-platform: exeDir real + existencia real en disco.
func ResolveDllPath(filename string, includeBin bool) []string {
	exePath, err := os.Executable()
	exeDir := "."
	if err == nil {
		exeDir = filepath.Dir(exePath)
	}
	resolved := getDllPath(filename, exeDir, fileExists)
	return loadOrder(filename, resolved, includeBin)
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
