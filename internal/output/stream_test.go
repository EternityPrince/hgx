package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func TestTCPEventWriterJSONStream(t *testing.T) {
	var out bytes.Buffer

	writer, err := OpenTCPEventWriter(&out, domain.OutputOptions{
		Format: domain.OutputFormatJSON,
		Stream: true,
		Hex:    true,
	}, true)
	if err != nil {
		t.Fatalf("OpenTCPEventWriter returned error: %v", err)
	}
	defer writer.Close()

	if err := writer.Start(domain.TCPCommand{
		Address:     "127.0.0.1:9000",
		Interactive: true,
		TLS: domain.TLSOptions{
			ShowTLS: true,
		},
		Output: domain.OutputOptions{
			Format: domain.OutputFormatJSON,
			Stream: true,
		},
	}, &domain.TLSInfo{Version: "TLS 1.3"}); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if err := writer.Sent([]byte("ping")); err != nil {
		t.Fatalf("Sent returned error: %v", err)
	}
	if err := writer.Received([]byte("pong")); err != nil {
		t.Fatalf("Received returned error: %v", err)
	}
	if err := writer.End(sampleTCPResult()); err != nil {
		t.Fatalf("End returned error: %v", err)
	}

	lines := splitJSONLines(t, out.String())
	if len(lines) != 4 {
		t.Fatalf("len(lines) = %d, want 4; output = %q", len(lines), out.String())
	}

	assertStreamEvent(t, lines[0], "tcp", "session_start")
	assertStreamEvent(t, lines[1], "tcp", "sent")
	assertStreamEvent(t, lines[2], "tcp", "received")
	assertStreamEvent(t, lines[3], "tcp", "session_end")
}

func TestListenEventWriterJSONStream(t *testing.T) {
	var out bytes.Buffer

	writer, err := OpenListenEventWriter(&out, domain.OutputOptions{
		Format: domain.OutputFormatJSON,
		Stream: true,
	}, true, true)
	if err != nil {
		t.Fatalf("OpenListenEventWriter returned error: %v", err)
	}
	defer writer.Close()

	if err := writer.Start(domain.ListenCommand{
		BindAddress: "127.0.0.1:9000",
		Once:        true,
		MaxConns:    1,
		ReadTimeout: 2 * time.Second,
		TLS: domain.TLSOptions{
			Enabled: true,
		},
		Output: domain.OutputOptions{
			Format: domain.OutputFormatJSON,
			Stream: true,
		},
	}, "127.0.0.1:9000"); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if err := writer.Event(sampleListenResult().Connections[0]); err != nil {
		t.Fatalf("Event returned error: %v", err)
	}
	if err := writer.End(sampleListenResult()); err != nil {
		t.Fatalf("End returned error: %v", err)
	}

	lines := splitJSONLines(t, out.String())
	if len(lines) != 3 {
		t.Fatalf("len(lines) = %d, want 3; output = %q", len(lines), out.String())
	}

	assertStreamEvent(t, lines[0], "listen", "listener_start")
	assertStreamEvent(t, lines[1], "listen", "connection")
	assertStreamEvent(t, lines[2], "listen", "listener_end")
}

func splitJSONLines(t *testing.T, raw string) []string {
	t.Helper()

	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil
	}
	return lines
}

func assertStreamEvent(t *testing.T, line string, wantMode string, wantEvent string) {
	t.Helper()

	var payload struct {
		Schema struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"schema"`
		Mode  string          `json:"mode"`
		Event string          `json:"event"`
		Data  json.RawMessage `json:"data"`
	}

	if err := json.Unmarshal([]byte(line), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v; line = %q", err, line)
	}
	if payload.Schema.Name != jsonSchemaName || payload.Schema.Version != jsonSchemaVersion {
		t.Fatalf("schema = %#v, want %q/%q", payload.Schema, jsonSchemaName, jsonSchemaVersion)
	}
	if payload.Mode != wantMode {
		t.Fatalf("mode = %q, want %q", payload.Mode, wantMode)
	}
	if payload.Event != wantEvent {
		t.Fatalf("event = %q, want %q", payload.Event, wantEvent)
	}
	if len(payload.Data) == 0 {
		t.Fatalf("data is empty for %s event", wantEvent)
	}
}
