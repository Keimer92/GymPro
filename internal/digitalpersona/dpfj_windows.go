//go:build windows

package digitalpersona

import (
	"errors"
	"fmt"
	"sync"
	"syscall"
	"unsafe"
)

// dpfj.dll es el motor de coincidencia; en Rust era un singleton con
// OnceLock, aquí se carga perezosamente una sola vez por proceso.
var (
	dpfjOnce sync.Once
	dpfjLib  *syscall.LazyDLL
	dpfjErr  error

	procCreateFmd       *syscall.LazyProc
	procCompare         *syscall.LazyProc
	procStartEnrollment *syscall.LazyProc
	procAddEnrollment   *syscall.LazyProc
	procCreateEnrlFmd   *syscall.LazyProc
	procFinishEnrl      *syscall.LazyProc
)

func loadDpfj() error {
	dpfjOnce.Do(func() {
		resolved := getDllPath("dpfj.dll", exeDir(), fileExists)
		// dpfj.dll no probaba Program Files\Bin en Rust, solo SDK x64 y System32.
		for _, path := range loadOrder("dpfj.dll", resolved, false) {
			preloadSiblingDeps(path)
			lib := syscall.NewLazyDLL(path)
			if err := lib.NewProc("dpfj_create_fmd_from_fid").Find(); err == nil {
				dpfjLib = lib
				procCreateFmd = lib.NewProc("dpfj_create_fmd_from_fid")
				procCompare = lib.NewProc("dpfj_compare")
				procStartEnrollment = lib.NewProc("dpfj_start_enrollment")
				procAddEnrollment = lib.NewProc("dpfj_add_to_enrollment")
				procCreateEnrlFmd = lib.NewProc("dpfj_create_enrollment_fmd")
				procFinishEnrl = lib.NewProc("dpfj_finish_enrollment")
				return
			}
		}
		dpfjErr = errors.New("No se pudo cargar dpfj.dll")
	})
	return dpfjErr
}

// CreateFmdFromFid convierte una imagen ISO 19794-4 (FID) en plantilla de
// minutias (FMD). El buffer de Rust (2048) ya supera MAX_FMD_SIZE del header
// (1562), pero si el driver devolviera EMore_data se reintenta con el tamaño
// que pide, cosa que Rust no hacía.
func CreateFmdFromFid(fid []byte) ([]byte, error) {
	if err := loadDpfj(); err != nil {
		return nil, err
	}
	bufSize := uint32(maxFmdBuffer)
	for {
		fmd := make([]byte, bufSize)
		size := bufSize
		r, _, _ := procCreateFmd.Call(
			uintptr(ImageFmtISOIEC19794),
			uintptr(unsafe.Pointer(sliceData(fid))),
			uintptr(len(fid)),
			uintptr(FmdFormatISO19794_2),
			uintptr(unsafe.Pointer(&fmd[0])),
			uintptr(unsafe.Pointer(&size)),
		)
		res := int32(r)
		if res == Success {
			return fmd[:size], nil
		}
		if isMoreData(res) && size > bufSize && size <= maxFmdBufferRetried {
			bufSize = size
			continue
		}
		return nil, fmt.Errorf("Error creating FMD: %d", res)
	}
}

// CompareFmdsScore devuelve la disimilitud (0 = idénticas).
func CompareFmdsScore(fmd1, fmd2 []byte) (uint32, error) {
	if err := loadDpfj(); err != nil {
		return 0, err
	}
	var score uint32
	r, _, _ := procCompare.Call(
		uintptr(FmdFormatISO19794_2),
		uintptr(unsafe.Pointer(sliceData(fmd1))),
		uintptr(len(fmd1)),
		uintptr(0),
		uintptr(FmdFormatISO19794_2),
		uintptr(unsafe.Pointer(sliceData(fmd2))),
		uintptr(len(fmd2)),
		uintptr(0),
		uintptr(unsafe.Pointer(&score)),
	)
	if int32(r) != Success {
		return 0, fmt.Errorf("Error comparing FMDs: %d", int32(r))
	}
	return score, nil
}

// CompareFmds replica dpfj.rs: match si el score baja del umbral FAR 1/100k.
func CompareFmds(fmd1, fmd2 []byte) (bool, error) {
	score, err := CompareFmdsScore(fmd1, fmd2)
	if err != nil {
		return false, err
	}
	return IsMatch(score), nil
}

// CreateEnrollmentFmd fusiona varias FMD en una plantilla de inscripción.
// Ojo: dpfj.rs declaraba una firma batch inexistente; el header (y las
// exportaciones reales del DLL) definen una sesión
// start/add.../create/finish. Se implementa según el header.
func CreateEnrollmentFmd(fmds [][]byte) ([]byte, error) {
	if err := loadDpfj(); err != nil {
		return nil, err
	}
	if len(fmds) == 0 {
		return nil, errors.New("No templates provided for enrollment")
	}

	if r, _, _ := procStartEnrollment.Call(uintptr(FmdFormatISO19794_2)); int32(r) != Success {
		return nil, fmt.Errorf("Error creating enrollment FMD: %d", int32(r))
	}
	// finish siempre: el SDK deja estado global de inscripción abierto.
	defer procFinishEnrl.Call()

	for _, fmd := range fmds {
		r, _, _ := procAddEnrollment.Call(
			uintptr(FmdFormatISO19794_2),
			uintptr(unsafe.Pointer(sliceData(fmd))),
			uintptr(len(fmd)),
			uintptr(0),
		)
		res := int32(r)
		if res != Success && !isMoreData(res) {
			return nil, fmt.Errorf("Error creating enrollment FMD: %d", res)
		}
	}

	bufSize := uint32(maxFmdBuffer)
	for {
		fmd := make([]byte, bufSize)
		size := bufSize
		r, _, _ := procCreateEnrlFmd.Call(
			uintptr(unsafe.Pointer(&fmd[0])),
			uintptr(unsafe.Pointer(&size)),
		)
		res := int32(r)
		if res == Success {
			return fmd[:size], nil
		}
		if isMoreData(res) && size > bufSize && size <= maxFmdBufferRetried {
			bufSize = size
			continue
		}
		return nil, fmt.Errorf("Error creating enrollment FMD: %d", res)
	}
}

func sliceData(b []byte) *byte {
	if len(b) == 0 {
		return nil
	}
	return &b[0]
}
