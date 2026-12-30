package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	envUpdateURL = "GYMPRO_UPDATE_URL"
	// El manifiesto por defecto es la última release de GitHub, donde publica
	// el workflow de Compass Go (`.github/workflows/compass-release.yml`): el
	// parser acepta tanto la respuesta de la API de releases de GitHub como el
	// manifiesto plano {version,notes,url,sha256,mandatory} del Worker.
	defaultUpdateURL = "https://api.github.com/repos/Keimer92/GymPro/releases/latest"
)

// UpdateInfo es el estado que consume la UI: versión actual y, si hay una
// publicación más nueva, los datos para descargarla e instalarla.
type UpdateInfo struct {
	Configured bool   `json:"configured"`
	Available  bool   `json:"available"`
	Current    string `json:"current"`
	Version    string `json:"version"`
	Notes      string `json:"notes"`
	URL        string `json:"url"`
	SHA256     string `json:"sha256"`
	Mandatory  bool   `json:"mandatory"`
}

// updateManifest es el JSON publicado por el Worker (o cualquier CDN estática)
// o la respuesta de la API de releases de GitHub (`releases/latest`).
type updateManifest struct {
	Version   string `json:"version"`
	Notes     string `json:"notes"`
	URL       string `json:"url"`
	SHA256    string `json:"sha256"`
	Mandatory bool   `json:"mandatory"`

	// Forma de la API de releases de GitHub.
	TagName string    `json:"tag_name"`
	Body    string    `json:"body"`
	HTMLURL string    `json:"html_url"`
	Assets  []ghAsset `json:"assets"`
}

// ghAsset es un asset de la API de releases de GitHub.
type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
	Digest             string `json:"digest"`
}

// normalizeGitHubManifest traduce la respuesta de GitHub al manifiesto plano:
// versión desde el tag, notas del cuerpo y URL del instalador (NSIS en
// Windows; APK en Android, prefiriendo el universal). Evita el binario crudo
// que el workflow también adjunta al release.
func normalizeGitHubManifest(m *updateManifest) error {
	m.Version = strings.TrimPrefix(strings.TrimSpace(m.TagName), "v")
	if m.Notes == "" {
		m.Notes = m.Body
	}
	if m.URL == "" {
		m.URL = m.HTMLURL
	}
	best := -1
	if runtime.GOOS == "android" {
		for _, a := range m.Assets {
			low := strings.ToLower(a.Name)
			if !strings.HasSuffix(low, ".apk") || a.BrowserDownloadURL == "" {
				continue
			}
			score := 1
			if strings.Contains(low, "universal") {
				score = 3
			} else if strings.Contains(low, "arm64") {
				score = 2
			}
			if score > best {
				best = score
				m.URL = a.BrowserDownloadURL
				m.SHA256 = digestHex(a.Digest)
			}
		}
		if best < 0 {
			return errors.New("la release de GitHub no incluye un APK para Android")
		}
		return nil
	}
	for _, a := range m.Assets {
		low := strings.ToLower(a.Name)
		if !strings.HasSuffix(low, ".exe") || a.BrowserDownloadURL == "" {
			continue
		}
		if strings.Contains(low, "arm64") {
			continue
		}
		score := 1
		if strings.Contains(low, "installer") || strings.Contains(low, "setup") {
			score = 3
		}
		if score > best {
			best = score
			m.URL = a.BrowserDownloadURL
			m.SHA256 = digestHex(a.Digest)
		}
	}
	if best < 0 {
		return errors.New("la release de GitHub no incluye un instalador .exe")
	}
	return nil
}

// digestHex extrae el hexadecimal de un digest de GitHub ("sha256:<hex>").
func digestHex(d string) string {
	d = strings.TrimSpace(d)
	if strings.HasPrefix(strings.ToLower(d), "sha256:") {
		return strings.TrimSpace(d[len("sha256:"):])
	}
	return ""
}

// UpdateService consulta el manifiesto de actualizaciones al arrancar y, si el
// usuario acepta, descarga el instalador NSIS, lo verifica y lo ejecuta en modo
// silencioso (/S). El instalador reemplaza el ejecutable y resources\.
type UpdateService struct {
	current     string
	manifestURL string
	emit        func(string, any)
	quit        func()

	mu      sync.Mutex
	pending *updateManifest
}

func NewUpdateService(currentVersion string, emit func(string, any), quit func()) *UpdateService {
	manifestURL := strings.TrimSpace(os.Getenv(envUpdateURL))
	if manifestURL == "" {
		manifestURL = defaultUpdateURL
	}
	return &UpdateService{
		current:     strings.TrimSpace(currentVersion),
		manifestURL: manifestURL,
		emit:        emit,
		quit:        quit,
	}
}

// Info devuelve la versión en ejecución sin tocar la red.
func (s *UpdateService) Info() UpdateInfo {
	return UpdateInfo{
		Configured: s.manifestURL != "",
		Current:    s.current,
	}
}

// Check consulta el manifiesto y devuelve si hay una versión más nueva.
// Un error de red no se propaga como fallo fatal: la app debe abrir igual.
func (s *UpdateService) Check() (*UpdateInfo, error) {
	info := s.Info()
	if !info.Configured {
		return &info, nil
	}

	manifest, err := s.fetchManifest()
	if err != nil {
		return &info, err
	}
	if manifest == nil || strings.TrimSpace(manifest.Version) == "" {
		return &info, nil
	}

	info.Version = strings.TrimSpace(manifest.Version)
	info.Notes = manifest.Notes
	info.URL = manifest.URL
	info.SHA256 = manifest.SHA256
	info.Mandatory = manifest.Mandatory

	if compareVersions(info.Version, s.current) > 0 {
		info.Available = true
		s.mu.Lock()
		s.pending = manifest
		s.mu.Unlock()
	}
	return &info, nil
}

func (s *UpdateService) fetchManifest() (*updateManifest, error) {
	u, err := url.Parse(s.manifestURL)
	if err != nil {
		return nil, fmt.Errorf("URL de actualizaciones inválida: %w", err)
	}
	if !strings.EqualFold(u.Host, "api.github.com") {
		q := u.Query()
		q.Set("version", s.current)
		platform := "windows"
		if runtime.GOOS == "android" {
			platform = "android"
		}
		q.Set("platform", platform)
		u.RawQuery = q.Encode()
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "GymPro/"+s.current)
	req.Header.Set("Cache-Control", "no-cache")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.New("no hay manifiesto de actualizaciones publicado")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("manifiesto de actualizaciones: HTTP %d", resp.StatusCode)
	}

	var manifest updateManifest
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&manifest); err != nil {
		return nil, fmt.Errorf("manifiesto de actualizaciones inválido: %w", err)
	}
	if manifest.Version == "" && manifest.TagName != "" {
		if err := normalizeGitHubManifest(&manifest); err != nil {
			return nil, err
		}
	}
	return &manifest, nil
}

// DownloadAndInstall descarga el instalador de la versión pendiente, verifica
// su digest, lo lanza en modo silencioso y cierra la app para que pueda
// reemplazar el ejecutable en uso.
func (s *UpdateService) DownloadAndInstall() (string, error) {
	s.mu.Lock()
	manifest := s.pending
	s.mu.Unlock()
	if manifest == nil {
		return "", errors.New("no hay una actualización pendiente")
	}
	if runtime.GOOS == "android" {
		return s.downloadAndInstallAndroid(manifest)
	}
	if strings.TrimSpace(manifest.URL) == "" {
		return "", errors.New("el manifiesto no incluye una URL de descarga")
	}

	dir := filepath.Join(os.TempDir(), "gympro-update")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	name := filepath.Base(manifest.URL)
	if decoded, err := url.PathUnescape(name); err == nil {
		name = decoded
	}
	if name == "" || name == "." || name == "/" || name == ".." || !strings.HasSuffix(strings.ToLower(name), ".exe") {
		name = "GymPro-Setup-" + manifest.Version + ".exe"
	}
	dest := filepath.Join(dir, name)

	if err := s.download(manifest.URL, dest); err != nil {
		return "", err
	}
	if err := verifySHA256(dest, manifest.SHA256); err != nil {
		_ = os.Remove(dest)
		return "", err
	}

	if err := runInstaller(dest); err != nil {
		return "", err
	}

	// El instalador necesita que el proceso termine para sobrescribir el exe.
	if s.quit != nil {
		go func() {
			time.Sleep(1200 * time.Millisecond)
			s.quit()
		}()
	}
	return dest, nil
}

func (s *UpdateService) download(rawURL, dest string) error {
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Get(rawURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("descarga del instalador: HTTP %d", resp.StatusCode)
	}

	tmp := dest + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}

	total := resp.ContentLength
	var written int64
	lastPercent := -1
	buf := make([]byte, 64*1024)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				out.Close()
				_ = os.Remove(tmp)
				return err
			}
			written += int64(n)
			if total > 0 && s.emit != nil {
				percent := int(written * 100 / total)
				if percent != lastPercent && (percent%5 == 0 || percent == 100) {
					lastPercent = percent
					s.emit("update-progress", map[string]any{"percent": percent})
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			out.Close()
			_ = os.Remove(tmp)
			return readErr
		}
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

func verifySHA256(path, expected string) error {
	expected = strings.ToLower(strings.TrimSpace(expected))
	if expected == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if got != expected {
		return fmt.Errorf("el instalador descargado no coincide con la firma esperada")
	}
	return nil
}

// compareVersions compara dos versiones semánticas simples (1.2.3, v1.2.3,
// 1.2.3-beta). Devuelve >0 si a es más nueva que b.
func compareVersions(a, b string) int {
	pa := parseVersion(a)
	pb := parseVersion(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			if pa[i] > pb[i] {
				return 1
			}
			return -1
		}
	}
	return 0
}

func parseVersion(v string) [3]int {
	var out [3]int
	v = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(v), "v"))
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	for i, part := range strings.Split(v, ".") {
		if i >= 3 {
			break
		}
		n, _ := strconv.Atoi(strings.TrimSpace(part))
		out[i] = n
	}
	return out
}
