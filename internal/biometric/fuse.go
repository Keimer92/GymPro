package biometric

import (
	"encoding/base64"
	"errors"
	"fmt"

	"gympro/internal/digitalpersona"
)

// FuseEnrollmentTemplates port del comando homónimo: N FIDs base64 → N FMDs →
// una plantilla de inscripción FMD base64. Devuelve errores "crudos" (sin
// prefijo AppError) porque Rust los tipó como Result<_, String> y el
// frontend muestra el mensaje tal cual.
func FuseEnrollmentTemplates(templates []string) (string, error) {
	if len(templates) < 2 {
		return "", errors.New("Se requieren al menos 2 huellas para realizar la fusión biométrica")
	}

	fmds := make([][]byte, 0, len(templates))
	for i, t := range templates {
		fidBytes, err := base64.StdEncoding.DecodeString(t)
		if err != nil {
			return "", fmt.Errorf("Error decodificando muestra %d: %w", i+1, err)
		}
		// Igual que Rust: <1000 bytes ya se considera FMD listo.
		fmdBytes := fidBytes
		if len(fidBytes) >= 1000 {
			converted, err := digitalpersona.CreateFmdFromFid(fidBytes)
			if err != nil {
				return "", fmt.Errorf("Error de procesamiento en muestra %d: %w", i+1, err)
			}
			fmdBytes = converted
		}
		fmds = append(fmds, fmdBytes)
	}

	enrollment, err := digitalpersona.CreateEnrollmentFmd(fmds)
	if err != nil {
		return "", fmt.Errorf("Error de fusión en el motor biométrico: %w. Asegúrate de colocar el mismo dedo de forma firme.", err)
	}
	return base64.StdEncoding.EncodeToString(enrollment), nil
}
