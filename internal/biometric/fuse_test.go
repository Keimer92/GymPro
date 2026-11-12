package biometric

import (
	"strings"
	"testing"
)

// Rutas de FuseEnrollmentTemplates que no tocan el motor: los mensajes son
// verificables tal cual los devolvía Rust (sin prefijo AppError).

func TestFuseRequiereDosHuellas(t *testing.T) {
	_, err := FuseEnrollmentTemplates([]string{"AAA="})
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "Se requieren al menos 2 huellas para realizar la fusión biométrica" {
		t.Fatalf("texto divergente: %v", err)
	}
	_, err = FuseEnrollmentTemplates(nil)
	if err == nil {
		t.Fatal("nil también debe errorar")
	}
}

func TestFuseDecodificaMuestraNumerada(t *testing.T) {
	_, err := FuseEnrollmentTemplates([]string{"AAAA", "!!inválida!!"})
	if err == nil {
		t.Fatal("expected error")
	}
	// La muestra 1 es base64 válido pero <1000 bytes → pasa directo como FMD;
	// la numeración del mensaje es 1-indexada sobre la que falla.
	if !strings.HasPrefix(err.Error(), "Error decodificando muestra 2: ") {
		t.Fatalf("mensaje inesperado: %v", err)
	}
	if strings.HasPrefix(err.Error(), "Biometric service error") ||
		strings.HasPrefix(err.Error(), "Error de Validación") {
		t.Fatal("los errores de fusión viajan crudos (Result<_, String> en Rust)")
	}
}
