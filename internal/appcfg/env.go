package appcfg

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// LoadDotEnv carga pares KEY=VALUE desde el primer .env que exista y devuelve
// su ruta ("" si no hay ninguno). Se llama al arrancar, antes de resolver la
// base de datos, para que variables como GYMPRO_PROFILE también funcionen.
//
// Orden de búsqueda: carpeta de datos de la app (instalación real), junto al
// ejecutable, su subcarpeta resources y el directorio de trabajo (desarrollo).
//
// Las variables ya presentes en el entorno real tienen prioridad: un .env
// nunca pisa lo que exportó el sistema o el operador.
func LoadDotEnv() string {
	for _, path := range envCandidates() {
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		if err := applyEnvFile(path); err != nil {
			continue
		}
		return path
	}
	return ""
}

func envCandidates() []string {
	exeDir := ExecutableDir()
	return []string{
		filepath.Join(AppDataDir(), ".env"),
		filepath.Join(exeDir, ".env"),
		filepath.Join(exeDir, "resources", ".env"),
		// El build de Wails deja el ejecutable en bin/: su padre es la raíz
		// del proyecto, donde vive el .env de desarrollo.
		filepath.Join(filepath.Dir(exeDir), ".env"),
		".env",
	}
}

func applyEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return scanner.Err()
}
