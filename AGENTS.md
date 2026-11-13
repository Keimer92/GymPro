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

## WhatsApp engine source of truth

The canonical WhatsApp engine is maintained at `D:\Mis Proyectos\Core Station\Whatsapp`.
Make all engine behavior and protocol changes there first. Do not edit the generated
bundle in this repository by hand.

After changing the canonical engine, run `node bundle.mjs --asset` from that source
directory, then copy the complete `out\whatsapp-engine-bundle\` output into
`D:\Mis Proyectos\Go + Wails v3\GymPro\resources\whatsapp-engine-bundle\`.
Keep Go integration and lifecycle changes in this repository, and validate both
the source engine and the rebuilt app bundle. Windows release builds copy
`resources\node.exe` and that bundle beside `bin\gympro.exe`; the installer
uses the NSIS package path to include both under `resources\`.

## Cloudflare D1 worker source of truth

The canonical Cloudflare D1 sync Worker is maintained at
`D:\Mis Proyectos\Core Station\Cloudflare D1`. Make all Worker behavior, the
`/ws` realtime channel, D1 schema, and sync-protocol changes there first. Do not
edit the deployed Worker or its bundle from this repository by hand.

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
