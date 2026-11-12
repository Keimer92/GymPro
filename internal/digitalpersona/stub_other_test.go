//go:build !windows

package digitalpersona

import (
	"strings"
	"sync/atomic"
	"testing"
)

// Sin Windows el paquete debe degradar sin pánico y con el texto de Rust.

func TestStubNewMensajedeRust(t *testing.T) {
	_, err := New()
	if err == nil {
		t.Fatal("New() debe fallar fuera de Windows")
	}
	if !strings.Contains(err.Error(), "No se pudo cargar el driver DigitalPersona") {
		t.Fatalf("mensaje inesperado: %v", err)
	}
	if !strings.HasPrefix(err.Error(), "Biometric service error: ") {
		t.Fatalf("falta prefijo AppError::Biometric: %v", err)
	}
}

func TestStubSdkNoPanic(t *testing.T) {
	s := &Sdk{}
	if _, err := s.VerifyConnection(); err == nil {
		t.Error("VerifyConnection debe errorar")
	}
	if _, _, _, err := s.CaptureRaw(); err == nil {
		t.Error("CaptureRaw debe errorar")
	}
	var stop atomic.Bool
	stop.Store(true)
	if err := s.StartListening(&stop, func(string) {}); err == nil {
		t.Error("StartListening debe errorar")
	}
}

func TestStubDpfjDegrada(t *testing.T) {
	msgs := []string{}
	if _, err := CreateFmdFromFid([]byte("x")); err != nil {
		msgs = append(msgs, err.Error())
	}
	if _, err := CompareFmdsScore([]byte("x"), []byte("y")); err != nil {
		msgs = append(msgs, err.Error())
	}
	if _, err := CreateEnrollmentFmd([][]byte{{1}}); err != nil {
		msgs = append(msgs, err.Error())
	}
	for _, m := range msgs {
		if m != "No se pudo cargar dpfj.dll" {
			t.Errorf("texto divergente de dpfj.rs: %q", m)
		}
	}
}
