<div align="center">

<img src="frontend/public/logo.png" alt="GymPro" width="250" />

# GymPro

**Todo el gimnasio en una sola ventana.**

Socios · Membresías · Pagos · Asistencia · Ventas · Inventario · Informes

[![Wails](https://img.shields.io/badge/Wails-v3-DF0000)](https://v3.wails.io/)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Svelte](https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white)](https://svelte.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![SQLite](https://img.shields.io/badge/SQLite-local-003B57?logo=sqlite&logoColor=white)](https://sqlite.org/)
[![Cloudflare D1](https://img.shields.io/badge/Cloudflare-D1-F38020?logo=cloudflare&logoColor=white)](https://developers.cloudflare.com/d1/)
[![Windows](https://img.shields.io/badge/Windows-10%2B-0078D6?logo=windows&logoColor=white)](#)

</div>

---

> **GymPro** es la aplicación de escritorio con la que la recepción y la
> administración de un gimnasio llevan el día a día: dar de alta socios,
> cobrar membresías, controlar la entrada, vender en mostrador, cuadrar el
> inventario y sacar los números del mes. Funciona **sin conexión** y
> sincroniza con la nube cuando la hay.

## Por qué está hecho así

- **Local primero.** Todo vive en un SQLite en el equipo: si se cae internet,
  el gimnasio sigue cobrando y registrando entradas.
- **Una sola app.** Recepción, caja, almacén y gerencia comparten los mismos
  datos, sin exportar e importar planillas entre áreas.
- **Hardware de mostrador.** Lector de huellas e impresora térmica de tickets
  integrados en el mismo flujo de cobro, y vinculación de WhatsApp por QR.
- **Avisos por WhatsApp.** Recibos y recordatorios de vencimiento salen solos,
  desde el mismo equipo, sin abrir el navegador.

## Módulos

| Módulo | Qué resuelve |
|---|---|
| **Panel** | Resumen del día: ingresos, socios activos, vencimientos próximos y accesos recientes. |
| **Socios** | Ficha con contacto, huella y estado; altas individuales o masivas, bajas y depuración de inactivos. |
| **Pagos** | Cobro de membresías por plan, renovaciones, historial por socio y fecha de vencimiento. |
| **Asistencia** | Entrada por huella digital o búsqueda manual, con registro por fecha. |
| **Ventas** | Punto de venta de productos, con ticket y control de stock en el mismo movimiento. |
| **Inventario** | Productos, categorías, precios y existencias. |
| **Informes** | Ingresos, ventas y asistencia, con exportación a PDF y Excel. |
| **Administración** | Usuarios, roles y permisos, auditoría de acciones y ajustes de la aplicación. |
| **Licencia** | Activación del producto y estado de la licencia en el equipo. |

## Stack

| Capa | Tecnología |
|---|---|
| Shell de escritorio | [Wails v3](https://v3.wails.io/) |
| Backend | Go 1.26 · `database/sql` + `modernc.org/sqlite` (sin CGO) |
| Frontend | Svelte 5 (runes) + TypeScript + Vite |
| Estilo | CSS con design tokens, interfaz inspirada en macOS |
| Nube | Cloudflare D1 a través del worker de sincronización de Compass Go |
| WhatsApp | Motor nativo en Go (`whatsmeow`, embebido en el `.exe`; sin Node) |
| Documentos | `jspdf` + `jspdf-autotable` (PDF) · `xlsx` (Excel) · `qrcode` |

## Requisitos

- Windows 10 o superior
- [Go 1.26+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/)
- [Wails v3 CLI](https://v3.wails.io/getting-started/installation/) y [Task](https://taskfile.dev/)

## Desarrollo

```bash
# Instalar dependencias del frontend
cd frontend && npm install && cd ..

# Hot reload de backend y frontend
wails3 task dev

# Solo compilar
wails3 task build

# Compilar y empaquetar el instalador
wails3 task package
```

> El binario, el instalador y los artefactos de release se generan con los
> comandos de arriba. En desarrollo la app usa la carpeta de datos del usuario,
> no la del repositorio.

## Estructura

```
GymPro/
├── main.go                 # arranque de Wails, versión y logging
├── apis.go                 # servicios expuestos al frontend
├── coreservice.go          # agregador de servicios
├── internal/
│   ├── db/                 # esquema y migraciones SQLite
│   ├── models/             # DTOs y modelos de dominio
│   ├── services/           # socios, pagos, ventas, asistencia, licencia…
│   ├── biometric/          # lector de huellas
│   ├── digitalpersona/     # SDK del lector
│   ├── printer/            # impresora térmica
│   └── whatsapp/           # puente con el motor de WhatsApp
├── frontend/
│   ├── public/             # logo e iconos
│   └── src/
│       ├── pages/          # panel, socios, pagos, ventas, informes…
│       └── components/     # shell, sidebar, topbar y componentes comunes
└── build/                  # configuración de build e instalador (NSIS)
```

## Sincronización

GymPro guarda localmente y replica contra **Cloudflare D1** mediante el worker
del kit de sincronización de Compass Go. Cada registro lleva su estado de sync y
las bajas se propagan como *tombstones*, así que dos equipos del mismo gimnasio
pueden trabajar en paralelo sin pisarse.

El motor de WhatsApp (nativo en Go) y el worker de sincronización se
distribuyen con Compass Go; este repositorio solo contiene su integración y su
ciclo de vida.

---

<div align="center">
<sub>Hecho con Go, Wails y Svelte para que la recepción no se detenga.</sub>
</div>
