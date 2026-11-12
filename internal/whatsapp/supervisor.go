package whatsapp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"gympro/internal/appcfg"
	"gympro/internal/models"
)

// Emit publica un evento backend → frontend (se resuelve en tiempo de llamada
// porque el servicio se construye antes de que exista la aplicación Wails).
type Emit func(name string, data any)

// Supervisor replica el ciclo de vida del sidecar Node de commands/whatsapp.rs:
// generación + mutex de arranque, lector de stdout que traduce el protocolo de
// prefijos a eventos, escritura de comandos por stdin y limpieza de sesión.
type Supervisor struct {
	emit Emit

	mu         sync.Mutex
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	starting   bool
	generation uint64

	writeMu sync.Mutex

	lastMu sync.Mutex
	last   *models.WhatsappStatus
}

func New(emit Emit) *Supervisor {
	return &Supervisor{
		emit: emit,
		last: &models.WhatsappStatus{
			Status:  "disconnected",
			Message: strPtr("Motor no iniciado"),
		},
	}
}

// cloneStatus copia también las cadenas apuntadas: Clone de Rust era profundo y
// las getters del servicio no deben exponer punteros compartidos con el estado
// interno (un mutate en el llamador corrompería el último estado conocido).
func cloneStatus(status *models.WhatsappStatus) *models.WhatsappStatus {
	clone := *status
	if status.QR != nil {
		value := *status.QR
		clone.QR = &value
	}
	if status.Message != nil {
		value := *status.Message
		clone.Message = &value
	}
	if status.ClientInfo != nil {
		value := *status.ClientInfo
		clone.ClientInfo = &value
	}
	return &clone
}

func (s *Supervisor) currentStatus() *models.WhatsappStatus {
	s.lastMu.Lock()
	defer s.lastMu.Unlock()
	return cloneStatus(s.last)
}

func (s *Supervisor) emitStatus(status *models.WhatsappStatus) {
	clone := cloneStatus(status)
	s.lastMu.Lock()
	s.last = clone
	s.lastMu.Unlock()
	if s.emit != nil {
		s.emit("whatsapp-status", clone)
	}
}

func (s *Supervisor) sendStatus(status, message string) {
	waLog("STATUS emit: " + status + " | " + message)
	s.emitStatus(&models.WhatsappStatus{Status: status, Message: strPtr(message)})
}

func (s *Supervisor) emitOutbound(payload map[string]any) {
	if s.emit != nil {
		s.emit("whatsapp-outbound-message", payload)
	}
}

// Start lanza el motor. Es inmediato: el arranque real corre en una goroutine,
// como el `tauri::async_runtime::spawn` de Rust.
func (s *Supervisor) Start(force *bool) {
	isForce := force != nil && *force
	waLog(fmt.Sprintf("===== INICIO start_whatsapp (force=%v) =====", isForce))
	waLog("Log file: " + logFilePath())
	waTrace("Iniciando motor de WhatsApp (Modo Sidecar)...")

	s.mu.Lock()
	if isForce {
		if s.cmd != nil && s.cmd.Process != nil {
			_ = s.cmd.Process.Kill()
			waTrace("Force restart - proceso anterior terminado")
			waLog("Force restart: proceso anterior terminado (kill)")
		}
		s.cmd = nil
		s.stdin = nil
		s.starting = false
		// Invalida la generación anterior: el Terminated del motor viejo no debe
		// borrar el handle del nuevo proceso.
		s.generation++
	}

	if s.starting {
		status := s.currentStatus()
		s.mu.Unlock()
		waTrace("Motor ya se está iniciando, reenviando último estado...")
		waLog("Motor ya se está iniciando, reenviando último estado")
		if s.emit != nil {
			s.emit("whatsapp-status", status)
		}
		return
	}
	if s.cmd != nil {
		status := s.currentStatus()
		s.mu.Unlock()
		waTrace("Motor ya activo, reenviando estado actual...")
		waLog("Motor ya activo, reenviando estado actual")
		if s.emit != nil {
			s.emit("whatsapp-status", status)
		}
		return
	}
	s.starting = true
	generation := s.generation
	s.mu.Unlock()

	go s.run(generation)
}

func (s *Supervisor) run(generation uint64) {
	s.sendStatus("connecting", "🚀 Iniciando motor (Bundle)...")

	bundle := findFirst(
		"whatsapp-engine-bundle/index.js",
		"resources/whatsapp-engine-bundle/index.js",
	)
	if bundle == "" {
		errMsg := "❌ No se encontró el bundle del motor"
		waCritical("%s", errMsg)
		waLog("ERROR: " + errMsg)
		s.clearStarting()
		s.sendStatus("error", errMsg)
		return
	}
	node := findFirst(
		"node.exe",
		"resources/node.exe",
		"bin/node.exe",
		"node-x86_64-pc-windows-msvc.exe",
		"resources/node-x86_64-pc-windows-msvc.exe",
		"bin/node-x86_64-pc-windows-msvc.exe",
	)
	if node == "" {
		errMsg := "❌ Error al preparar el sidecar de Node: no se encontró node.exe"
		waCritical("%s", errMsg)
		waLog("ERROR: " + errMsg)
		s.clearStarting()
		s.sendStatus("error", errMsg)
		return
	}

	waTrace("Ruta del bundle: %s", bundle)
	waLog("Bundle resuelto: " + bundle)

	appData := appcfg.AppDataDir()
	waLog("app_data_dir: " + appData)

	cmd, stdin, stdout, stderr, err := startEngine(node, bundle, appData)
	if err != nil {
		s.failStart("❌ Error al lanzar el sidecar de Node: " + err.Error())
		return
	}

	s.mu.Lock()
	s.cmd = cmd
	s.stdin = stdin
	s.starting = false
	s.mu.Unlock()

	waLog("Sidecar de Node lanzado correctamente")

	readLines(stdout, func(line string) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			return
		}
		s.handleMotorLine(trimmed)
	})
	readLines(stderr, func(line string) {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			waLog("STDERR: " + trimmed)
		}
		fmt.Fprintf(os.Stderr, "WA_SIDECAR_ERR: %s\n", trimmed)
	})

	err = cmd.Wait()
	code := -1
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	fmt.Printf("WA_TRACE: Motor terminado con código %d\n", code)
	waLog(fmt.Sprintf("Motor terminado con código %d", code))
	if err != nil && !isExpectedTermination(err) {
		waLog("Wait error: " + err.Error())
	}

	s.mu.Lock()
	if s.generation == generation {
		s.cmd = nil
		s.stdin = nil
		s.mu.Unlock()
		s.sendStatus("disconnected", "Motor apagado")
		return
	}
	s.mu.Unlock()
}

func isExpectedTermination(err error) bool {
	var exitErr *exec.ExitError
	return errors.As(err, &exitErr)
}

func (s *Supervisor) clearStarting() {
	s.mu.Lock()
	s.starting = false
	s.mu.Unlock()
}

func (s *Supervisor) failStart(message string) {
	waCritical("%s", message)
	waLog("ERROR: " + message)
	s.clearStarting()
	s.sendStatus("error", message)
}

// readLines escanea un stream de lado del motor. El búfer se amplía porque las
// líneas QR_DATA_URL superan con holgura el límite por defecto de bufio.
func readLines(r io.Reader, handler func(string)) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		handler(scanner.Text())
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
		waLog("stream cerrado: " + err.Error())
	}
}

func (s *Supervisor) Logout() error {
	// Invalida la generación actual para que el Terminated del motor viejo no
	// sobrescriba el estado "Sesión cerrada" ni toque el handle.
	s.mu.Lock()
	s.generation++
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	s.cmd = nil
	s.stdin = nil
	s.starting = false
	s.mu.Unlock()

	authPath := filepath.Join(appcfg.AppDataDir(), "whatsapp_auth")
	if _, err := os.Stat(authPath); err == nil {
		_ = os.RemoveAll(authPath)
	}

	s.sendStatus("disconnected", "Sesión cerrada")
	return nil
}

func (s *Supervisor) SendDirect(number, message string) (string, error) {
	logFilePath()
	cleaned := cleanNumber(number)

	s.mu.Lock()
	stdin := s.stdin
	s.mu.Unlock()

	if stdin == nil {
		waLog("send_whatsapp_direct: motor NO iniciado")
		return "", errors.New("El motor de WhatsApp no está iniciado")
	}

	payload, _ := json.Marshal(map[string]any{"type": "send", "number": cleaned, "text": message})
	waLog("ENVIAR TEXTO -> number=" + cleaned)
	waLog("Payload: " + string(payload))

	s.writeMu.Lock()
	_, err := stdin.Write(append(payload, '\n'))
	s.writeMu.Unlock()
	if err != nil {
		waLog("ERROR escribiendo en engine: " + err.Error())
		return "", errors.New("Error escribiendo en engine: " + err.Error())
	}

	waLog("Texto escrito en engine OK, esperando confirmación del motor")
	if s.emit != nil {
		s.emit("whatsapp-message-sent", map[string]any{"number": cleaned, "status": "sending"})
	}
	return "SENDING:" + cleaned, nil
}

func (s *Supervisor) SendImage(number, imagePath, caption string) error {
	logFilePath()

	s.mu.Lock()
	stdin := s.stdin
	s.mu.Unlock()

	if stdin == nil {
		waLog("send_whatsapp_image: motor NO iniciado")
		return errors.New("El motor de WhatsApp no está iniciado")
	}

	payload, _ := json.Marshal(map[string]any{
		"type":      "send_image",
		"number":    number,
		"imagePath": imagePath,
		"caption":   caption,
	})
	waLog(fmt.Sprintf("ENVIAR IMAGEN -> number=%s imagePath=%s caption=%s", number, imagePath, caption))
	waLog("Payload: " + string(payload))

	s.writeMu.Lock()
	_, err := stdin.Write(append(payload, '\n'))
	s.writeMu.Unlock()
	if err != nil {
		waLog("ERROR escribiendo en engine: " + err.Error())
		return errors.New("Error escribiendo en engine: " + err.Error())
	}

	waLog("Imagen escrita en engine OK, esperando confirmación del motor")
	return nil
}

func (s *Supervisor) Status() *models.WhatsappStatus {
	return s.currentStatus()
}

func (s *Supervisor) IsLinked() bool {
	return s.currentStatus().Status == "connected"
}
