package output

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func TestWriteListenResultTextOutput(t *testing.T) {
	var out bytes.Buffer

	err := WriteListenResult(&out, sampleListenResult(), domain.OutputOptions{
		Format:      domain.OutputFormatText,
		Pretty:      true,
		Verbose:     true,
		IncludeMeta: true,
	}, false)
	if err != nil {
		t.Fatalf("WriteListenResult returned error: %v", err)
	}

	got := out.String()
	for _, want := range []string{
		"Meta",
		"Listener 127.0.0.1:7000",
		"Connections 2",
		"BytesReceived 9",
		"BytesSent 4",
		"Connection #1",
		"Remote 127.0.0.1:55001",
		"BytesReceived 4",
		"BytesSent 4",
		"Received (4 bytes)",
		"ping",
		"Responded (4 bytes)",
		"pong",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("output %q does not contain %q", got, want)
		}
	}
}

func TestWriteListenResultHexOutput(t *testing.T) {
	var out bytes.Buffer

	err := WriteListenResult(&out, sampleListenResult(), domain.OutputOptions{
		Format: domain.OutputFormatText,
		Pretty: true,
		Hex:    true,
	}, false)
	if err != nil {
		t.Fatalf("WriteListenResult returned error: %v", err)
	}

	got := out.String()
	if !strings.Contains(got, "00000000") || !strings.Contains(got, "70 69 6e 67") || !strings.Contains(got, "70 6f 6e 67") {
		t.Fatalf("hex output = %q, want hexdump for listener payloads", got)
	}
}

func TestWriteListenResultJSONOutput(t *testing.T) {
	var out bytes.Buffer

	err := WriteListenResult(&out, sampleListenResult(), domain.OutputOptions{
		Format:      domain.OutputFormatJSON,
		Pretty:      true,
		Hex:         true,
		IncludeMeta: true,
	}, false)
	if err != nil {
		t.Fatalf("WriteListenResult returned error: %v", err)
	}

	var payload struct {
		Schema struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"schema"`
		Mode         string `json:"mode"`
		LocalAddress string `json:"local_address"`
		Connections  []struct {
			Index         int    `json:"index"`
			RemoteAddress string `json:"remote_address"`
			ReceivedBytes int    `json:"received_bytes"`
			SentBytes     int    `json:"sent_bytes"`
			Payload       struct {
				Encoding string `json:"encoding"`
				Hex      string `json:"hex"`
			} `json:"payload"`
			Response struct {
				Encoding string `json:"encoding"`
				Hex      string `json:"hex"`
			} `json:"response"`
		} `json:"connections"`
		Meta struct {
			ConnectionCount    int    `json:"connection_count"`
			Duration           string `json:"duration"`
			TotalReceivedBytes int    `json:"total_received_bytes"`
			TotalSentBytes     int    `json:"total_sent_bytes"`
		} `json:"meta"`
	}

	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}

	if payload.LocalAddress != "127.0.0.1:7000" {
		t.Fatalf("LocalAddress = %q, want %q", payload.LocalAddress, "127.0.0.1:7000")
	}
	if payload.Schema.Name != jsonSchemaName || payload.Schema.Version != jsonSchemaVersion || payload.Mode != "listen" {
		t.Fatalf("schema envelope = %#v / %q, want %q %q listen", payload.Schema, payload.Mode, jsonSchemaName, jsonSchemaVersion)
	}
	if len(payload.Connections) != 2 {
		t.Fatalf("len(Connections) = %d, want 2", len(payload.Connections))
	}
	if payload.Connections[0].Payload.Encoding != "hex" || payload.Connections[0].Payload.Hex == "" {
		t.Fatalf("first payload = %#v, want hex payload", payload.Connections[0].Payload)
	}
	if payload.Connections[0].Response.Encoding != "hex" || payload.Connections[0].Response.Hex == "" {
		t.Fatalf("first response = %#v, want hex response", payload.Connections[0].Response)
	}
	if payload.Meta.ConnectionCount != 2 {
		t.Fatalf("Meta.ConnectionCount = %d, want 2", payload.Meta.ConnectionCount)
	}
	if payload.Meta.TotalReceivedBytes != 9 || payload.Meta.TotalSentBytes != 4 {
		t.Fatalf("Meta = %#v, want total bytes sent/received", payload.Meta)
	}
}

func TestWriteListenResultToFile(t *testing.T) {
	tempFile := filepath.Join(t.TempDir(), "listen-output.txt")
	var stdout bytes.Buffer

	err := WriteListenResult(&stdout, sampleListenResult(), domain.OutputOptions{
		Format:     domain.OutputFormatText,
		OutputFile: tempFile,
		Pretty:     false,
	}, false)
	if err != nil {
		t.Fatalf("WriteListenResult returned error: %v", err)
	}

	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty output when writing to file", stdout.String())
	}

	data, err := os.ReadFile(tempFile)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if !strings.Contains(string(data), "Connection #1") {
		t.Fatalf("file output = %q, want listener event text", string(data))
	}
}

func sampleListenResult() domain.ListenResult {
	acceptedAt := time.Date(2026, time.March, 29, 14, 0, 0, 0, time.UTC)

	return domain.ListenResult{
		LocalAddress: "127.0.0.1:7000",
		Duration:     40 * time.Millisecond,
		Connections: []domain.ListenEvent{
			{
				Index:         1,
				LocalAddress:  "127.0.0.1:7000",
				RemoteAddress: "127.0.0.1:55001",
				AcceptedAt:    acceptedAt,
				ReceivedBytes: 4,
				Payload:       []byte("ping"),
				SentBytes:     4,
				Response:      []byte("pong"),
			},
			{
				Index:         2,
				LocalAddress:  "127.0.0.1:7000",
				RemoteAddress: "127.0.0.1:55002",
				AcceptedAt:    acceptedAt.Add(time.Second),
				ReceivedBytes: 5,
				Payload:       []byte("hello"),
			},
		},
	}
}
