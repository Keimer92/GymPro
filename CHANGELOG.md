# 📓 Changelog

Todos los cambios notables de **GymPro** se documentan en este archivo.

El formato sigue [Keep a Changelog](https://keepachangelog.com/es/1.1.0/) y el
versionado [SemVer](https://semver.org/lang/es/).

## [1.2.5] - 2026-12-16

### 🔧 Maintenance
- Updated the Windows NSIS installer project (`build/windows/nsis/project.nsi`).
- Updated `AGENTS.md` repository instructions.
- Updated the frontend dependency lockfile (`frontend/package-lock.json`).
- Updated local application databases and WhatsApp engine state files (`com.keimer.gympro/gympro.db`, `com.keimer.gympro/whatsapp_auth/whatsmeow.db`, `com.keimer.gympro/.whatsapp-engine.lock`, and 5 additional repository files).

## [1.2.4] - 2026-12-16

_No commits since the previous version._

## [1.2.3] - 2026-12-16

_No commits since the previous version._

## [1.2.2] - 2026-12-16

_No commits since the previous version._

## [1.2.1] - 2026-12-16

_Sin commits desde la version anterior._

## [1.2.0] - 2026-12-16

### ✨ Añadido
- quitar backdrop del sidebar y simplificar el layout

### ♻️ Cambiado
- mover ExpandableSearch de overlay a flujo inline flex
- hacer visible la barra lateral y añadir gráficos de dashboard

### 📝 Documentación
- actualizar instrucciones de salto a desarrollo y .gitignore
- actualizar documentación del motor WhatsApp nativo (sin escape hatch de Node, motor enlazado en el exe)
- reemplazar boilerplate Wails3 con visión general del proyecto GymPro

### 📦 Compilación
- actualizar package-lock.json del frontend

### 🔧 Mantenimiento
- actualizar archivos WAL y base de datos WhatsApp SQLite
