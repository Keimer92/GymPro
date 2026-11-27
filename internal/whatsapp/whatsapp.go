// Package whatsapp adapta el supervisor compartido del kit de WhatsApp
// (Kit-Whatsapp/go/whatsapp) a GymPro. Toda la lógica vive en el módulo; aquí
// solo se aportan el nombre, la versión, el perfil y la carpeta de datos.
package whatsapp

import (
	"os"
	"sync"

	shared "github.com/Keimer92/Compass-Go/Kit-Whatsapp/go/whatsapp"

	"gympro/internal/appcfg"
)

// AppVersion la fija main.go con la versión del build.
var AppVersion = "dev"

type (
	// Emit publica eventos backend → frontend.
	Emit = shared.Emit
	// Supervisor es el ciclo de vida del motor.
	Supervisor = shared.Supervisor
	// Status es el estado que consume el frontend.
	Status = shared.Status
)

var configureOnce sync.Once

// configure fija la configuración de GymPro una sola vez. main.go asigna
// AppVersion antes de la primera llamada.
func configure() {
	configureOnce.Do(func() {
		shared.Configure(shared.Options{
			AppName:    "GymPro",
			AppVersion: AppVersion,
			Profile:    os.Getenv("GYMPRO_PROFILE"),
			DataDir:    appcfg.AppDataDir(),
		})
	})
}

// New construye el supervisor con la configuración de GymPro.
func New(emit Emit) *Supervisor {
	configure()
	return shared.New(emit)
}

// InitDiagnostics abre el log de diagnóstico (Escritorio → AppData).
func InitDiagnostics() {
	configure()
	shared.InitDiagnostics()
}

// DiagHeader deja una cabecera con el entorno al abrir una sesión.
func DiagHeader(lines ...string) {
	configure()
	shared.DiagHeader(lines...)
}

// DiagFromFrontend registra un mensaje del frontend en el log de diagnóstico.
func DiagFromFrontend(msg string) {
	configure()
	shared.DiagFromFrontend(msg)
}
