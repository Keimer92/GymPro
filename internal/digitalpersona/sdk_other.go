//go:build !windows

// El SDK DigitalPersona solo existe para Windows. Este stub mantiene el
// paquete compilable en el resto de plataformas (go vet ./... multi-GOOS)
// con el mismo contrato de errores: New falla con el mensaje exacto de Rust
// y las funciones dpfj degradan como si el DLL no estuviera.

package digitalpersona

import (
	"errors"
	"sync/atomic"
)

type Sdk struct{}

func New() (*Sdk, error) {
	return nil, apperrNotLoaded(
		"\n- Fallo al cargar dpfpdd.dll: el driver DigitalPersona solo está disponible en Windows")
}

func (s *Sdk) ReaderCount() (uint32, error) {
	return 0, apperrNotLoaded("\n- driver no disponible en esta plataforma")
}

func (s *Sdk) VerifyConnection() (string, error) {
	return "", apperrNotLoaded("\n- driver no disponible en esta plataforma")
}

func (s *Sdk) CaptureRaw() ([]byte, uint32, uint32, error) {
	return nil, 0, 0, apperrNotLoaded("\n- driver no disponible en esta plataforma")
}

func (s *Sdk) StartListening(_ *atomic.Bool, _ func(string)) error {
	return apperrNotLoaded("\n- driver no disponible en esta plataforma")
}

func CreateFmdFromFid(_ []byte) ([]byte, error) {
	return nil, errors.New("No se pudo cargar dpfj.dll")
}

func CompareFmdsScore(_, _ []byte) (uint32, error) {
	return 0, errors.New("No se pudo cargar dpfj.dll")
}

func CompareFmds(_, _ []byte) (bool, error) {
	return false, errors.New("No se pudo cargar dpfj.dll")
}

func CreateEnrollmentFmd(_ [][]byte) ([]byte, error) {
	return nil, errors.New("No se pudo cargar dpfj.dll")
}
