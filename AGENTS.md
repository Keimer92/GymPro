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

## Activación para desarrollo y pruebas

En modo desarrollo, `Ctrl+Shift+K` abre el acceso de pruebas desde la pantalla
de activación. Las credenciales locales son usuario `Keimer` y contraseña
`Keimer92`; se configuran en `frontend\.env.development.local`, archivo ignorado
por Git. Al validar, la app guarda el bypass de prueba en `localStorage`.

Este flujo solo se habilita con Vite en modo `development` y con
`VITE_GYMPRO_DEV_ACTIVATION_TEST=true`. El build de producción no carga esas
credenciales ni acepta el indicador de bypass; no trasladar esta lógica a un
release. El reinicio de los datos de activación también elimina el bypass local.
