package digitalpersona

import "gympro/internal/apperr"

// apperrNotLoaded reproduce el texto exacto con el que Rust reportaba la
// imposibilidad de cargar dpfpdd.dll; el detalle varía por plataforma.
func apperrNotLoaded(detail string) error {
	return apperr.Biometric(
		"No se pudo cargar el driver DigitalPersona.\nSe buscaron las librerías en 'libs/' y rutas del sistema.\nError detalle: %s",
		detail)
}
