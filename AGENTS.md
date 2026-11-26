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
  `bin/gympro.exe`, the installer, or a release artifact.
- Type-checking, tests, `go vet`, `npm run check`, and `npm run build` (the
  frontend bundle only) are allowed; they do not produce the application
  binary.
- Building is the user's decision. Wait for an explicit request ("compila",
  "reconstruye el release", "genera el instalador") before producing any
  binary or overwriting files under `bin/`.
- When a change is ready, report it and tell the user it needs a rebuild
  instead of building it yourself.

## WhatsApp engine source of truth

The canonical WhatsApp engine now lives **inside Compass Go** at
`D:\Mis Proyectos\Rust\Compass Go\corekit\whatsapp`. Make all engine behavior
and protocol changes there first; it ships with `compass-go.exe` because
`install.bat` / `dist.bat` copy `corekit/` next to the binary. Do not edit the
generated bundle by hand.

After changing the engine, run `node bundle.mjs` from that source directory. The
bundle is produced at `corekit/whatsapp/whatsapp-engine-bundle/` (next to
`node.exe`); `bundle.mjs` outputs it at the engine root, not under `out/`.

**GymPro keeps no local `resources/` copy of the engine.** Compass stages the
runtime automatically: GymPro's root contains the `use-whatsapp-engine` marker,
so the Compass build/release flow (`stageWhatsappEngine`) copies `node.exe` +
`whatsapp-engine-bundle` from the canonical engine into `bin\resources\` next to
`bin\gympro.exe`. Do not copy the bundle by hand and do not keep a
`resources\whatsapp-engine-bundle` in this repository. The NSIS installer
packages `bin\`, which already includes `bin\resources\`. Keep Go integration
and lifecycle changes in this repository, and validate both the source engine
and the rebuilt app bundle.

**Debug mode (`wails3 dev`) reuses the canonical engine directly — no copy.**
`wails3 dev` builds with `wails3 build DEV=true` and does not go through
Compass's staging, so `bin\resources\` is empty. To avoid copying the engine
into GymPro, `internal/whatsapp/engineFile` honors the env var
`COMPASS_WHATSAPP_ENGINE` (the same one Compass Go uses in
`internal/tasks/whatsapp_engine.go`): when set, it resolves `node.exe` and
`whatsapp-engine-bundle/index.js` straight from that directory. Point it at the
canonical engine, e.g. `D:\Mis Proyectos\Rust\Compass Go\corekit\whatsapp`.
Prerequisite: the bundle must exist in the canonical engine. If it is missing,
GymPro lo genera solo en debug: `internal/whatsapp/ensureCanonicalBundle`
ejecuta `node bundle.mjs` (con el `node.exe` del propio engine canónico, sin
requerir node en el PATH) la primera vez que arranca el motor. Por tanto no hace
falta correr `node bundle.mjs` a mano; basta con que exista `node.exe` en el
engine canónico. Una vez generado, los arranques siguientes lo reutilizan.

## Cloudflare D1 worker source of truth

The canonical Cloudflare D1 sync Worker is maintained in the Kit D1 checkout,
now inside Compass at `D:\Mis Proyectos\Go + Wails v3\Compass Go UX\Kit D1`
(worker/instances/gympro). Make all Worker behavior, the `/ws` realtime channel,
D1 schema, and sync-protocol changes there first. Do not edit the deployed
Worker or its bundle from this repository by hand.

After changing the canonical Worker, deploy it from that source directory
following its own workflow, then validate both the source Worker and the rebuilt
app (Go sync client + frontend realtime listeners) end to end. Keep Go
integration and lifecycle changes (sync client, realtime watcher, settings
sync) in this repository.

## Activation development bypass

On `/activation`, `Ctrl+Shift+K` opens the development access dialog in both
development and release builds. The credentials are username `Keimer` and
password `Keimer92`. When accepted, the app stores the bypass in `localStorage`;
resetting activation data removes it.

The credentials are included in the compiled frontend so the bypass works in
release builds. This mechanism is not secure against anyone who can inspect the
bundle or executable. Do not use it as a substitute for secure activation or
extend it to other screens.

## Versioning and automatic updates

GymPro updates itself with a signed-digest NSIS installer. The app checks a
manifest on every launch and, when a newer version is published, offers to
download and install it silently.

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
  manifest at `GYMPRO_UPDATE_URL` (`.env` override), defaulting to
  `https://gympro-d1-sync.pedroluisnfc.workers.dev/updates/latest`.
- Requests include `?version=<current>&platform=windows`. The endpoint returns
  `200` with the manifest, `204` when there is nothing new, or `404` when no
  manifest is published (treated as an error, not as "up to date").
- Manifest shape:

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
  SHA-256 digest when present, launches the installer with `ShellExecute
  "runas" /S` (UAC only when installed under Program Files), then quits the app
  so the installer can replace `gympro.exe` and `resources\`.

### Publishing a release

1. Bump `APP_VERSION` in `build/windows/Taskfile.yml` and `ProductVersion` /
   `file_version` in `build/windows/info.json`.
2. Build and package the installer (`wails3 package`), which produces
   `bin\gympro-amd64-installer.exe` including `bin\resources\` (Node runtime and
   WhatsApp engine bundle, staged there by Compass from the canonical engine).
3. Compute the SHA-256 of the installer and publish it with the canonical
   helper (`node scripts/publish-update.mjs --dir worker/instances/gympro
   --manifest update.json --file <installer>`). It uploads the artifact to the
   `RELEASES` KV, fills `url`/`sha256`, and writes the `updates/latest` key.
4. The route is served by the canonical Worker
   (`D:\Mis Proyectos\Go + Wails v3\Compass Go UX\Kit D1`,
   `worker/template/src/releases.ts`, deployed as `gympro-d1-sync`). Keep route/protocol changes there first,
   deploy from that source directory, then validate the app check against the
   deployed route.

Always publish the `sha256` and sign the installer with a code-signing
certificate so Windows SmartScreen does not block the silent update.

