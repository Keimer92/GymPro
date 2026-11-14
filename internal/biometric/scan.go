package biometric

import (
	"fmt"
	"time"

	"gympro/internal/apperr"
	"gympro/internal/digitalpersona"
)

// scanRetryDelay: pausa entre reintentos del listener cuando el lector quedó
// ocupado (Rust: 500 ms).
const scanRetryDelay = 500 * time.Millisecond

// stopWaitTimeouts: Rust esperaba 20 x 100 ms a que el hilo libere el
// dispositivo antes de reportar o continuar.
const stopWaitAttempts = 20

// StartBackgroundScan espejo del comando tauri: si ya está escuchando sin
// señal de pare, es no-op; si está en proceso de pare, espera al hilo viejo.
// El loop del goroutine recarga el SDK en cada iteración para sobrevivir a
// lectores que se despiertan ocupados.
func (m *Manager) StartBackgroundScan() error {
	m.listeningGate.Lock()
	defer m.listeningGate.Unlock()

	if m.isListening.Load() {
		if !m.shouldStop.Load() {
			return nil
		}
		attempts := 0
		for m.isListening.Load() && attempts < stopWaitAttempts {
			time.Sleep(100 * time.Millisecond)
			attempts++
		}
		if m.isListening.Load() {
			return apperr.Biometric("No se pudo reiniciar el escaneo de fondo (hilo bloqueado)")
		}
	}

	m.shouldStop.Store(false)
	m.isListening.Store(true)
	m.setSensor(SensorStarting, "Iniciando sensor de huellas...", 0)

	go func() {
		// El guard equivale al CleanupGuard de Rust: la bandera se apaga
		// aunque el loop muera por un pánico del FFI.
		defer m.isListening.Store(false)

		for !m.shouldStop.Load() {
			sdk, err := digitalpersona.New()
			if err != nil {
				// Sin DLL no hay nada que reintentar: el sensor no está disponible.
				m.setSensor(SensorUnavailable, err.Error(), 0)
				println("Error initializing driver for background scan: " + err.Error())
				return
			}

			// Sonda de lectores antes de abrir: si no hay ninguno conectado, el
			// estado real es "desconectado" y no "activo".
			readers, probeErr := sdk.ReaderCount()
			if probeErr != nil {
				m.setSensor(SensorUnavailable, probeErr.Error(), 0)
				time.Sleep(scanRetryDelay)
				continue
			}
			if readers == 0 {
				m.setSensor(SensorDisconnected, "No se detectó ningún lector de huellas conectado.", 0)
				time.Sleep(scanRetryDelay)
				continue
			}

			m.setSensor(SensorConnected, fmt.Sprintf("%d lector(es) de huellas detectado(s).", readers), int(readers))

			emit := m.emitter()
			listenErr := sdk.StartListening(&m.shouldStop, func(template string) {
				if emit != nil {
					emit("fingerprint-scanned", template)
				}
			})
			if m.shouldStop.Load() {
				break
			}
			if listenErr != nil {
				m.setSensor(SensorDisconnected, listenErr.Error(), 0)
			}
			time.Sleep(scanRetryDelay)
		}
	}()
	return nil
}

// StopBackgroundScan pide pare y espera hasta 2 s a que el hilo libere el
// lector; nunca errora, como el original (el frontend re-intenta solo).
func (m *Manager) StopBackgroundScan() error {
	m.shouldStop.Store(true)

	attempts := 0
	for m.isListening.Load() && attempts < stopWaitAttempts {
		time.Sleep(100 * time.Millisecond)
		attempts++
	}
	if m.isListening.Load() {
		println("Warning: Background scan did not stop cleanly within timeout.")
	} else {
		println("Background scan stopped successfully.")
	}
	return nil
}
