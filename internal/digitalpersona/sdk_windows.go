//go:build windows

package digitalpersona

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"gympro/internal/apperr"
)

// Sdk mantiene el LazyDLL vivo durante toda la sesión: Rust descargaba la
// librería por comando, pero con Wails los comandos pueden solaparse y el
// driver no tolera init/exit repetidos; los proc punteros se resolan perezosamente.
type Sdk struct {
	lib *syscall.LazyDLL

	procInit    *syscall.LazyProc
	procExit    *syscall.LazyProc
	procQuery   *syscall.LazyProc
	procOpen    *syscall.LazyProc
	procClose   *syscall.LazyProc
	procCapture *syscall.LazyProc
}

func exeDir() string {
	exePath, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exePath)
}

// isProcNotFound distingue "el DLL cargó pero le falta la export" (127) de
// "el DLL no cargó" (126 y compañía), igual que hacía el chequeo de Rust.
func isProcNotFound(err error) bool {
	var no syscall.Errno
	return errors.As(err, &no) && no == 127
}

// New carga dpfpdd.dll recorriendo el orden de rutas del port y exige la
// export dpfpdd_init, como hacía Rust.
func New() (*Sdk, error) {
	resolved := getDllPath("dpfpdd.dll", exeDir(), fileExists)
	var detail strings.Builder
	for _, path := range loadOrder("dpfpdd.dll", resolved, true) {
		preloadSiblingDeps(path)
		lib := syscall.NewLazyDLL(path)
		probe := lib.NewProc("dpfpdd_init")
		err := probe.Find()
		if err == nil {
			return &Sdk{
				lib:         lib,
				procInit:    lib.NewProc("dpfpdd_init"),
				procExit:    lib.NewProc("dpfpdd_exit"),
				procQuery:   lib.NewProc("dpfpdd_query_devices"),
				procOpen:    lib.NewProc("dpfpdd_open"),
				procClose:   lib.NewProc("dpfpdd_close"),
				procCapture: lib.NewProc("dpfpdd_capture"),
			}, nil
		}
		if isProcNotFound(err) {
			detail.WriteString(fmt.Sprintf("\n- Se cargó %s pero falta 'dpfpdd_init'.", path))
		} else {
			detail.WriteString(fmt.Sprintf("\n- Fallo al cargar %s: %v", path, err))
		}
	}
	return nil, apperrNotLoaded(detail.String())
}

func (s *Sdk) dpInit() int32 {
	r, _, _ := s.procInit.Call()
	return int32(r)
}

func (s *Sdk) dpExit() {
	s.procExit.Call()
}

func (s *Sdk) dpQueryDevices(devCnt *uint32, devInfos *DevInfo) int32 {
	r, _, _ := s.procQuery.Call(
		uintptr(unsafe.Pointer(devCnt)),
		uintptr(unsafe.Pointer(devInfos)),
	)
	return int32(r)
}

func (s *Sdk) dpOpen(name *byte, dev *uintptr) int32 {
	r, _, _ := s.procOpen.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(dev)))
	return int32(r)
}

func (s *Sdk) dpClose(dev uintptr) {
	s.procClose.Call(dev)
}

func (s *Sdk) dpCapture(dev uintptr, param *CaptureParam, timeout uint32,
	result *CaptureResult, imageSize *uint32, data *byte) int32 {
	r, _, _ := s.procCapture.Call(
		dev,
		uintptr(unsafe.Pointer(param)),
		uintptr(timeout),
		uintptr(unsafe.Pointer(result)),
		uintptr(unsafe.Pointer(imageSize)),
		uintptr(unsafe.Pointer(data)),
	)
	return int32(r)
}

// ReaderCount inicializa el driver, cuenta lectores y lo libera. Es la sonda
// barata que usa el escaneo de fondo para saber si el sensor está conectado.
func (s *Sdk) ReaderCount() (uint32, error) {
	if res := s.dpInit(); res != Success {
		return 0, apperr.Biometric("Error inicializando driver: %d", res)
	}

	var devCnt uint32
	res := s.dpQueryDevices(&devCnt, nil)
	s.dpExit()

	switch res {
	case Success, eMoreData, eMoreDataRaw:
		return devCnt, nil
	default:
		return 0, apperr.Biometric("Error consultando dispositivos: %d", res)
	}
}

// VerifyConnection inicializa el driver, cuenta lectores y lo libera.
// Los mensajes son los de Rust: se usan como traza y como error si falla.
func (s *Sdk) VerifyConnection() (string, error) {
	devCnt, err := s.ReaderCount()
	if err != nil {
		return "", err
	}
	if devCnt > 0 {
		return fmt.Sprintf("Conexión exitosa: %d lector(es) detectado(s).", devCnt), nil
	}
	return "Driver cargado correctamente, pero no se detectaron lectores conectados.", nil
}

// firstReaderDevInfos consulta dispositivos y deja el handle listo para abrir.
func (s *Sdk) queryReaders() ([]DevInfo, uint32, error) {
	if s.dpInit() != Success {
		return nil, 0, apperr.Biometric("Error initializing driver")
	}
	var devCnt uint32
	s.dpQueryDevices(&devCnt, nil)
	if devCnt == 0 {
		s.dpExit()
		return nil, 0, apperr.Biometric("No fingerprint readers found")
	}
	infos := make([]DevInfo, devCnt)
	for i := range infos {
		infos[i].Size = uint32(unsafe.Sizeof(DevInfo{}))
	}
	if s.dpQueryDevices(&devCnt, &infos[0]) != Success {
		s.dpExit()
		return nil, 0, apperr.Biometric("Error querying devices")
	}
	return infos, devCnt, nil
}

func newCaptureParam() CaptureParam {
	return CaptureParam{
		Size:      uint32(unsafe.Sizeof(CaptureParam{})),
		ImageFmt:  ImageFmtISOIEC19794,
		ImageProc: ImageProcDefault,
		ImageRes:  defaultImageRes,
	}
}

func newCaptureResult() CaptureResult {
	return CaptureResult{
		Size: uint32(unsafe.Sizeof(CaptureResult{})),
		Info: ImageInfo{Size: uint32(unsafe.Sizeof(ImageInfo{}))},
	}
}

// CaptureRaw captura una imagen ISO 19794-4 esperando el dedo hasta 30 s.
// Reintenta el open 10 x 200 ms porque el escaneo de fondo puede tener el
// lector abierto en ese momento (comportamiento heredado de Rust).
func (s *Sdk) CaptureRaw() ([]byte, uint32, uint32, error) {
	infos, _, err := s.queryReaders()
	if err != nil {
		return nil, 0, 0, err
	}
	defer s.dpExit()

	var dev uintptr
	openRes := s.dpOpen(&infos[0].Name[0], &dev)
	for attempt := 0; openRes != Success && attempt < 10; attempt++ {
		time.Sleep(200 * time.Millisecond)
		openRes = s.dpOpen(&infos[0].Name[0], &dev)
	}
	if openRes != Success {
		return nil, 0, 0, apperr.Biometric("El lector de huellas está ocupado por otro proceso")
	}
	defer s.dpClose(dev)

	return s.captureOn(dev, captureTimeoutMS)
}

// captureOn ejecuta el patrón de dos llamadas del SDK: sondeo de tamaño con
// buffer nulo y luego la lectura real.
func (s *Sdk) captureOn(dev uintptr, timeout uint32) ([]byte, uint32, uint32, error) {
	param := newCaptureParam()
	result := newCaptureResult()
	var imageSize uint32

	res := s.dpCapture(dev, &param, 0, &result, &imageSize, nil)
	if !isMoreData(res) {
		return nil, 0, 0, apperr.Biometric("Error preparing capture: %d", res)
	}

	data := make([]byte, imageSize)
	var outSize uint32 = imageSize
	res = s.dpCapture(dev, &param, timeout, &result, &outSize, &data[0])
	if res != Success {
		return nil, 0, 0, apperr.Biometric("Capture error: %d", res)
	}
	if result.Success != 1 {
		return nil, 0, 0, apperr.Biometric("Capture failed. Quality: %d", result.Quality)
	}
	if int(outSize) < len(data) {
		data = data[:outSize]
	}
	return data, result.Info.Width, result.Info.Height, nil
}

// StartListening replica el bucle de escucha de fondo: sondea con timeout
// corto, y cuando aparece un dedo captura y notifica la plantilla en base64.
// Retornó cuando shouldStop se marca; siempre libera el dispositivo.
func (s *Sdk) StartListening(shouldStop *atomic.Bool, onTemplate func(base64Image string)) error {
	infos, _, err := s.queryReaders()
	if err != nil {
		return err
	}
	var dev uintptr
	if s.dpOpen(&infos[0].Name[0], &dev) != Success {
		s.dpExit()
		return apperr.Biometric("Error opening fingerprint reader")
	}
	defer s.dpExit()
	defer s.dpClose(dev)

	param := newCaptureParam()
	result := newCaptureResult()

	for !shouldStop.Load() {
		var imageSize uint32
		res := s.dpCapture(dev, &param, scanPollTimeoutMS, &result, &imageSize, nil)

		// 11 = sin dedo (timeout), normal; 13/0/EMoreData = dedo detectado.
		if res == eTimeoutRaw {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		if res != eMoreDataRaw && res != Success && res != eMoreData {
			// Un fallo de dispositivo (lector desconectado o roto) no se
			// recupera sondeando: se sale para que el escaneo de fondo vuelva
			// a contar lectores y publique el estado real.
			if isFatalDeviceError(res) {
				return apperr.Biometric("El lector de huellas dejó de responder")
			}
			time.Sleep(500 * time.Millisecond)
			continue
		}
		if imageSize == 0 {
			continue
		}

		data := make([]byte, imageSize)
		outSize := imageSize
		res = s.dpCapture(dev, &param, scanReadTimeoutMS, &result, &outSize, &data[0])
		if res == Success && result.Success == 1 {
			if int(outSize) < len(data) {
				data = data[:outSize]
			}
			onTemplate(base64.StdEncoding.EncodeToString(data))
			// Cooldown para no releer el mismo dedo.
			for i := 0; i < 15; i++ {
				if shouldStop.Load() {
					return nil
				}
				time.Sleep(100 * time.Millisecond)
			}
		} else {
			time.Sleep(500 * time.Millisecond)
		}
	}
	return nil
}
