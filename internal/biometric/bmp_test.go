package biometric

import (
	"encoding/binary"
	"testing"
)

func TestCreateBMPLayoutSinPadding(t *testing.T) {
	// width múltiple de 4 (300 lo es en la práctica del lector).
	raw := make([]byte, 8*4)
	for i := range raw {
		raw[i] = byte(i)
	}
	bmp := createBMP(raw, 4, 2)

	if len(bmp) < 2 || bmp[0] != 'B' || bmp[1] != 'M' {
		t.Fatal("firma BMP ausente")
	}
	if got := binary.LittleEndian.Uint32(bmp[2:6]); got != uint32(54+1024+len(raw)) {
		t.Errorf("file size = %d, want %d", got, 54+1024+len(raw))
	}
	if got := binary.LittleEndian.Uint32(bmp[10:14]); got != 1078 {
		t.Errorf("offset a datos = %d, want 1078 (54+1024, como Rust)", got)
	}
	if got := binary.LittleEndian.Uint32(bmp[14:18]); got != 40 {
		t.Errorf("info header size = %d, want 40", got)
	}
	if got := int32(binary.LittleEndian.Uint32(bmp[18:22])); got != 4 {
		t.Errorf("width = %d, want 4", got)
	}
	// Rust emitía la altura NEGATIVA (top-down).
	if got := int32(binary.LittleEndian.Uint32(bmp[22:26])); got != -2 {
		t.Errorf("height = %d, want -2 (top-down)", got)
	}
	if got := binary.LittleEndian.Uint16(bmp[26:28]); got != 1 {
		t.Errorf("planes = %d, want 1", got)
	}
	if got := binary.LittleEndian.Uint16(bmp[28:30]); got != 8 {
		t.Errorf("bpp = %d, want 8", got)
	}
	if got := binary.LittleEndian.Uint32(bmp[34:38]); got != uint32(len(raw)) {
		t.Errorf("image size = %d, want %d", got, len(raw))
	}

	// Paleta gris: la entrada i es (i,i,i,0).
	for _, i := range []int{0, 1, 128, 255} {
		p := 54 + i*4
		if bmp[p] != byte(i) || bmp[p+1] != byte(i) || bmp[p+2] != byte(i) || bmp[p+3] != 0 {
			t.Fatalf("paleta[%d] incorrecta", i)
		}
	}
	// Sin padding: los píxeles van idénticos desde el offset.
	for i := range raw {
		if bmp[1078+i] != raw[i] {
			t.Fatalf("píxel %d corrupto", i)
		}
	}
}

func TestCreateBMPConPadding(t *testing.T) {
	// width=3 exige 1 byte de relleno por fila (align 4), como el bucle Rust.
	raw := []byte{1, 2, 3, 4, 5, 6}
	bmp := createBMP(raw, 3, 2)

	if got, want := len(bmp), 54+1024+8; got != want {
		t.Fatalf("tamaño total = %d, want %d (6px + 2 bytes de padding)", got, want)
	}
	// file_size en cabecera NO incluye el padding: es un quirk del original
	// Rust (54+1024+raw_data.len()) que se conserva por fidelidad.
	if fs := binary.LittleEndian.Uint32(bmp[2:6]); int(fs) != 54+1024+len(raw) {
		t.Errorf("file size declarado = %d, want %d (quirk heredado de Rust)", fs, 54+1024+len(raw))
	}
	row0 := bmp[1078 : 1078+4]
	if row0[0] != 1 || row0[1] != 2 || row0[2] != 3 || row0[3] != 0 {
		t.Errorf("fila 0 con padding: %v", row0)
	}
}

func TestCreateBMPFallbackSinPixeles(t *testing.T) {
	// Capture() sustituye un FID corto por una imagen negra w*h; verifica que
	// createBMP maneja datos ceros igual que el otro caso.
	bmp := createBMP(make([]byte, 4*2), 4, 2)
	if len(bmp) != 54+1024+8 {
		t.Fatalf("tamaño inesperado %d", len(bmp))
	}
}
