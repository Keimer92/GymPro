package biometric

import (
	"encoding/base64"
	"runtime"
	"testing"

	"gympro/internal/apperr"
)

func TestIdentifyBase64InvalidoTextoRust(t *testing.T) {
	// process_fingerprint_attendance: un decode inválido devuelve exactamente
	// "Error de Validación: Error decodificando huella capturada".
	m := New(nil) // nil db: no debe llegarse a tocarla
	_, _, err := m.Identify("no-es-base64-!!")
	if err == nil {
		t.Fatal("expected error")
	}
	want := "Error de Validación: Error decodificando huella capturada"
	if err.Error() != want {
		t.Fatalf("got %q want %q", err.Error(), want)
	}
}

func TestVerifyUserBase64InvalidoTextoRust(t *testing.T) {
	m := New(nil)
	_, _, err := m.VerifyUserFingerprint("???")
	if err == nil {
		t.Fatal("expected error")
	}
	ve, ok := err.(*apperr.BiometricError)
	if !ok {
		t.Fatalf("tipo de error inesperado %T", err)
	}
	prefix := "Invalid base64 template: "
	msg := ve.Error() // "Biometric service error: Invalid base64 template: ..."
	if len(msg) <= len(prefix)+len("Biometric service error: ") ||
		msg[:len("Biometric service error: ")+len(prefix)] != "Biometric service error: "+prefix {
		t.Fatalf("mensaje debe conservar el prefijo y texto de Rust, got %q", msg)
	}
}

func TestPickBestMemberUmbralYEmpates(t *testing.T) {
	cache := []cachedFingerprint{
		{memberID: "a", fmd: []byte{1}},
		{memberID: "b", fmd: []byte{2}},
		{memberID: "c", fmd: []byte{3}},
	}

	// "b" es la más parecida por debajo del umbral (21474).
	scores := map[string]uint32{"a": 99999, "b": 100, "c": 500}
	id, ok := pickBestMember(cache, func(fmd []byte) (uint32, bool) {
		member := map[byte]string{1: "a", 2: "b", 3: "c"}[fmd[0]]
		return scores[member], true
	})
	if !ok || id != "b" {
		t.Fatalf("mejor match: got (%q,%v) want (b,true)", id, ok)
	}

	// Mejor score sobre el umbral => nadie (score == umbral tampoco matchea).
	all := map[string]uint32{"a": 21474, "b": 30000, "c": 99999}
	id, ok = pickBestMember(cache, func(fmd []byte) (uint32, bool) {
		member := map[byte]string{1: "a", 2: "b", 3: "c"}[fmd[0]]
		return all[member], true
	})
	if ok {
		t.Fatalf("umbral FAR: score 21474 no debe identificar, got %q", id)
	}

	// Errores de comparación se saltan esa entrada, como el filter_map de Rust.
	id, ok = pickBestMember(cache, func(fmd []byte) (uint32, bool) {
		if fmd[0] == 2 {
			return 0, false
		}
		return 50, true
	})
	if !ok || id == "b" {
		t.Fatalf("entrada con error debe ignorarse, got %q", id)
	}

	// Cache vacía: no panic, no match.
	if _, ok := pickBestMember(nil, func([]byte) (uint32, bool) { return 0, true }); ok {
		t.Fatal("cache vacía no puede identificar")
	}
}

func TestIdentifySinCacheNiHardwareNoPanic(t *testing.T) {
	// Solo en plataformas sin FFI real: en Windows el DLL sí existe y no
	// queremos meter datos arbitrarios en el driver en un test.
	if runtime.GOOS == "windows" {
		t.Skip("la plataforma tiene el DLL real; se prueba en el gym")
	}
	// huella base64 válida pero FFI degradada: debe devolver error traducido,
	// nunca pánico. (Sin lector, CreateFmdFromFid errora en cualquier SO.)
	valid := base64.StdEncoding.EncodeToString([]byte("huella-falsa-iso"))
	m := New(nil)
	_, _, err := m.Identify(valid)
	if err == nil {
		t.Fatal("expected degraded error without FFI")
	}
	if _, ok := err.(*apperr.ValidationError); !ok {
		t.Fatalf("Identify debe traducir fallos FFI a Validation, got %T: %v", err, err)
	}
}
