package appcfg

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	// appFolderName es la carpeta de datos, logs y base de datos: el nombre
	// visible de la app, no el identificador inverso (regla universal de
	// Compass Go). En Windows queda en %APPDATA%\GymPro y en Linux en
	// $XDG_DATA_HOME/GymPro.
	appFolderName = "GymPro"

	// identifier y oldIdentifier son carpetas legacy de builds anteriores.
	// Solo se usan para migrar datos existentes hacia appFolderName.
	identifier    = "com.keimer.gympro"
	oldIdentifier = "com.gympro.admin"
)

// legacyIdentifiers son las carpetas de datos usadas por versiones previas.
var legacyIdentifiers = []string{identifier, oldIdentifier}

// AppDataDir devuelve la carpeta de datos de la app. Prioriza un directorio que
// ya contenga la BD; si existe una carpeta legacy con datos, la migra a
// appFolderName antes de devolverla.
func AppDataDir() string {
	candidates := []string{
		roamingDir(),
		localDir(),
	}
	for _, c := range candidates {
		if hasDB(c) {
			return c
		}
	}
	migrateLegacyDirs(roamingDir())
	if hasDB(roamingDir()) {
		return roamingDir()
	}
	migrateLegacyRelativeDir(roamingDir())
	return roamingDir()
}

// roamingBase es la carpeta base de datos: %APPDATA% en Windows y la carpeta
// XDG ($XDG_DATA_HOME o ~/.local/share) en el resto. Sin este respaldo, Linux
// quedaba con una ruta relativa dependiente del directorio de trabajo: cada
// lanzamiento desde otra carpeta podía abrir una base distinta.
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
	return filepath.Join(roamingBase(), appFolderName)
}

func localDir() string {
	return filepath.Join(localBase(), appFolderName)
}

// legacyDir devuelve la carpeta de datos de una versión anterior con el
// identificador indicado, en la misma base que el destino.
func legacyDir(base, id string) string {
	return filepath.Join(base, id)
}

// migrateLegacyDirs migra una carpeta legacy con BD (com.keimer.gympro o
// com.gympro.admin) a la carpeta nueva con el nombre de la app.
func migrateLegacyDirs(dst string) {
	if hasDB(dst) {
		return
	}
	for _, base := range []string{roamingBase(), localBase()} {
		for _, id := range legacyIdentifiers {
			legacy := legacyDir(base, id)
			if !hasDB(legacy) {
				continue
			}
			if migrateDir(legacy, dst) {
				return
			}
		}
	}
}

// migrateDir mueve el contenido de legacy a dst si dst todavía no tiene BD.
// Primero intenta un rename (atómico y rápido); si falla, copia y solo borra
// el origen cuando la copia contiene la BD.
func migrateDir(legacy, dst string) bool {
	if hasDB(dst) {
		return true
	}
	if filepath.Clean(legacy) == filepath.Clean(dst) {
		return false
	}
	if _, err := os.Stat(legacy); err != nil {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return false
	}
	if _, err := os.Stat(dst); os.IsNotExist(err) {
		if err := os.Rename(legacy, dst); err == nil {
			return hasDB(dst)
		}
	}
	if copyDirRecursive(legacy, dst) && hasDB(dst) {
		_ = os.RemoveAll(legacy)
		return true
	}
	return false
}

// migrateLegacyRelativeDir rescata la BD de los builds Linux anteriores, que
// sin APPDATA la guardaban en ./com.keimer.gympro (relativo al directorio de
// trabajo). Sólo copia si el destino todavía no tiene base.
func migrateLegacyRelativeDir(dst string) {
	if hasDB(dst) {
		return
	}
	for _, id := range legacyIdentifiers {
		legacy, err := filepath.Abs(id)
		if err != nil || !hasDB(legacy) {
			continue
		}
		if filepath.Clean(legacy) == filepath.Clean(dst) {
			continue
		}
		if migrateDir(legacy, dst) {
			return
		}
	}
}

func hasDB(dir string) bool {
	matches, _ := filepath.Glob(filepath.Join(dir, "gympro*.db"))
	return len(matches) > 0
}

// MigrateOldData copia los datos desde los identificadores viejos
// (com.gympro.admin y com.keimer.gympro) si la BD aún no existe en el
// directorio nuevo, igual que lib.rs de Tauri.
func MigrateOldData() {
	base := AppDataDir()
	if hasDB(base) {
		return
	}
	for _, id := range legacyIdentifiers {
		oldDir := legacyDir(roamingBase(), id)
		if _, err := os.Stat(oldDir); err != nil {
			continue
		}
		fmt.Printf("MIGRATION: Copiando datos de %s -> %s\n", oldDir, base)
		ok := migrateDir(oldDir, base)
		if ok {
			fmt.Println("MIGRATION: Copia completa; eliminando directorio viejo")
		} else {
			fmt.Printf("MIGRATION: Copia incompleta; se conserva el directorio viejo %s\n", oldDir)
		}
		return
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
	return filepath.Join(localBase(), appFolderName)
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
