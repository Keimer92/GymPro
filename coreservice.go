package main

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"gympro/internal/appcfg"
	"gympro/internal/apperr"
	"gympro/internal/whatsapp"
	"time"
)

const (
	// reportsFolderName es la carpeta que el port de Tauri usaba para los PDFs
	// de reportes (documentDir + "Reportes GymPro").
	reportsFolderName = "Reportes GymPro"
	// maxReportPDFBytes acota lo que el frontend puede escribir por llamada:
	// un reporte de varias páginas rara vez pasa de algunos MB.
	maxReportPDFBytes = 40 << 20
)

// CoreService expone utilidades básicas de diagnóstico.
type CoreService struct {
	db *sql.DB
}

func NewCoreService(database *sql.DB) *CoreService {
	return &CoreService{db: database}
}

func (s *CoreService) Ping() string {
	if err := s.db.Ping(); err != nil {
		return "error: " + err.Error()
	}
	return "ok"
}

func (s *CoreService) DBPath() string {
	return appcfg.DBPath()
}

func (s *CoreService) TableCounts() (map[string]int64, error) {
	tables := []string{
		"members", "payments", "pricing_plans", "attendance", "settings", "users",
		"audit_logs", "user_fingerprints", "fingerprint_templates", "roles",
		"products", "sales", "sale_items", "categories",
	}
	counts := map[string]int64{}
	for _, t := range tables {
		var n int64
		if err := s.db.QueryRow("SELECT COUNT(*) FROM " + t).Scan(&n); err != nil {
			return nil, err
		}
		counts[t] = n
	}
	return counts, nil
}

// SaveReportPDF escribe en Documents/Reportes GymPro el PDF que el frontend
// generó con jsPDF y devuelve la ruta absoluta. Reemplaza al plugin de
// filesystem de Tauri: antes el guardado era silencioso porque la descarga del
// webview cae en Downloads.
func (s *CoreService) SaveReportPDF(fileName string, contentBase64 string) (string, error) {
	payload := contentBase64
	if i := strings.IndexByte(payload, ','); i >= 0 && strings.HasPrefix(payload, "data:") {
		payload = payload[i+1:]
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", apperr.Internal("El PDF no se pudo decodificar: %v", err)
	}
	if len(data) == 0 {
		return "", apperr.InternalText("El reporte está vacío")
	}
	if len(data) > maxReportPDFBytes {
		return "", apperr.InternalText("El reporte es demasiado grande")
	}

	dir, err := reportsDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, safeFileName(fileName, "pdf"))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", apperr.Internal("No se pudo guardar el reporte: %v", err)
	}
	return path, nil
}

// RevealInExplorer abre el Explorador de Windows con el archivo seleccionado.
func (s *CoreService) RevealInExplorer(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return apperr.Internal("%v", err)
	}
	if _, err := os.Stat(abs); err != nil {
		return apperr.NotFound("El archivo %s ya no existe", filepath.Base(abs))
	}
	if runtime.GOOS != "windows" {
		return nil
	}
	// explorer.exe devuelve un código de error incluso cuando abre la ventana,
	// así que el resultado no se consulta.
	return exec.Command("explorer.exe", "/select,"+abs).Start()
}

// OpenPath abre un archivo con la aplicación asociada, como hacía openPath de
// Tauri (por ejemplo, el CSV de clientes en Excel).
func (s *CoreService) OpenPath(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return apperr.Internal("%v", err)
	}
	if _, err := os.Stat(abs); err != nil {
		return apperr.NotFound("El archivo %s ya no existe", filepath.Base(abs))
	}
	if runtime.GOOS != "windows" {
		return apperr.InternalText("Abrir archivos solo está implementado en Windows")
	}
	// rundll32 + FileProtocolHandler evita el quoting de `cmd /c start`.
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", abs).Start()
}

// SaveTempFileBase64 escribe un archivo temporal (el PNG de un recibo que se
// envía por WhatsApp, por ejemplo) en la carpeta temp del sistema y devuelve su
// ruta. Reemplaza a tempDir()+writeFile() de Tauri.
func (s *CoreService) SaveTempFileBase64(fileName string, contentBase64 string) (string, error) {
	payload := contentBase64
	if i := strings.IndexByte(payload, ','); i >= 0 && strings.HasPrefix(payload, "data:") {
		payload = payload[i+1:]
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", apperr.Internal("El archivo no se pudo decodificar: %v", err)
	}
	if len(data) == 0 || len(data) > maxReportPDFBytes {
		return "", apperr.InternalText("El archivo está vacío o es demasiado grande")
	}
	dir, err := tempScratchDir()
	if err != nil {
		return "", err
	}
	// La extensión se respeta solo si está en la lista blanca; cualquier otra
	// se reemplaza por png (así un archivo escrito en Documents nunca queda .exe).
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(fileName)), ".")
	switch ext {
	case "png", "jpg", "jpeg", "webp":
	default:
		ext = "png"
	}
	path := filepath.Join(dir, safeFileName(fileName, ext))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", apperr.Internal("No se pudo escribir el archivo temporal: %v", err)
	}
	return path, nil
}

// DeleteTempFile borra un archivo creado por SaveTempFileBase64. Solo acepta
// rutas dentro de la carpeta temp para que el comando no se convierta en un
// borrador arbitrario desde el frontend.
func (s *CoreService) DeleteTempFile(path string) error {
	dir, err := tempScratchDir()
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return apperr.Internal("%v", err)
	}
	inside, err := filepath.Rel(dir, abs)
	if err != nil || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) || filepath.IsAbs(inside) {
		return apperr.Validation("Solo se pueden borrar archivos de la carpeta temporal")
	}
	if err := os.Remove(abs); err != nil {
		return apperr.Internal("No se pudo borrar %s: %v", filepath.Base(abs), err)
	}
	return nil
}

// DebugLog escribe una línea en app.log (mismo archivo que usa la sincronización
// con Cloudflare). Sirve para diagnosticar desde el frontend flujos que en
// release no tienen consola (generación de recibos, etc.).
func (s *CoreService) DebugLog(message string) error {
	// El log del Escritorio concentra la traza completa del flujo de WhatsApp,
	// incluidos los fallos que sólo se ven en la interfaz (recibo, envío, QR).
	whatsapp.DiagFromFrontend(message)

	dir := appcfg.LogsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, "app.log")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	ts := time.Now().Format("2006-01-02 15:04:05")
	_, err = fmt.Fprintf(f, "%s [frontend] %s\n", ts, message)
	return err
}

func tempScratchDir() (string, error) {
	dir := filepath.Join(os.TempDir(), "GymPro")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", apperr.Internal("No se pudo crear %s: %v", dir, err)
	}
	return dir, nil
}

func reportsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", apperr.Internal("No se pudo abrir la carpeta de documentos: %v", err)
	}
	dir := filepath.Join(home, "Documents", reportsFolderName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", apperr.Internal("No se pudo crear %s: %v", dir, err)
	}
	return dir, nil
}

// safeFileName deja un nombre usable en Windows: sin rutas, sin caracteres
// reservados y con una extensión conocida; si no trae ninguna, se aplica
// defaultExt ("pdf" o "png").
func safeFileName(name string, defaultExt string) string {
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	base = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 0x20 {
			return '-'
		}
		return r
	}, base)
	base = strings.TrimSpace(strings.Trim(base, "."))
	if base == "" {
		base = "archivo"
	}
	if len(base) > 120 {
		base = base[:120]
	}
	// La extensión la decide el llamador (pdf, png): si el nombre trae otra, se
	// reemplaza. Así un archivo escrito en Documents nunca queda con .exe.
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(base), "."))
	if ext != defaultExt {
		base = strings.TrimSuffix(base, filepath.Ext(base))
		if base == "" {
			base = "archivo"
		}
		return fmt.Sprintf("%s.%s", base, defaultExt)
	}
	return base
}
