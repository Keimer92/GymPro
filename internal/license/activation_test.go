package license

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Token emitido por Compass Go (Activador → producto gympro) para el HWID de prueba.
const testActivatorToken = "qeCvIw1Pm7lWHhmEUOPU3QxCrw1yYpeeY7i5z6iHwuh-TymXpnC4nqmezoA7LaqGIRn-F4iZShNXWo_4uxAuAWExYjJjM2Q0ZTVmNg"

func withActivationServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	prevHWID := activationHWID
	activationHWID = func() string { return "a1b2c3d4e5f6" }
	t.Cleanup(func() { activationHWID = prevHWID })
	ConfigureActivation(srv.URL, "gympro", "1.2.3")
	t.Cleanup(func() { ConfigureActivation("", "gympro", "") })
}

func TestSyncActivationPendingAndRevoked(t *testing.T) {
	status := "pending"
	var got map[string]string
	withActivationServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/activate" || r.Method != http.MethodPost {
			t.Errorf("ruta inesperada: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": status, "hwid": "a1b2c3d4e5f6"})
	})

	res, err := SyncActivation()
	if err != nil || res.Status != "pending" || res.HWID != "a1b2c3d4e5f6" {
		t.Fatalf("pending = %+v, err=%v", res, err)
	}
	if got["product"] != "gympro" || got["appVersion"] != "1.2.3" || got["hwid"] != "a1b2c3d4e5f6" {
		t.Fatalf("payload enviado = %+v", got)
	}

	status = "revoked"
	res, err = SyncActivation()
	if err != nil || res.Status != "revoked" {
		t.Fatalf("revoked = %+v, err=%v", res, err)
	}
}

func TestSyncActivationApprovedVerifiesToken(t *testing.T) {
	withActivationServer(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "approved",
			"token":  testActivatorToken,
		})
	})
	res, err := SyncActivation()
	if err != nil || res.Status != "approved" || res.Token != testActivatorToken {
		t.Fatalf("approved = %+v, err=%v", res, err)
	}

	// Un token que no corresponde al HWID debe rechazarse aunque el Worker diga approved.
	activationHWID = func() string { return "otro-hwid" }
	if _, err := SyncActivation(); err == nil {
		t.Fatal("aceptó un token de otro HWID")
	}
}

func TestSyncActivationReportsWorkerError(t *testing.T) {
	withActivationServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "D1 caída"})
	})
	if _, err := SyncActivation(); err == nil || !strings.Contains(err.Error(), "D1 caída") {
		t.Fatalf("err = %v", err)
	}
}

func TestSyncActivationWithoutURL(t *testing.T) {
	ConfigureActivation("", "gympro", "")
	if _, err := SyncActivation(); err == nil {
		t.Fatal("debía fallar sin URL configurada")
	}
}
