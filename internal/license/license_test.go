package license

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"regexp"
	"strings"
	"testing"
)

var hexRe = regexp.MustCompile(`^[0-9a-f]{64}$`)

func TestActivationPayloadLayout(t *testing.T) {
	got := activationPayload("abc123")
	want := "GYMPRO-ACTIVATION-V1\x00abc123"
	if string(got) != want {
		t.Fatalf("payload = %q, want %q", got, want)
	}
	if trimmed := activationPayload("  abc123  "); string(trimmed) != want {
		t.Fatalf("payload con espacios = %q, want %q", trimmed, want)
	}
}

// firma con la clave pública del Activator, el frontend no puede fabricarla.
func TestVerifyRejectsForgedTokens(t *testing.T) {
	pub := ActivatorPublicKey()
	if len(pub) != ed25519.PublicKeySize {
		t.Fatal("clave pública del Activator inválida")
	}
	forged := make([]byte, ed25519.SignatureSize)
	hwid := strings.Repeat("f", 64)

	cases := map[string]string{
		"firma ceros":        BuildActivationToken(hwid, forged),
		"base64 mal form":    "!!!no-es-base64!!!",
		"solo firma":         base64.RawURLEncoding.EncodeToString(forged),
		"vacio":              "",
		"hwid distinto firm": BuildActivationToken(strings.Repeat("a", 64), forged),
	}
	for name, token := range cases {
		if VerifyActivationToken(pub, hwid, token) {
			t.Errorf("%s: aceptó un token inválido", name)
		}
	}
}

// Round-trip con un par propio: valida que el formato del token y el payload son
// consistentes (el Activator real usa exactamente el mismo algoritmo).
func TestTokenRoundTripWithOwnKey(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hwid := HWID()
	signature := ed25519.Sign(priv, activationPayload(hwid))
	token := BuildActivationToken(hwid, signature)

	if !VerifyActivationToken(pub, hwid, token) {
		t.Fatal("el token recién firmado no valida")
	}
	if VerifyActivationToken(pub, hwid+"x", token) {
		t.Fatal("validó un token para otra máquina")
	}
	if VerifyActivationToken(ActivatorPublicKey(), hwid, token) {
		t.Fatal("validó una firma de otra clave")
	}
}

func TestHWIDShape(t *testing.T) {
	first, second := HWID(), HWID()
	if first != second {
		t.Fatalf("HWID no determinista: %q vs %q", first, second)
	}
	if !hexRe.MatchString(first) {
		t.Fatalf("HWID = %q, want sha256 hex minúscula", first)
	}
	t.Logf("HWID=%s uuid=%q cpu=%q", first, machineUUID(), cpuBrand())
}

func TestActivatorPublicKeyHexMatchesBytes(t *testing.T) {
	got := hex.EncodeToString(ActivatorPublicKey())
	if !strings.EqualFold(got, activatorPublicKeyHex) {
		t.Fatalf("clave pública decodificada = %q, want %q", got, activatorPublicKeyHex)
	}
}

func TestVerifyLicenseEmptyKey(t *testing.T) {
	if VerifyLicense(HWID(), "   ") {
		t.Fatal("aceptó una licencia vacía")
	}
}

// Token emitido por Compass Go (Activador → producto gympro) con la semilla
// histórica: confirma que la clave pública y el dominio embebidos aquí siguen
// coincidiendo con los del Activador central.
func TestCompassGoActivatorTokenVerifies(t *testing.T) {
	const hwid = "a1b2c3d4e5f6"
	const token = "qeCvIw1Pm7lWHhmEUOPU3QxCrw1yYpeeY7i5z6iHwuh-TymXpnC4nqmezoA7LaqGIRn-F4iZShNXWo_4uxAuAWExYjJjM2Q0ZTVmNg"
	if !VerifyActivationToken(ActivatorPublicKey(), hwid, token) {
		t.Fatal("el token emitido por Compass Go no valida con la clave pública de GymPro")
	}
	if VerifyActivationToken(ActivatorPublicKey(), hwid+"x", token) {
		t.Fatal("validó el token con otro HWID")
	}
}
