package biometric

import (
	"testing"
)

// Sin hardware no se puede abrir el lector, pero sí la máquina de estados
// del escaneo de fondo que observa el frontend (FingerprintModal/MainLayout).

func TestStartBackgroundScanIdempotenteSiYaEscucha(t *testing.T) {
	m := New(nil)
	m.isListening.Store(true)
	m.shouldStop.Store(false)
	// Rust: si está escuchando y no hay señal de pare, no-op silencioso.
	if err := m.StartBackgroundScan(); err != nil {
		t.Fatalf("no-op esperado, got %v", err)
	}
	// No debe haber soltado las banderas.
	if !m.isListening.Load() || m.shouldStop.Load() {
		t.Fatal("Start no-op no debe tocar el estado")
	}
}

func TestStopBackgroundScanSiempreNilYSenaliza(t *testing.T) {
	m := New(nil)
	if err := m.StopBackgroundScan(); err != nil {
		t.Fatalf("stop nunca errora (igual que Rust), got %v", err)
	}
	if !m.shouldStop.Load() {
		t.Fatal("shouldStop debe quedar marcado")
	}
	if m.isListening.Load() {
		t.Fatal("sin goroutine escuchando, isListening debe seguir falso tras la espera")
	}
}

func TestSharedEsUnico(t *testing.T) {
	if Shared(nil) != Shared(nil) {
		t.Fatal("Shared debe devolver el mismo manager (estado de escucha único)")
	}
}
