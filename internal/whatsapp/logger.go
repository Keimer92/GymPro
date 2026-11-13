package whatsapp

import (
	"fmt"
	"os"
	"os/exec"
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
	var engineDir string
	if eng := strings.TrimSpace(os.Getenv("COMPASS_WHATSAPP_ENGINE")); eng != "" {
		engineDir = eng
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

	// En debug el bundle puede no estar generado todavía; lo construimos bajo
	// demanda con el node.exe del propio engine canónico para no depender de un
	// node del sistema. Solo aplica al bundle, no a node.exe.
	if engineDir != "" && rel == "whatsapp-engine-bundle/index.js" {
		ensureCanonicalBundle(engineDir)
	}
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

// bundleBuildMu serializa la generación del bundle para no disparar dos builds en
// paralelo si varias rutinas lo pidieran a la vez.
var bundleBuildMu sync.Mutex

// ensureCanonicalBundle genera whatsapp-engine-bundle con `node bundle.mjs` dentro
// del engine canónico si todavía no existe. Usa el node.exe que vive en el propio
// engine (no requiere node en el PATH). Es un no-op si el bundle ya está presente
// o si no hay node.exe disponible para generarlo.
func ensureCanonicalBundle(engineDir string) {
	bundle := filepath.Join(engineDir, "whatsapp-engine-bundle", "index.js")
	if _, err := os.Stat(bundle); err == nil {
		return
	}
	bundleBuildMu.Lock()
	defer bundleBuildMu.Unlock()
	// Re-chequeo tras tomar el lock: otro llamante pudo generarlo mientras tanto.
	if _, err := os.Stat(bundle); err == nil {
		return
	}
	node := filepath.Join(engineDir, "node.exe")
	if _, err := os.Stat(node); err != nil {
		waLog(fmt.Sprintf("auto-build del bundle omitido: no hay node.exe en el engine canónico %s", engineDir))
		return
	}
	waLog(fmt.Sprintf("bundle del motor ausente en %s; generándolo con `node bundle.mjs`", engineDir))
	cmd := exec.Command(node, "bundle.mjs")
	cmd.Dir = engineDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		waCritical("falló el auto-build del bundle del motor: %v", err)
	}
}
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
