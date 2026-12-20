package license

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"
)

// ActivatorPublicKeyHex es la clave PÚBLICA del Activador central de Compass Go
// para el producto GymPro (Ed25519). Solo permite verificar tokens, nunca
// emitirlos; la semilla privada vive únicamente en Compass Go.
const activatorPublicKeyHex = "AA0442A82558FD164F34A9A2D8C8E02593945686CA1AA393D291A7D625FF37B7"

// activationDomain evita que una firma de otro contexto sea reutilizable.
var activationDomain = []byte("GYMPRO-ACTIVATION-V1")

// ActivatorPublicKey: clave pública del Activador en bytes, decodificada del hex
// que usa Compass Go (producto gympro) al emitir los tokens.
func ActivatorPublicKey() []byte { return activatorPublicKey() }

var activatorPublicKey = sync.OnceValue(func() []byte {
	raw, err := hex.DecodeString(activatorPublicKeyHex)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil
	}
	return raw
})

// activationPayload replica activation_payload de commands/license.rs:
// "GYMPRO-ACTIVATION-V1\x00<hwid>".
func activationPayload(hwid string) []byte {
	payload := make([]byte, 0, len(activationDomain)+1+len(hwid))
	payload = append(payload, activationDomain...)
	payload = append(payload, 0)
	payload = append(payload, []byte(strings.TrimSpace(hwid))...)
	return payload
}

// buildActivationToken: base64url sin padding de firma(64) || hwid.
func BuildActivationToken(hwid string, signature []byte) string {
	raw := make([]byte, 0, len(signature)+len(hwid))
	raw = append(raw, signature...)
	raw = append(raw, []byte(strings.TrimSpace(hwid))...)
	return base64.RawURLEncoding.EncodeToString(raw)
}

// VerifyActivationToken comprueba la firma y que el HWID dentro del token sea el
// de esta máquina. Devuelve false con token mal formado.
func VerifyActivationToken(publicKey []byte, machineHWID string, token string) bool {
	if len(publicKey) != ed25519.PublicKeySize {
		return false
	}
	key := ed25519.PublicKey(publicKey)
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(token))
	if err != nil || len(raw) <= 64 {
		return false
	}
	signature, hwid := raw[:64], raw[64:]
	if string(hwid) != strings.TrimSpace(machineHWID) {
		return false
	}
	return ed25519.Verify(key, activationPayload(string(hwid)), signature)
}

// machineUUID lee el UUID de CSProduct igual que el crate: `wmic csproduct get
// uuid`, segunda línea no vacía. Si wmic no existe (Windows 11 lo retira) el
// valor de reserva es el mismo que usaba Rust.
func machineUUID() string {
	if runtime.GOOS != "windows" {
		return "NON_WINDOWS_UUID_FALLBACK"
	}
	out, err := exec.Command("wmic", "csproduct", "get", "uuid").Output()
	if err != nil && len(out) == 0 {
		return "UNKNOWN_UUID"
	}
	var meaningful []string
	for _, line := range strings.Split(string(out), "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			meaningful = append(meaningful, trimmed)
		}
	}
	if len(meaningful) >= 2 {
		return meaningful[1]
	}
	return "UNKNOWN_UUID"
}

// cpuBrand es la marca que sysinfo saca de CPUID: hojas 0x80000002..0x80000004
// concatenadas en orden eax,ebx,ecx,edx y cortadas por el primer byte nulo.
func cpuBrand() string {
	max, _, _, _ := cpuid(0x80000000)
	if max < 0x80000004 {
		return ""
	}
	var out []byte
	for leaf := uint32(0x80000002); leaf <= 0x80000004; leaf++ {
		eax, ebx, ecx, edx := cpuid(leaf)
		for _, v := range [4]uint32{eax, ebx, ecx, edx} {
			out = append(out, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
		}
	}
	if idx := bytes.IndexByte(out, 0); idx >= 0 {
		out = out[:idx]
	}
	if s := string(out); utf8.Valid(out) {
		return s
	}
	return ""
}

// HWID replica get_hwid: sha256("<uuid>:<cpu brand>") en hex minúscula, con
// cada componente recortado igual que `.trim()` en Rust.
func HWID() string {
	raw := strings.TrimSpace(machineUUID()) + ":" + strings.TrimSpace(cpuBrand())
	digest := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(digest[:])
}

// VerifyLicense replica commands/license.rs::verify_license, incluyendo el
// fallback que reintenta con el HWID reportado por el frontend.
func VerifyLicense(hwid string, licenseKey string) bool {
	token := strings.TrimSpace(licenseKey)
	if token == "" {
		return false
	}
	machine := HWID()
	if VerifyActivationToken(ActivatorPublicKey(), machine, token) {
		return true
	}
	reported := strings.TrimSpace(hwid)
	return reported != "" && reported != strings.TrimSpace(machine) &&
		VerifyActivationToken(ActivatorPublicKey(), reported, token)
}
