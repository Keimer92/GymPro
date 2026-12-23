package main

import (
	"embed"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"

	"gympro/internal/appcfg"
	"gympro/internal/db"
	"gympro/internal/license"
	"gympro/internal/services"
	"gympro/internal/whatsapp"
)

//go:embed all:frontend/dist
var assets embed.FS

// Version es la versión publicada de GymPro. En release se inyecta con
// -ldflags "-X main.Version=1.2.0"; el valor por defecto sólo aplica en
// desarrollo.
var Version = "1.2.5"

// Conexión D1 por defecto, inyectada en release desde el .env del repo con
// -ldflags "-X main.DefaultD1WorkerURL=... -X main.DefaultD1SyncKey=..."
// (build/linux/Taskfile.yml y build/windows/Taskfile.yml). Así una instalación
// nueva queda conectada a la nube sin depender de un .env junto al ejecutable.
var (
	DefaultD1WorkerURL = ""
	DefaultD1SyncKey   = ""
)

// Worker de activaciones (Cloudflare) inyectado en release con
// -ldflags "-X main.DefaultActivationURL=https://...". GYMPRO_ACTIVATION_URL
// en el entorno o .env tiene prioridad sobre el valor compilado.
var DefaultActivationURL = ""

func setupLogging() {
	dir := appcfg.LogsDir()
	if err := os.MkdirAll(dir, 0o755); err == nil {
		if f, err := os.OpenFile(filepath.Join(dir, "app.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
			log.SetOutput(io.MultiWriter(f, os.Stdout))
			slog.SetDefault(slog.New(slog.NewTextHandler(io.MultiWriter(f, os.Stdout), nil)))
		}
	}
}

// windowsOptions fija la carpeta de datos del WebView2 y, sólo cuando
// GYMPRO_CDP está definido, abre un puerto de inspección para verificar la UI
// contra el bridge real. Sin la variable no se añade ningún argumento de navegador.
func windowsOptions() application.WindowsOptions {
	// Por defecto Wails usa %APPDATA%\<nombre del exe>; eso ata el localStorage
	// (license_key y ajustes) al binario y a la carpeta de build.
	opts := application.WindowsOptions{
		WebviewUserDataPath: webviewDataDir(),
	}
	port := os.Getenv("GYMPRO_CDP")
	for _, r := range port {
		if r < '0' || r > '9' {
			return opts
		}
	}
	if port == "" {
		return opts
	}
	opts.AdditionalBrowserArgs = []string{"--remote-debugging-port=" + port}
	return opts
}

func webviewDataDir() string {
	dir := filepath.Join(appcfg.AppDataDir(), "webview")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ""
	}
	return dir
}

func main() {
	setupLogging()
	// El log de diagnóstico de WhatsApp (Escritorio) indica qué build lo generó.
	whatsapp.AppVersion = Version

	// Antes de abrir la BD: un .env junto al ejecutable (o en la carpeta de
	// datos) puede fijar GYMPRO_PROFILE y las credenciales de la nube.
	if path := appcfg.LoadDotEnv(); path != "" {
		log.Println("✅ .env cargado:", path)
	}

	// Log de diagnóstico de WhatsApp en el Escritorio: se crea al abrir la app,
	// no cuando arranca el motor, para que exista aunque el motor falle.
	whatsapp.InitDiagnostics()

	// Activaciones: el Worker se fija por ldflags, .env o variable de entorno.
	activationURL := DefaultActivationURL
	if v := strings.TrimSpace(os.Getenv("GYMPRO_ACTIVATION_URL")); v != "" {
		activationURL = v
	}
	license.ConfigureActivation(activationURL, "gympro", Version)

	database, err := db.Open()
	if err != nil {
		log.Fatalf("failed to open DB: %v", err)
	}
	if err := db.InitDB(database); err != nil {
		log.Fatalf("failed to init DB: %v", err)
	}
	if err := services.SeedConnectionFromEnv(database, DefaultD1WorkerURL, DefaultD1SyncKey); err != nil {
		log.Printf("⚠️ no se pudo aplicar la conexión D1 del .env: %v", err)
	}
	log.Println("✅ Base de datos lista:", appcfg.DBPath())

	// Primera apertura de la versión instalada: deja GymPro arrancando con
	// Windows. Después manda el toggle de Configuración → Datos.
	if err := services.NewAutoStartService().EnsureDefault(); err != nil {
		log.Printf("⚠️ No se pudo registrar el arranque automático: %v", err)
	}

	core := NewCoreService(database)

	// El servicio de actualizaciones necesita la app para cerrarla cuando el
	// instalador va a reemplazar el ejecutable, y la app necesita los servicios
	// para construirse: el cierre se resuelve con un puntero diferido.
	var app *application.App
	app = application.New(application.Options{
		Name:        "GymPro",
		Description: "Gestión de gimnasio",
		Services: append(
			[]application.Service{application.NewService(core)},
			apiServices(database, emitEvent, Version, func() {
				if app != nil {
					app.Quit()
				}
			})...,
		),
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Windows: windowsOptions(),
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:      "GymPro",
		Width:      1200,
		Height:     800,
		StartState: application.WindowStateMaximised,
		URL:        "/",
	})

	// Limpieza automática: los clientes con 4 meses o más sin un pago vigente
	// se borran de la base junto con sus pagos y asistencias. Corre en segundo
	// plano unos segundos después de abrir, para no retrasar el arranque ni
	// escribir en la base mientras la UI está cargando.
	go func() {
		time.Sleep(4 * time.Second)
		removed, err := services.NewMemberService(database).DeleteInactiveMembers(4)
		if err != nil {
			log.Printf("⚠️ Limpieza de clientes inactivos: %v", err)
			return
		}
		if removed == 0 {
			return
		}
		log.Printf("🧹 Limpieza automática: %d clientes sin pago en 4 meses eliminados", removed)
		emitEvent("maintenance-cleanup", map[string]any{"members": removed})
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
