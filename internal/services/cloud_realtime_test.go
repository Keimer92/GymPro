package services

import (
	"net/url"
	"testing"

	"github.com/Keimer92/Compass-Go/kit-d1/go/syncengine"
)

func TestRealtimeEndpointUsesWorkerWebSocketRoute(t *testing.T) {
	endpoint, err := realtimeEndpoint(&syncengine.Config{
		WorkerURL: "https://sync.example.test/base",
		SchoolKey: "gym key",
	})
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Scheme != "wss" || parsed.Path != "/ws" || parsed.Query().Get("key") != "gym key" {
		t.Fatalf("unexpected WebSocket endpoint: %s", endpoint)
	}
}

func TestRealtimeMessageIgnoresOwnDevice(t *testing.T) {
	var received []string
	service := &CloudService{
		emit: func(name string, _ any) {
			received = append(received, name)
		},
	}

	service.handleRealtimeMessage([]byte(`{"type":"changes","from":"device-a"}`), "device-a")
	service.handleRealtimeMessage([]byte(`{"type":"changes","from":"device-b"}`), "device-a")
	service.handleRealtimeMessage([]byte(`{"type":"other","from":"device-b"}`), "device-a")

	if len(received) != 1 || received[0] != "d1-remote-change" {
		t.Fatalf("unexpected emitted events: %v", received)
	}
}
