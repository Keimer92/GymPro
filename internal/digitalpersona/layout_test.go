package digitalpersona

import (
	"testing"
	"unsafe"
)

// El layout debe coincidir con dpfpdd.h en x64. Estos asserts detectan
// cualquier deriva entre los structs Go y el ABI real del DLL; el propio
// Rust tenía el mismo conjunto y se cruzó contra el header.

func TestStructSizes(t *testing.T) {
	cases := []struct {
		name string
		got  uintptr
		want int
	}{
		{"VerInfo", unsafe.Sizeof(VerInfo{}), SizeofVerInfo},
		{"HwDescr", unsafe.Sizeof(HwDescr{}), SizeofHwDescr},
		{"HwId", unsafe.Sizeof(HwId{}), SizeofHwId},
		{"HwVersion", unsafe.Sizeof(HwVersion{}), SizeofHwVersion},
		{"DevInfo", unsafe.Sizeof(DevInfo{}), SizeofDevInfo},
		{"CaptureParam", unsafe.Sizeof(CaptureParam{}), SizeofCaptureParam},
		{"ImageInfo", unsafe.Sizeof(ImageInfo{}), SizeofImageInfo},
		{"CaptureResult", unsafe.Sizeof(CaptureResult{}), SizeofCaptureResult},
	}
	for _, c := range cases {
		if int(c.got) != c.want {
			t.Errorf("sizeof DPFPDD_%s = %d, header dice %d", c.name, c.got, c.want)
		}
	}
}

func TestDevInfoFieldOffsets(t *testing.T) {
	var d DevInfo
	offsets := []struct {
		field string
		got   uintptr
		want  int
	}{
		{"Name", unsafe.Offsetof(d.Name), OffsetDevInfoName},
		{"Descr", unsafe.Offsetof(d.Descr), OffsetDevInfoDescr},
		{"Id", unsafe.Offsetof(d.Id), OffsetDevInfoId},
		{"Ver", unsafe.Offsetof(d.Ver), OffsetDevInfoVer},
		{"Modality", unsafe.Offsetof(d.Modality), OffsetDevInfoModality},
		{"Technology", unsafe.Offsetof(d.Technology), OffsetDevInfoTechnology},
	}
	for _, o := range offsets {
		if int(o.got) != o.want {
			t.Errorf("offset DPFPDD_DEV_INFO::%s = %d, C dice %d", o.field, o.got, o.want)
		}
	}
}

func TestCaptureResultFieldOffsets(t *testing.T) {
	var c CaptureResult
	want := []struct {
		name string
		got  uintptr
		off  int
	}{
		{"size", unsafe.Offsetof(c.Size), 0},
		{"success", unsafe.Offsetof(c.Success), 4},
		{"quality", unsafe.Offsetof(c.Quality), 8},
		{"score", unsafe.Offsetof(c.Score), 12},
		{"info", unsafe.Offsetof(c.Info), 16},
	}
	for _, w := range want {
		if int(w.got) != w.off {
			t.Errorf("offset DPFPDD_CAPTURE_RESULT::%s = %d, C dice %d", w.name, w.got, w.off)
		}
	}
}

func TestErrorCodeConstants(t *testing.T) {
	// DPERROR(0x0d) = 0x05BA000D = 96075789. Rust llamaba a esto
	// DPFPDD_E_MORE_DATA_2 y trataba el crudo 13 como alias: ambos se aceptan.
	if EMoreData != 96075789 {
		t.Errorf("EMoreData = %d, header dice 96075789", EMoreData)
	}
	if !isMoreData(eMoreData) || !isMoreData(eMoreDataRaw) {
		t.Error("isMoreData debe aceptar forma envuelta y cruda (13)")
	}
	if isMoreData(eFailure) {
		t.Error("eFailure no es more-data")
	}
}

func TestMatchingThresholdMath(t *testing.T) {
	// dpfj.rs: umbral = 0x7fffffff/100000 = 21474 (FAR 1/100k).
	if MatchThreshold != 21474 {
		t.Fatalf("MatchThreshold = %d, se esperaba 21474", MatchThreshold)
	}
	if !IsMatch(0) {
		t.Error("score 0 (coincidencia perfecta) debe matchear")
	}
	if !IsMatch(MatchThreshold - 1) {
		t.Error("score umbral-1 debe matchear")
	}
	if IsMatch(MatchThreshold) {
		t.Error("score == umbral NO debe matchear (Rust usaba <)")
	}
	if IsMatch(ProbabilityOne) {
		t.Error("score máximo (no match) no debe matchear")
	}
}

func TestMaxFmdSizeMatchesHeader(t *testing.T) {
	// MAX_FMD_SIZE del header: record 26 + view 4 + 255*6 minucias + 2.
	if MaxFmdSize != 1562 {
		t.Fatalf("MaxFmdSize = %d, header dice 1562", MaxFmdSize)
	}
	// El buffer heredado de Rust (2048) debe cubrir el máximo teórico, por eso
	// el retry con EMore_data casi nunca dispara pero existe.
	if maxFmdBuffer <= MaxFmdSize {
		t.Error("el buffer fijo debe superar MAX_FMD_SIZE")
	}
}

func TestFormatConstants(t *testing.T) {
	// dpfpdd.h y dpfj.h coinciden en los dos mágicos usados:
	if ImageFmtISOIEC19794 != 0x01010007 || FmdFormatISO19794_2 != 0x01010001 {
		t.Errorf("formatos: fmt=%#x fmd=%#x", ImageFmtISOIEC19794, FmdFormatISO19794_2)
	}
}
