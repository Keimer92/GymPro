# Agent instructions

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
