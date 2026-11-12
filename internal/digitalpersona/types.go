package digitalpersona

// Tipos espejo de dpfpdd.h. Todos los campos son enteros de ancho fijo o
// arreglos de bytes, por lo que el layout de Go coincide con el de C en
// x64 (allí stdcall/cdecl/system colapsan a la misma ABI, así que da igual
// qué convención declaró Rust).
//
// Los tamaños contra el header (se verifican en layout_test.go):
//
//	DPFPDD_VER_INFO    = 3 ints                     -> 12
//	DPFPDD_HW_DESCR    = 3 x char[128]              -> 384
//	DPFPDD_HW_ID       = 2 x ushort                 -> 4
//	DPFPDD_HW_VERSION  = 12 + 12 + ushort + relleno -> 28
//	DPFPDD_DEV_INFO    = 4 + 1024 + 384 + 4 + 28 + 4 + 4 -> 1452
//	DPFPDD_CAPTURE_PARAM / IMAGE_INFO / RESULT      -> 16 / 20 / 36

type VerInfo struct {
	Major       int32
	Minor       int32
	Maintenance int32
}

type HwDescr struct {
	VendorName  [128]byte
	ProductName [128]byte
	SerialNum   [128]byte
}

type HwId struct {
	VendorId  uint16
	ProductId uint16
}

type HwVersion struct {
	HwVer  VerInfo
	FwVer  VerInfo
	BcdRev uint16
	// Go añade relleno de cola igual que C: sizeof(HwVersion)=28, alineación 4.
}

type DevInfo struct {
	Size       uint32
	Name       [1024]byte
	Descr      HwDescr
	Id         HwId
	Ver        HwVersion
	Modality   uint32
	Technology uint32
}

type CaptureParam struct {
	Size      uint32
	ImageFmt  uint32
	ImageProc uint32
	ImageRes  uint32
}

type ImageInfo struct {
	Size   uint32
	Width  uint32
	Height uint32
	Res    uint32
	Bpp    uint32
}

type CaptureResult struct {
	Size    uint32
	Success int32
	Quality uint32
	Score   uint32
	Info    ImageInfo
}

// Tamaños y desplazamientos esperados según el header; los tests los comparan
// con unsafe.Sizeof/Offsetof para detectar deriva del port.
const (
	SizeofVerInfo       = 12
	SizeofHwDescr       = 384
	SizeofHwId          = 4
	SizeofHwVersion     = 28
	SizeofDevInfo       = 1452
	SizeofCaptureParam  = 16
	SizeofImageInfo     = 20
	SizeofCaptureResult = 36

	OffsetDevInfoName       = 4
	OffsetDevInfoDescr      = 1028
	OffsetDevInfoId         = 1412
	OffsetDevInfoVer        = 1416
	OffsetDevInfoModality   = 1444
	OffsetDevInfoTechnology = 1448
)
