package biometric

import (
	"encoding/base64"
	"encoding/binary"

	"gympro/internal/digitalpersona"
	"gympro/internal/models"
)

// isoPixelsOffset: Rust asumía 14 (record) + 14 (view) = 28 bytes de cabecera
// ISO 19794-4 para saltar a los píxeles. dpfj.h dice 32+14=46; se conserva el
// 28 histórico porque solo afecta a la previsualización BMP, no a la
// plantilla que se almacena. Ver reporte de la migración.
const isoPixelsOffset = 28

// Capture reproduce el comando start_fingerprint_capture: driver → verificación
// → captura cruda → FID base64 + previsualización BMP base64.
func (m *Manager) Capture() (*models.CaptureResult, error) {
	sdk, err := digitalpersona.New()
	if err != nil {
		return nil, err
	}

	msg, err := sdk.VerifyConnection()
	if err != nil {
		return nil, err
	}
	println("DigitalPersona: " + msg)

	raw, width, height, err := sdk.CaptureRaw()
	if err != nil {
		return nil, err
	}
	println("Huella capturada exitosamente (", width, height, len(raw), ")")

	pixels := raw
	need := isoPixelsOffset + int(width)*int(height)
	if len(raw) < need {
		// FID comprimido o inesperado: previsualización negra del tamaño correcto.
		pixels = make([]byte, int(width)*int(height))
	} else {
		pixels = raw[isoPixelsOffset:need]
	}

	return &models.CaptureResult{
		FID:   base64.StdEncoding.EncodeToString(raw),
		Image: base64.StdEncoding.EncodeToString(createBMP(pixels, width, height)),
	}, nil
}

// createBMP es el port literal de commands/biometrics.rs: cabecera de 54
// bytes + paleta gris de 256 entradas + píxeles top-down 8bpp, con rows
// alineados a 4 bytes.
func createBMP(rawData []byte, width, height uint32) []byte {
	dataOffset := uint32(54 + 1024)
	fileSize := dataOffset + uint32(len(rawData))

	bmp := make([]byte, 0, int(fileSize))
	bmp = append(bmp, 'B', 'M')
	bmp = le32(bmp, fileSize)
	bmp = append(bmp, 0, 0, 0, 0)
	bmp = le32(bmp, dataOffset)

	bmp = le32(bmp, 40)
	bmp = le32(bmp, width)
	// Altura negativa = top-down; el raw del lector viene al derecho.
	bmp = le32(bmp, uint32(int32(-int32(height))))
	bmp = le16(bmp, 1) // planes
	bmp = le16(bmp, 8) // bpp
	bmp = le32(bmp, 0) // BI_RGB
	bmp = le32(bmp, uint32(len(rawData)))
	bmp = le32(bmp, 0) // x ppm
	bmp = le32(bmp, 0) // y ppm
	bmp = le32(bmp, 256)
	bmp = le32(bmp, 0)

	for i := 0; i < 256; i++ {
		bmp = append(bmp, byte(i), byte(i), byte(i), 0)
	}

	rowSize := int(width)
	padded := (rowSize + 3) & ^3
	padding := padded - rowSize
	if padding == 0 {
		bmp = append(bmp, rawData...)
	} else {
		for start := 0; start < len(rawData); start += rowSize {
			end := start + rowSize
			if end > len(rawData) {
				end = len(rawData)
			}
			bmp = append(bmp, rawData[start:end]...)
			bmp = append(bmp, make([]byte, padding)...)
		}
	}
	return bmp
}

func le32(b []byte, v uint32) []byte {
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], v)
	return append(b, tmp[:]...)
}

func le16(b []byte, v uint16) []byte {
	var tmp [2]byte
	binary.LittleEndian.PutUint16(tmp[:], v)
	return append(b, tmp[:]...)
}
