// Package digitalpersona es el FFI crudo del SDK DigitalPersona (dpfpdd.dll de
// captura y dpfj.dll de coincidencia). No usa cgo: en Windows carga los DLL con
// syscall y en resto de plataformas degrada con los mismos mensajes de error
// que producía el backend Rust.
package digitalpersona

// Códigos de retorno. Ambos DLL comparten la instalación DPERROR del header:
// (int)err | (0x05BA << 16). El valor "envuelto" es el que devuelve el driver;
// Rust también aceptaba los valores crudos (13, 11) en el bucle de escaneo,
// así que se conservan ambos.
const (
	dpFacility = 0x05BA << 16

	// Success es DPFPDD_SUCCESS / DPFJ_SUCCESS.
	Success = int32(0)
)

const (
	eNotImplemented   = int32(0x0a) | dpFacility
	eFailure          = int32(0x0b) | dpFacility
	eNoData           = int32(0x0c) | dpFacility
	eMoreData         = int32(0x0d) | dpFacility // 96075789, DPFPDD_E_MORE_DATA del header
	eInvalidParameter = int32(0x14) | dpFacility
	eInvalidDevice    = int32(0x15) | dpFacility
	eDeviceBusy       = int32(0x1e) | dpFacility
	eDeviceFailure    = int32(0x1f) | dpFacility
	eInvalidFID       = int32(0x65) | dpFacility
	eTooSmallArea     = int32(0x66) | dpFacility
	eInvalidFMD       = int32(0xc9) | dpFacility
	eEnrlInProgress   = int32(0x12d) | dpFacility
	eEnrlNotStarted   = int32(0x12e) | dpFacility
	eEnrlNotReady     = int32(0x12f) | dpFacility
	eEnrlInvalidSet   = int32(0x130) | dpFacility

	// crudos que el bucle de escucha de Rust trataba como "normal":
	eMoreDataRaw = int32(13) // 13 sin instalar, como lo llamaba Rust
	eTimeoutRaw  = int32(11) // el header no define timeout; Rust asumía 11
)

// EMoreData exportado: los tests y el bucle de escucha lo necesitan.
const EMoreData = eMoreData

// Formatos y resolución de captura (dpfpdd.h / dpfj.h).
const (
	ImageFmtISOIEC19794 uint32 = 0x01010007 // DPFPDD_IMG_FMT_ISOIEC19794 == DPFJ_FID_ISO_19794_4_2005
	ImageProcDefault    uint32 = 0          // DPFPDD_IMG_PROC_DEFAULT
	QualityGood         uint32 = 0          // DPFPDD_QUALITY_GOOD
	FmdFormatISO19794_2 uint32 = 0x01010001 // DPFJ_FMD_ISO_19794_2_2005

	captureTimeoutMS    = 30000 // captura con espera de dedo (Rust: 30 s)
	scanPollTimeoutMS   = 500   // sondeo de dedo en escaneo de fondo
	scanReadTimeoutMS   = 1000  // transferencia de datos tras detectar dedo
	defaultImageRes     = 500
	maxFmdBuffer        = 2048  // buffer con el que Rust siempre dimensionó FMD
	maxFmdBufferRetried = 65536 // techo de reintento cuando el driver pide más
	// maxFmdSize teórico del header: 26 + 4 + 255*6 + 2 (MAX_FMD_SIZE en dpfj.h)
	MaxFmdSize = 26 + 4 + 255*6 + 2
)

// ProbabilityOne y MatchThreshold replican dpfj.rs: umbral de FAR 1/100 000.
const (
	ProbabilityOne = uint32(0x7fffffff)
	MatchThreshold = ProbabilityOne / 100000 // 21474
)

// IsMatch replica compare_fmds: gana la disimilitud, menor score es mejor.
func IsMatch(score uint32) bool { return score < MatchThreshold }

// isMoreData acepta las tres formas en que el driver señala "buffer insuficiente".
func isMoreData(res int32) bool { return res == eMoreData || res == eMoreDataRaw }

// isFatalDeviceError distingue un lector que desapareció (desconectado, sin
// alimentación) de un error transitorio que el bucle puede reintentar.
func isFatalDeviceError(res int32) bool {
	return res == eDeviceFailure || res == eInvalidDevice || res == eFailure
}
