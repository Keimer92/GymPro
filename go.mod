module gympro

go 1.26.0

require (
	github.com/alexedwards/argon2id v1.0.0
	github.com/google/uuid v1.6.0
	github.com/wailsapp/wails/v3 v3.2.0
	modernc.org/sqlite v1.64.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/beeper/argo-go v1.1.2 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/elliotchance/orderedmap/v3 v3.1.0 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/petermattis/goid v0.0.0-20261109124353-7cfa343ad0ab // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/rs/zerolog v1.35.1 // indirect
	github.com/vektah/gqlparser/v2 v2.5.27 // indirect
	go.mau.fi/libsignal v0.2.3 // indirect
	go.mau.fi/util v0.11.1 // indirect
	go.mau.fi/whatsmeow v0.0.0-20261202155347-f9f3b1a41006 // indirect
	golang.org/x/crypto v0.59.0 // indirect
	golang.org/x/exp v0.0.0-20261113113407-e3970619a1a4 // indirect
	golang.org/x/net v0.62.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/term v0.48.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

require (
	github.com/Keimer92/Compass-Go/Kit-D1/go/syncengine v0.1.0
	github.com/Keimer92/Compass-Go/Kit-Whatsapp/go/whatsapp v0.1.0
	github.com/coder/websocket v1.8.15
	golang.org/x/sys v0.50.0
)

// Copias versionadas de los kits de Compass Go (repositorio privado): así CI
// compila sin go.work ni credenciales. En local, go.work sigue apuntando a los
// kits vivos de Compass Go y tiene prioridad sobre estos replace.
replace github.com/Keimer92/Compass-Go/Kit-D1/go/syncengine => ./third_party/kit-d1/syncengine

replace github.com/Keimer92/Compass-Go/Kit-Whatsapp/go/whatsapp => ./third_party/kit-whatsapp/whatsapp
