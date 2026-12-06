package flux

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/websocket"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	client, err := NewClient(server.URL, "test-key", certificate)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestCreateGraphUsesVerifiedTypeAndInitialValues(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/config/addGenericTile" || r.Method != http.MethodPost {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing bearer token")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["type"] != float64(1) || body["length"] != float64(30) {
			t.Errorf("wrong graph definition: %#v", body)
		}
		if len(body["initialValues"].([]any)) != 3 {
			t.Errorf("missing initial graph values: %#v", body)
		}
		_, _ = w.Write([]byte(`{"message":"tile-123"}`))
	})
	id, err := client.CreateGraph(context.Background(), GraphTile{Title: "Hello", Index: 0, Length: 30, InitialValues: []float64{10, 20, 30}})
	if err != nil || id != "tile-123" {
		t.Fatalf("CreateGraph = %q, %v", id, err)
	}
}

func TestCreateGridUsesDistinctType(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["type"] != float64(0) || body["grid1"].(map[string]any)["value"] != "HELLO" {
			t.Errorf("wrong grid definition: %#v", body)
		}
		_, _ = w.Write([]byte(`{"message":"grid-123"}`))
	})
	var cells [6]*GridCell
	cells[0] = &GridCell{Value: "HELLO"}
	_, err := client.CreateGrid(context.Background(), GridTile{Title: "Hello", Index: 0, Cells: cells})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdateRejectsErrorMessageInSuccessfulHTTPResponse(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"message":"Module ID does not exist. Have you added it yet?"}`))
	})
	err := client.UpdateGraph(context.Background(), GraphUpdate{ID: "missing", CurrentValue: "50"})
	if err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("expected application-level error, got %v", err)
	}
}

func TestSaveSetsJSONContentTypeWithEmptyBody(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q", r.Header.Get("Content-Type"))
		}
		_, _ = w.Write([]byte(`{"message":"saved"}`))
	})
	if _, err := client.Save(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestOtherRESTEndpoints(t *testing.T) {
	seen := make(map[string]bool)
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		key := r.Method + " " + r.URL.Path
		seen[key] = true
		if r.URL.Path == "/v1/docs" {
			_, _ = w.Write([]byte("https://example.com/docs"))
			return
		}
		if r.URL.Path == "/v1/config/keymapData" {
			_, _ = w.Write([]byte(`{"message":{"0":[]}}`))
			return
		}
		if r.URL.Path == "/v1/config/addIcon" {
			_, _ = w.Write([]byte(`{"message":"ok","iconPaths":["icon.png"]}`))
			return
		}
		if r.URL.Path == "/v1/config/import" {
			_, _ = w.Write([]byte(`{"message":"ok","profiles":["demo"]}`))
			return
		}
		_, _ = w.Write([]byte(`{"message":"ok"}`))
	})
	ctx := context.Background()
	if _, err := client.Register(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.Check(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Docs(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.AddIcons(ctx, []string{"/tmp/icon.png"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.SetKeyStyles(ctx, []KeyStyleChange{{ProfileName: "Demo", NewStyle: KeyStyle{Style: 10, Label: "Hi"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ImportConfig(ctx, "/tmp/demo.flux"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.KeymapData(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.UpdateActiveProcess(ctx, "demo"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.UpdateInputLanguage(ctx, "us"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.UpdateProcesses(ctx, []string{"demo"}); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		"POST /v1/authentication/register", "GET /v1/authentication/check", "GET /v1/docs",
		"POST /v1/config/addIcon", "PUT /v1/config/addKeystyleToAppearance",
		"POST /v1/config/import", "GET /v1/config/keymapData",
		"POST /v1/config/updateActiveProcess", "POST /v1/config/updateInputLanguage",
		"POST /v1/config/updateProcesses",
	} {
		if !seen[key] {
			t.Errorf("endpoint not called: %s", key)
		}
	}
}

func TestOpenLocalUsesPinnedCertificate(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "server.pem"), cert, 0600); err != nil {
		t.Fatal(err)
	}
	config := fmt.Sprintf(`{"apiActive":true,"openPort":%s,"publicKeyLocation":%q}`,
		strings.TrimPrefix(server.URL, "https://127.0.0.1:"), dir)
	path := filepath.Join(dir, "keys.json")
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	client, err := OpenLocal(path, "test-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.tls.RootCAs == nil {
		t.Fatal("TLS trust was not configured")
	}
}

func TestWebSocketConfigChange(t *testing.T) {
	server := httptest.NewTLSServer(websocket.Handler(func(conn *websocket.Conn) {
		if conn.Request().Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing WebSocket bearer token")
		}
		var message ConfigChangeMessage
		if err := websocket.JSON.Receive(conn, &message); err != nil {
			t.Error(err)
			return
		}
		if message.Route != "currentProfile" {
			t.Errorf("route = %q", message.Route)
		}
		_ = websocket.JSON.Send(conn, ConfigChangeMessage{Route: "currentProfile", Message: "Default"})
	}))
	defer server.Close()
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	client, err := NewClient(server.URL, "test-key", cert)
	if err != nil {
		t.Fatal(err)
	}
	session, err := client.DialConfigChanges(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := session.CurrentProfile(context.Background()); err != nil {
		t.Fatal(err)
	}
	message, err := session.Receive(context.Background())
	if err != nil || message.Message != "Default" {
		t.Fatalf("response = %#v, %v", message, err)
	}
}
