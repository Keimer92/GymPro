package appcfg

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	identifier    = "com.keimer.gympro"
	oldIdentifier = "com.gympro.admin"
)

// AppDataDir replica la ruta de datos de la app Tauri (Roaming).
// Prioriza un directorio que ya contenga la BD; si ninguno existe, usa Roaming.
func AppDataDir() string {
	candidates := []string{
		roamingDir(),
		localDir(),
	}
	for _, c := range candidates {
		if hasDB(c) || hasOldDB(c) {
			return c
		}
	}
	migrateLegacyRelativeDir(roamingDir())
	return roamingDir()
}

// roamingBase es la carpeta base de datos: %APPDATA% en Windows y la carpeta
// XDG ($XDG_DATA_HOME o ~/.local/share) en el resto. Sin este respaldo, Linux
// quedaba con la ruta relativa "com.keimer.gympro", dependiente del directorio
// de trabajo: cada lanzamiento desde otra carpeta podía abrir una base distinta.
func roamingBase() string {
	if base := os.Getenv("APPDATA"); base != "" {
		return base
	}
	return xdgDataHome()
}

func localBase() string {
	if base := os.Getenv("LOCALAPPDATA"); base != "" {
		return base
	}
	return xdgDataHome()
}

func xdgDataHome() string {
	if base := os.Getenv("XDG_DATA_HOME"); base != "" {
		return base
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".local", "share")
	}
	return "."
}

func roamingDir() string {
	return filepath.Join(roamingBase(), identifier)
}

func localDir() string {
	return filepath.Join(localBase(), identifier)
}

// migrateLegacyRelativeDir rescata la BD de los builds Linux anteriores, que
// sin APPDATA la guardaban en ./com.keimer.gympro (relativo al directorio de
// trabajo). Sólo copia si el destino todavía no tiene base.
func migrateLegacyRelativeDir(dst string) {
	if hasDB(dst) {
		return
	}
	legacy, err := filepath.Abs(identifier)
	if err != nil || !hasDB(legacy) {
		return
	}
	if filepath.Clean(legacy) == filepath.Clean(dst) {
		return
	}
	_ = copyDirRecursive(legacy, dst)
}

func hasDB(dir string) bool {
	matches, _ := filepath.Glob(filepath.Join(dir, "gympro*.db"))
	return len(matches) > 0
}

func hasOldDB(dir string) bool {
	matches, _ := filepath.Glob(filepath.Join(filepath.Dir(dir), oldIdentifier, "gympro*.db"))
	return len(matches) > 0
}

// MigrateOldData copia los datos desde el identifier viejo (com.gympro.admin)
// si la BD aún no existe en el directorio nuevo, igual que lib.rs de Tauri.
func MigrateOldData() {
	base := AppDataDir()
	if hasDB(base) {
		return
	}
	oldDir := filepath.Join(roamingBase(), oldIdentifier)
	if _, err := os.Stat(oldDir); err != nil {
		return
	}
	fmt.Printf("MIGRATION: Copiando datos de %s -> %s\n", oldDir, base)
	ok := copyDirRecursive(oldDir, base) && hasDB(base)
	if ok {
		fmt.Println("MIGRATION: Copia completa; eliminando directorio viejo")
		_ = os.RemoveAll(oldDir)
	} else {
		fmt.Printf("MIGRATION: Copia incompleta; se conserva el directorio viejo %s\n", oldDir)
	}
}

func copyDirRecursive(src, dst string) bool {
	entries, err := os.ReadDir(src)
	if err != nil {
		return false
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return false
	}
	ok := true
	for _, e := range entries {
		to := filepath.Join(dst, e.Name())
		if e.IsDir() {
			if !copyDirRecursive(filepath.Join(src, e.Name()), to) {
				ok = false
			}
			continue
		}
		name := strings.ToLower(e.Name())
		if strings.HasSuffix(name, ".log") || strings.HasPrefix(name, "whatsapp.log") {
			continue
		}
		if !copyFile(filepath.Join(src, e.Name()), to) {
			ok = false
		}
	}
	return ok
}

func copyFile(src, dst string) bool {
	in, err := os.Open(src)
	if err != nil {
		return false
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return false
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return false
	}
	return true
}

// DBPath devuelve la ruta de la BD respetando GYMPRO_PROFILE.
func DBPath() string {
	name := "gympro.db"
	if profile := sanitizeProfile(os.Getenv("GYMPRO_PROFILE")); profile != "" {
		name = fmt.Sprintf("gympro-%s.db", profile)
	}
	return filepath.Join(AppDataDir(), name)
}

func sanitizeProfile(p string) string {
	var b strings.Builder
	for _, r := range p {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// LogsDir es el directorio de logs (Local, como data_local_dir de Tauri).
func LogsDir() string {
	return filepath.Join(localBase(), identifier)
}

// ExecutableDir es el directorio del ejecutable.
func ExecutableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

// ResolveFile busca un archivo relativo en varias rutas base (dir del exe,
// exe/bin, exe/resources, cwd) como hacía la resolución de resources/DLLs.
func ResolveFile(rel string) string {
	bases := []string{
		ExecutableDir(),
		filepath.Join(ExecutableDir(), "bin"),
		filepath.Join(ExecutableDir(), "resources"),
		".",
	}
	for _, b := range bases {
		p := filepath.Join(b, rel)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join(ExecutableDir(), rel)
}
