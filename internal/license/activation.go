package license

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// ActivationResult es lo que devuelve el Worker de activaciones para un HWID:
// pending (registrado, esperando aprobación en Compass Go), approved (incluye
// el token Ed25519 ya verificado) o revoked.
type ActivationResult struct {
	Status  string `json:"status"`
	Token   string `json:"token,omitempty"`
	HWID    string `json:"hwid"`
	Message string `json:"message,omitempty"`
}

var (
	activationMu         sync.RWMutex
	activationURL        string
	activationProduct    = "gympro"
	activationAppVersion = ""
)

// ConfigureActivation fija el Worker de activaciones, el producto y la versión
// que se reportan. En release se inyecta por -ldflags (main.DefaultActivationURL).
func ConfigureActivation(baseURL, product, appVersion string) {
	activationMu.Lock()
	defer activationMu.Unlock()
	activationURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if p := strings.ToLower(strings.TrimSpace(product)); p != "" {
		activationProduct = p
	}
	activationAppVersion = strings.TrimSpace(appVersion)
}

// ActivationURL devuelve la URL configurada del Worker ("" si falta).
func ActivationURL() string {
	activationMu.RLock()
	defer activationMu.RUnlock()
	return activationURL
}

func activationSettings() (baseURL, product, version string) {
	activationMu.RLock()
	defer activationMu.RUnlock()
	return activationURL, activationProduct, activationAppVersion
}

var activationHTTPClient = &http.Client{Timeout: 10 * time.Second}

// activationHWID se sustituye en los tests para fijar un HWID conocido.
var activationHWID = HWID

// SyncActivation registra o consulta este equipo en el Worker de activaciones.
// Si el Worker responde "approved", verifica la firma del token con la clave
// pública embebida antes de devolverlo.
func SyncActivation() (ActivationResult, error) {
	baseURL, product, version := activationSettings()
	hwid := activationHWID()
	if baseURL == "" {
		return ActivationResult{HWID: hwid}, errors.New("el servicio de activaciones no está configurado en esta compilación")
	}

	hostname, _ := os.Hostname()
	payload := map[string]string{
		"product":     product,
		"hwid":        hwid,
		"appVersion":  version,
		"machineName": strings.TrimSpace(hostname),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return ActivationResult{HWID: hwid}, err
	}

	req, err := http.NewRequest(http.MethodPost, baseURL+"/v1/activate", bytes.NewReader(body))
	if err != nil {
		return ActivationResult{HWID: hwid}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := activationHTTPClient.Do(req)
	if err != nil {
		return ActivationResult{HWID: hwid}, fmt.Errorf("no se pudo contactar el servidor de activaciones: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return ActivationResult{HWID: hwid}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(data, &apiErr) == nil && apiErr.Error != "" {
			return ActivationResult{HWID: hwid}, fmt.Errorf("servidor de activaciones (%d): %s", resp.StatusCode, apiErr.Error)
		}
		return ActivationResult{HWID: hwid}, fmt.Errorf("servidor de activaciones respondió %d", resp.StatusCode)
	}

	var result ActivationResult
	if err := json.Unmarshal(data, &result); err != nil {
		return ActivationResult{HWID: hwid}, fmt.Errorf("respuesta inválida del servidor de activaciones: %w", err)
	}
	result.HWID = hwid
	switch result.Status {
	case "approved":
		result.Token = strings.TrimSpace(result.Token)
		if result.Token == "" || !VerifyActivationToken(ActivatorPublicKey(), hwid, result.Token) {
			return ActivationResult{HWID: hwid}, errors.New("el token recibido no es válido para este equipo")
		}
		result.Message = "Equipo aprobado"
	case "pending":
		result.Message = "Solicitud enviada; esperando aprobación en Compass Go"
	case "revoked":
		result.Message = "La licencia de este equipo fue revocada"
	default:
		return ActivationResult{HWID: hwid}, fmt.Errorf("estado de activación desconocido: %q", result.Status)
	}
	return result, nil
}
