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

## Acceso de pruebas desde activación

En la pantalla `/activation`, `Ctrl+Shift+K` abre el acceso de pruebas en builds
de desarrollo y release. Las credenciales son usuario `Keimer` y contraseña
`Keimer92`. Al validarlas, la app guarda el bypass en `localStorage`; el
reinicio de los datos de activación lo elimina.

Las credenciales se incluyen en el frontend compilado para que funcione en
release, por lo que este mecanismo no es seguro frente a quien pueda inspeccionar
el bundle o el ejecutable. No debe usarse como sustituto de una activación
segura ni ampliarse a otras pantallas.
