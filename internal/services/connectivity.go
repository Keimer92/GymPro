package services

import (
	"net"
	"time"
)

// ConnectivityService responde si el equipo tiene salida a internet. La usan
// las pantallas de WhatsApp, Google Drive y la nube D1 para explicar por qué un
// servicio no está disponible en vez de mostrar un error técnico de red.
type ConnectivityService struct{}

// ConnectivityStatus es lo único que necesita el frontend.
type ConnectivityStatus struct {
	Online bool `json:"online"`
}

// Se prueban IPs públicas por TCP/443 (sin DNS) para distinguir "no hay
// internet" de "el Worker no responde". Tres destinos distintos evitan que un
// bloqueo puntual a Cloudflare se lea como falta de conexión.
var connectivityTargets = []string{
	"1.1.1.1:443",
	"8.8.8.8:443",
	"9.9.9.9:443",
}

const connectivityTimeout = 1500 * time.Millisecond

func NewConnectivityService() *ConnectivityService { return &ConnectivityService{} }

func (s *ConnectivityService) Check() *ConnectivityStatus {
	for _, target := range connectivityTargets {
		conn, err := net.DialTimeout("tcp", target, connectivityTimeout)
		if err == nil {
			_ = conn.Close()
			return &ConnectivityStatus{Online: true}
		}
	}
	return &ConnectivityStatus{Online: false}
}
