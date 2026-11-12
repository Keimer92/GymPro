package printer

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

// ReadFileAsBase64 porta read_file_as_base64: devuelve una data URL
// (data:image/png;base64,...) lista para el <img> del recibo o para el logo que
// viaja dentro de receipt_data.
func ReadFileAsBase64(filePath string) (string, error) {
	path := CleanFilePath(filePath)

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("error leyendo el archivo %q: %v", path, err)
	}

	return "data:" + mimeTypeFor(path) + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// CleanFilePath quita los prefijos file:// y asset:// que manda el frontend.
//
// DESVIACIÓN: Rust hacía un replace plano, que sobre "file:///C:/..." dejaba
// "/C:/..." y el archivo no se abría. Aquí se quita además la barra sobrante
// para que las URL de archivo de Windows funcionen.
func CleanFilePath(filePath string) string {
	path := strings.ReplaceAll(filePath, "file://", "")
	path = strings.ReplaceAll(path, "asset://", "")
	if len(path) >= 3 && path[0] == '/' && isLetter(path[1]) && path[2] == ':' {
		path = path[1:]
	}
	return path
}

func isLetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// mimeTypeFor es el mismo mapa por extensión, con png como valor por defecto.
func mimeTypeFor(path string) string {
	lower := strings.ToLower(path)
	switch {
	case strings.HasSuffix(lower, ".png"):
		return "image/png"
	case strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(lower, ".gif"):
		return "image/gif"
	case strings.HasSuffix(lower, ".webp"):
		return "image/webp"
	default:
		return "image/png"
	}
}
