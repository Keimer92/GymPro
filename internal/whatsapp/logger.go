package whatsapp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gympro/internal/appcfg"
)

// Paridad con commands/whatsapp.rs: un único whatsapp.log en AppData con
// rotación de 5 MB y 3 archivos históricos.
const (
	logMaxBytes = 5 * 1024 * 1024
	logMaxFiles = 3
)

var (
	logPathOnce sync.Once
	logPath     string
)

func logFilePath() string {
	logPathOnce.Do(func() {
		dir := appcfg.AppDataDir()
		_ = os.MkdirAll(dir, 0o755)
		logPath = filepath.Join(dir, "whatsapp.log")
	})
	return logPath
}

func rotateLog(path string) {
	info, err := os.Stat(path)
	if err != nil || info.Size() < logMaxBytes {
		return
	}
	_ = os.Remove(fmt.Sprintf("%s.%d", path, logMaxFiles))
	for i := logMaxFiles - 1; i >= 1; i-- {
		_ = os.Rename(fmt.Sprintf("%s.%d", path, i), fmt.Sprintf("%s.%d", path, i+1))
	}
	_ = os.Rename(path, path+".1")
}

func waLog(msg string) {
	path := logFilePath()
	rotateLog(path)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
}

func waTrace(format string, a ...any) {
	line := "WA_TRACE: " + fmt.Sprintf(format, a...)
	fmt.Println(line)
	waLog(line)
}

func waCritical(format string, a ...any) {
	line := "WA_CRITICAL: " + fmt.Sprintf(format, a...)
	fmt.Fprintln(os.Stderr, line)
	waLog(line)
}

// engineFile localiza recursos del motor. En producción viven junto al exe y en
// desarrollo en el árbol del proyecto (cwd = raíz del repo al correr `wails3 dev`).
//
// Si COMPASS_WHATSAPP_ENGINE apunta al engine canónico (la misma variable que usa
// Compass Go en internal/tasks/whatsapp_engine.go), se reutiliza directamente sin
// copiar nada a GymPro: node.exe y whatsapp-engine-bundle ya viven ahí. Esto cubre
// el modo debug (`wails3 dev`), que no pasa por el staging de Compass.
func engineFile(rel string) string {
	exe := appcfg.ExecutableDir()
	bases := make([]string, 0, 11)
	if eng := strings.TrimSpace(os.Getenv("COMPASS_WHATSAPP_ENGINE")); eng != "" {
		bases = append(bases, eng)
	}
	bases = append(bases,
		exe,
		filepath.Join(exe, "bin"),
		filepath.Join(exe, "resources"),
		filepath.Join(exe, ".."),
		filepath.Join(exe, "..", "resources"),
		filepath.Join(exe, "..", ".."),
		filepath.Join(exe, "..", "..", "resources"),
		".",
		"resources",
	)
	for _, b := range bases {
		p := filepath.Join(b, rel)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			// Debe ser absoluta: el motor se lanza con cwd = AppData, así que una
			// ruta relativa dejaría de resolverse al cambiar de directorio.
			if abs, err := filepath.Abs(p); err == nil {
				return abs
			}
			return p
		}
	}
	return ""
}

// findFirst devuelve la primera ruta existente entre las candidatas relativas.
func findFirst(candidates ...string) string {
	for _, rel := range candidates {
		if p := engineFile(rel); p != "" {
			return p
		}
	}
	return ""
}

func cleanNumber(number string) string {
	return strings.NewReplacer("+", "", "-", "", " ", "").Replace(number)
}
