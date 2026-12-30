# Agent instructions

## Language and product interface

- Keep this file and its instructions in English.
- Keep all user-facing GymPro interface copy in Spanish.
- Use a restrained macOS-inspired visual language: system typography, clear
  hierarchy, neutral layered surfaces, fine separators, and purposeful accents.
- GymPro remains a Windows desktop application. Preserve native Windows window
  controls; do not draw or imitate macOS title-bar controls.
- Preserve existing workflows, permissions, data, and integrations when
  changing the interface.

## Do not build the binary

- Never compile or package GymPro on your own: no `go build`, `wails3 build`,
  `wails3 package`, `task`, NSIS, or any command that produces
  `bin/GymPro.exe`, the installer, or a release artifact.
- Type-checking, tests, `go vet`, `npm run check`, and `npm run build` (the
  frontend bundle only) are allowed; they do not produce the application
  binary.
- Building is the user's decision. Wait for an explicit request ("compila",
  "reconstruye el release", "genera el instalador") before producing any
  binary or overwriting files under `bin/`.
- When a change is ready, report it and tell the user it needs a rebuild
  instead of building it yourself.

## WhatsApp engine source of truth

The canonical WhatsApp engine lives **inside Compass Go** as the Go module
`github.com/Keimer92/Compass-Go/Kit-Whatsapp/go/whatsapp` (folder
`Compass Go UX/Kit-Whatsapp/go/whatsapp`). It is a native engine built on
`go.mau.fi/whatsmeow` and speaks the same line protocol as the old Node engine
(JSON commands on stdin; `STATUS:`/`QR:`/`SENT_CONFIRM:` on stdout). Make all
engine behavior and protocol changes there first.

**GymPro links the engine into its own binary.** `go.work` maps the module to
the local kit, so `go build` (and Compass's build/release flow) compiles the
engine inside `GymPro.exe`. There is **no Node runtime, no `node.exe` and no
`whatsapp-engine-bundle`** to stage: `stageWhatsappEngine` is a no-op for Go
projects. `internal/whatsapp` is only a thin shim that calls `Configure` and
`New` from the shared module.

**Session storage.** The engine keeps the session in
`whatsapp_auth/whatsmeow.db` (pure-Go SQLite). The old Baileys session is not
migratable: on the first run after switching to the native engine the user must
scan the QR once.

**No fallback.** There is no Node engine any more: the native engine is the only
one, and it is compiled into `GymPro.exe`.

**Versioning y CI.** `go.mod` declara `replace` hacia `third_party/kit-d1/syncengine`
y `third_party/kit-whatsapp/whatsapp`, copias versionadas de los kits de
Compass Go. Así GitHub Actions compila sin `go.work` ni acceso al repo privado
de Compass Go. En local, `go.work` (no versionado) sigue apuntando a los kits
vivos de Compass Go y tiene prioridad. Al cambiar un kit, recopiar su carpeta
en `third_party/` y ejecutar `GOWORK=off go mod tidy`.

## Cloudflare D1 worker source of truth

The canonical Cloudflare D1 sync Worker is maintained in the Kit D1 checkout,
now inside Compass at `D:\Mis Proyectos\Go + Wails v3\Compass Go UX\kit-d1`
(worker/instances/gympro). Make all Worker behavior, the `/ws` realtime channel,
D1 schema, and sync-protocol changes there first. Do not edit the deployed
Worker or its bundle from this repository by hand.

After changing the canonical Worker, deploy it from that source directory
following its own workflow, then validate both the source Worker and the rebuilt
app (Go sync client + frontend realtime listeners) end to end. Keep Go
integration and lifecycle changes (sync client, realtime watcher, settings
sync) in this repository.

**Default connection is embedded at build time.** The root `Taskfile.yml` loads
the repository `.env` via `dotenv`; the release `BUILD_FLAGS` in
`build/linux/Taskfile.yml` and `build/windows/Taskfile.yml` inject
`main.DefaultD1WorkerURL` and `main.DefaultD1SyncKey` with `-ldflags`.
`SeedConnectionFromEnv` uses those defaults on first run (only when
`d1_config` is empty), so a fresh install connects and pulls automatically
without a `.env` next to the executable. Environment variables still win over
the embedded defaults. Keep the `.env` out of version control.

## Activation (Compass Go Activator)

GymPro is activated offline with Ed25519 tokens issued by the central
Activator in Compass Go (Menus → Activador, product `gympro`, domain
`GYMPRO-ACTIVATION-V1`, legacy base key `KEIMER-LABS-210792`). The private
seed lives only in Compass Go (`activator/keys/gympro.key`); this repository
embeds only the public key in `internal/license/license.go`
(`activatorPublicKeyHex`) and verifies the token in `VerifyLicense`
(`<domain>\x00<hwid>` signed, packaged as `base64url_nopad(sig || hwid)`).

`RequireActivation.svelte` gates the app (wrapping both `LoginGate` and
`AppShell`) and redirects to `/activation` when the stored `license_key` is
missing or does not verify. `import.meta.env.MODE === 'development'` skips the
gate so the dev server can run without a token; release builds always verify.
The old `Ctrl+Shift+K` development bypass, its hardcoded credentials and the
`GYMPRO_DEV_ACTIVATION_KEY` dev license were removed — do not reintroduce a
client-side bypass; generate a real token from Compass Go instead.
`DataManagement.svelte` resets activation by deleting `license_key` and
`hwid_check` from `localStorage` and navigating to `/activation`.

### Online activation flow (Cloudflare Worker + Compass Go)

The app does not require the user to receive a key by hand. On `/activation`,
`AutoActivation.svelte` calls `LicenseService.SyncActivation()`
(`internal/services/license.go` → `internal/license/activation.go`), which
POSTs `{product:"gympro", hwid, appVersion, machineName}` to
`<activationURL>/v1/activate` and interprets the response:

- `pending`: the device is registered; the screen shows "Esperando aprobación"
  and polls every 5 seconds until Compass Go approves it.
- `approved`: the returned Ed25519 token is verified locally with the embedded
  public key, saved to `localStorage.license_key`, and the app enters `/login`.
- `revoked`: shows the revoked state; a manual token fallback remains available
  behind a toggle.

`RequireActivation.svelte` still verifies the stored token offline first, then
checks the Worker in the background: if the device was revoked it clears
`license_key` and redirects to `/activation`; if offline, the stored token
remains valid. The activation URL is embedded at build time with
`-X main.DefaultActivationURL={{.GYMPRO_ACTIVATION_URL}}` (Windows, Linux and
macOS Taskfiles); `GYMPRO_ACTIVATION_URL` in the environment or `.env` overrides
it. The Worker and D1 schema live in Compass Go at
`Kit-D1/worker/instances/activations/` (standalone Kit D1 instance); the
administrator approves/revokes devices in Compass Go → Activador →
Dispositivos, which signs the token locally and publishes it to the Worker. The
frontend calls `SyncActivation` through `Call.ByName('gympro.LicenseService.SyncActivation')`
in `frontend/src/lib/activation.ts` so it does not depend on regenerated
bindings.

## Versioning and automatic updates

GymPro updates itself with a signed-digest **Inno Setup 7** installer. The app
checks a manifest on every launch and, when a newer version is published,
offers to download and install it silently. Every Windows release builds three
Inno Setup 7 installers: **x64**, **x86 (32 bits)** and **ARM64**.

### Version source of truth

- The binary version is `main.Version` (`main.go`). Release builds inject it
  from `APP_VERSION` in `build/windows/Taskfile.yml` with
  `-ldflags "-X main.Version=..."`. The value in `main.go` is only the
  development default.
- `ProductVersion` and `file_version` in `build/windows/info.json` must match
  `APP_VERSION`; they feed the installer and Windows file metadata.
- The version exposed in Settings → Info comes from the running binary
  (`UpdateService.Info()`), never from a hardcoded string.

### Update check flow

- `UpdateService.Check()` (`internal/services/update.go`) fetches a JSON
  manifest at `GYMPRO_UPDATE_URL` (`.env` override), defaulting to the GitHub
  release API `https://api.github.com/repos/Keimer92/GymPro/releases/latest`
  (published by Compass Go's CI workflow). Both that GitHub shape
  (`tag_name`/`body`/`assets[]`, preferring the NSIS `installer.exe` and using
  the asset `digest` as sha256 when present) and the flat Worker manifest
  below are accepted. For non-GitHub hosts the request includes
  `?version=<current>&platform=windows`; the endpoint returns `200` with the
  manifest, `204` when there is nothing new, or `404` when no manifest is
  published (treated as an error, not as "up to date").
- Flat Worker manifest shape:

```json
{
  "version": "1.2.0",
  "notes": "Release notes shown in the update dialog.",
  "url": "https://.../GymPro-1.2.0-Setup.exe",
  "sha256": "<sha256 of the installer>",
  "mandatory": false
}
```

- The frontend (`lib/update-store.svelte.ts` +
  `components/managers/UpdateManager.svelte`) checks 2.5 s after launch, shows
  a neutral modal with notes and progress, and exposes a manual "Buscar
  actualizaciones" action in Settings → Info.
- `DownloadAndInstall()` downloads to `%TEMP%\gympro-update`, verifies the
  SHA-256 digest when present, launches an elevated PowerShell
  (`ShellExecute "runas"`, UAC only when installed under Program Files) that
  waits for this process to exit and then runs the Inno Setup 7 installer with
  `/VERYSILENT /SUPPRESSMSGBOXES /CLOSEAPPLICATIONS /FORCECLOSEAPPLICATIONS
  /NORESTART` (Inno cannot overwrite a running `.exe`), then quits the app so
  the installer can replace `GymPro.exe` and `resources\`.
- **Android**: `normalizeGitHubManifest` picks the release `.apk` (universal
  preferred, then arm64) and `DownloadAndInstall()` returns `"background"`
  after calling `application.Android.StartForegroundService` with an
  `updateUrl` payload. `WailsBridge.startForegroundService` detects that key
  and starts `UpdateDownloadService` (foreground service with progress
  notification and Cancelar action); on completion `UpdateInstallHelper`
  verifies the sha256, installs via `PackageInstaller`/classic installer and
  relaunches with `PackageReplacedReceiver`. The UI shows a "descarga en
  segundo plano" message instead of the desktop progress bar. Same signing
  and permission rules as School Tracker/ELA.
- Installer source: `build/windows/inno/installer.iss` (AppId fixed, admin
  install in `{autopf}\GymPro`, WebView2 bootstrapper if missing). The
  Taskfile task `package` defaults to `FORMAT=inno`; NSIS/MSIX remain only as
  legacy `FORMAT` options.

### Publishing a release

1. Bump the version with Compass Go's Version card (it updates `main.go`
   `var Version`, `APP_VERSION` in `build/windows/Taskfile.yml` and
   `build/linux/Taskfile.yml`, `build/windows/info.json`,
   `build/windows/nsis/project.nsi`, `build/config.yml`, Gradle and nfpm).
2. Release from Compass Go with **Build in GitHub Actions**: the workflow
   compiles the Windows installers (plus the raw `.exe`), Linux binary and
   Android APK and publishes them to the GitHub release. Add the keys from
   `.env.example` (`GYMPRO_D1_WORKER_URL`, `GYMPRO_D1_SYNC_KEY`,
   `GYMPRO_ACTIVATION_URL`), `frontend/.env.example`
   (`VITE_GOOGLE_CLIENT_ID`, `VITE_GOOGLE_CLIENT_SECRET`) and the
   `ANDROID_KEYSTORE_*` values as GitHub Actions secrets so the workflow can
   rebuild `.env`/`frontend/.env` and sign the APK; Compass Go's
   "Secretos de GitHub Actions" screen generates them from the local `.env`
   and keystore.
3. Local alternative: build and package the installer (`wails3 package`),
   which produces `bin\GymPro-amd64-installer.exe` including `bin\resources\`.
   Compute its SHA-256 and publish it with the canonical helper
   (`node scripts/publish-update.mjs --dir worker/instances/gympro
   --manifest update.json --file <installer>`), which writes the
   `updates/latest` key on the Worker.
4. The Worker route lives in the canonical Worker
   (`D:\Mis Proyectos\Go + Wails v3\Compass Go UX\kit-d1`,
   `worker/template/src/releases.ts`, deployed as `gympro-d1-sync`). Keep route/protocol changes there first,
   deploy from that source directory, then validate the app check against the
   deployed route.

Always publish the `sha256` and sign the installer with a code-signing
certificate so Windows SmartScreen does not block the silent update.


## Firma y actualización Android (regla obligatoria)

- **Nunca publicar un APK firmado en debug.** El release debe firmarse con la
  misma keystore release que las versiones ya instaladas; si cambia la firma,
  Android rechaza la actualización con «app not installed». Flutter escribe
  `android/key.properties` y su copia `android/app/key.properties`; Wails usa
  `ANDROID_KEYSTORE_FILE`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS` y
  `ANDROID_KEY_PASSWORD`, y solo usa `signingConfigs.debug` si no hay keystore.
- **Verificación automática.** El workflow de release (`.github/workflows/compass-release.yml`,
  plantilla `internal/tasks/ci_workflow.go` en Compass Go) y los scripts
  locales de release deben ejecutar `apksigner verify --print-certs` sobre cada
  `dist/*.apk` y fallar si aparece `CN=Android Debug` con
  `ANDROID_KEYSTORE_BASE64` configurado. Los cuatro secretos
  `ANDROID_KEYSTORE_*` deben estar en GitHub Actions.
- **Actualizador Android.** La descarga corre en un servicio en primer plano
  con notificación de progreso (y botón Cancelar) y al terminar instala el APK
  automáticamente; el servicio reutiliza un APK ya descargado si coincide el
  `sha256`. Si falta el permiso «Instalar apps desconocidas», deja una
  notificación que abre la app/Ajustes y en `onResume`, una vez concedido, el
  instalador se lanza solo sin volver a descargar.

<!-- compass-go:begin -->
## Compass Go (herramienta del entorno)

Los builds, releases y tareas de desarrollo de este proyecto se lanzan
con Compass Go. Si algo falla en un build o en una tarea, revisa el codigo
de Compass **antes** de culpar a este proyecto.

- Raíz de Compass: `/mnt/coding/Mis Proyectos/GymPro` (variable `COMPASS_HOME`).
- Documentación completa y mapa de código: `/mnt/coding/Mis Proyectos/GymPro/AGENTS.md`.
- Entrypoint GUI: `/mnt/coding/Mis Proyectos/GymPro/cmd/compass-web/main.go`.
- Puente Go/UI: `/mnt/coding/Mis Proyectos/GymPro/internal/webui`.
- Tareas por plataforma: `/mnt/coding/Mis Proyectos/GymPro/internal/tasks`.

**Empaquetado Wails v3 en Linux (fallo conocido):**
- `build/linux/Taskfile.yml` debe entrecomillar `"{{.ROOT_DIR}}"` en `-out`, `-builddir`,
  `-outputdir`, `mkdir -p`, etc. Si la ruta del proyecto tiene espacios (p. ej.
  `Mis Proyectos`), `wails3 tool package` recibe argumentos partidos y sale con
  codigo 0 sin generar el `.deb`/`.rpm`/`.AppImage`.
- `build/linux/nfpm/nfpm.yaml` no debe referenciar `*.exe` (ni en `name`, ni en
  `contents.src`/`dst`, ni en el `.desktop`): el binario Linux es `bin/<APP_NAME>`.
  Compass Go repara ambos automaticamente antes de empaquetar
  (`ensureWailsLinuxPackaging` en `internal/tasks/wails_linux_fix.go`).

**Reglas universales de identidad y carpetas de la app:**
- Identificador de la app: `com.keimerlabs.<nombre-de-la-app>`
  (p. ej. `com.keimerlabs.gympro`).
- Las carpetas de datos, base de datos, logs e instalacion usan el **nombre
  visible de la app** (p. ej. `GymPro`, `ELA Academy`), nunca el identificador
  inverso (`com.keimerlabs.gympro`) ni un slug. Si existen instalaciones
  previas con el identificador como carpeta, migrar sus datos automaticamente
  a la carpeta con el nombre de la app.
- En Windows el instalador instala en `C:\Program Files\<App>` (sin carpeta
  de compania) y en modo usuario en `%LOCALAPPDATA%\Programs\<App>`. Los
  datos van a `%APPDATA%\<App>` y `%LOCALAPPDATA%\<App>`. En Wails, corregir
  `build/windows/nsis/project.nsi` para no incluir `${INFO_COMPANYNAME}` en
  `InstallDir`.

Este bloque lo gestiona Compass; editalo solo dentro de los marcadores.
<!-- compass-go:end -->
