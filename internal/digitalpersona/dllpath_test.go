package digitalpersona

import (
	"path/filepath"
	"testing"
)

// newExists construye un predicado de "existe en disco" sobre un conjunto de
// rutas ya limpias, para que las comparaciones no dependan del separador.
func newExists(present ...string) func(string) bool {
	set := make(map[string]bool, len(present))
	for _, p := range present {
		set[filepath.Clean(p)] = true
	}
	return func(p string) bool { return set[filepath.Clean(p)] }
}

func TestGetDllPathPrefersSrcTauriLikeRust(t *testing.T) {
	// Rust probaba src-tauri/libs ANTES que libs/ relativo; se conserva.
	exists := newExists(
		filepath.Join("src-tauri", "libs", "dpfpdd.dll"),
		filepath.Join("libs", "dpfpdd.dll"),
	)
	got := getDllPath("dpfpdd.dll", "bin", exists)
	want := filepath.Join("src-tauri", "libs", "dpfpdd.dll")
	if got != want {
		t.Fatalf("orden de resolución: got %q want %q", got, want)
	}
}

func TestGetDllPathFromRepoRoot(t *testing.T) {
	// Lanzado desde el repo root: libs/<dll> es el candidato 2 y debe ganar
	// frente a las rutas relativas al exe.
	exists := newExists(filepath.Join("libs", "dpfj.dll"))
	got := getDllPath("dpfj.dll", filepath.Join("build", "bin"), exists)
	if want := filepath.Join("libs", "dpfj.dll"); got != want {
		t.Fatalf("repo root: got %q want %q", got, want)
	}
}

func TestGetDllPathFromBin(t *testing.T) {
	// Con CWD = bin/ (doble clic en bin/gympro.exe) ninguna ruta relativa a
	// CWD existe; el añadido exeDir/../libs debe encontrar el libs/ del repo.
	exists := newExists(filepath.Join("bin", "..", "libs", "dpfpdd.dll"))
	got := getDllPath("dpfpdd.dll", "bin", exists)
	if want := filepath.Clean(filepath.Join("bin", "..", "libs", "dpfpdd.dll")); got != want {
		t.Fatalf("lanzando desde bin: got %q want %q", got, want)
	}
}

func TestGetDllPathExeDirCandidates(t *testing.T) {
	exists := newExists(filepath.Join("C:", "app", "resources", "libs", "dpfj.dll"))
	got := getDllPath("dpfj.dll", filepath.Join("C:", "app"), exists)
	if want := filepath.Join("C:", "app", "resources", "libs", "dpfj.dll"); got != want {
		t.Fatalf("resources/libs: got %q want %q", got, want)
	}
}

func TestGetDllPathFallbackWhenNothingExists(t *testing.T) {
	// Rust devolvía paths[1] = "libs/<dll>" como último intento aunque no
	// exista, para que LoadLibrary pruebe la búsqueda estándar.
	got := getDllPath("dpfpdd.dll", "dondesea", newExists())
	if want := filepath.Join("libs", "dpfpdd.dll"); got != want {
		t.Fatalf("fallback: got %q want %q", got, want)
	}
}

func TestLoadOrderMirrorsRust(t *testing.T) {
	resolved := filepath.Join("libs", "dpfpdd.dll")
	got := loadOrder("dpfpdd.dll", resolved, true)
	want := []string{
		resolved,
		filepath.Join("src-tauri", "libs", "dpfpdd.dll"),
		filepath.Join("libs", "dpfpdd.dll"),
		"dpfpdd.dll",
		filepath.Join(`C:\Program Files\DigitalPersona\U.are.U SDK\Windows\Lib\x64`, "dpfpdd.dll"),
		filepath.Join(`C:\Program Files\DigitalPersona\Bin`, "dpfpdd.dll"),
		filepath.Join(`C:\Windows\System32`, "dpfpdd.dll"),
	}
	if len(got) != len(want) {
		t.Fatalf("longitud %d != %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if filepath.Clean(got[i]) != filepath.Clean(want[i]) {
			t.Fatalf("candidato %d: got %q want %q", i, got[i], want[i])
		}
	}
}

func TestLoadOrderDpfjHasNoProgramFilesBin(t *testing.T) {
	// dpfj.rs omitía la ruta ...\Bin; solo dpfpdd la probaba.
	for _, p := range loadOrder("dpfj.dll", filepath.Join("libs", "dpfj.dll"), false) {
		if filepath.Dir(filepath.Clean(p)) == filepath.Clean(`C:\Program Files\DigitalPersona\Bin`) {
			t.Fatalf("dpfj no debe probar Program Files\\Bin: %v", p)
		}
	}
}
