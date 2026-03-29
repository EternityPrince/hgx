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

func TestWriteTCPResultTextOutput(t *testing.T) {
	var out bytes.Buffer

	err := WriteTCPResult(&out, sampleTCPResult(), domain.OutputOptions{
		Format:      domain.OutputFormatText,
		Pretty:      true,
		Verbose:     true,
		IncludeMeta: true,
	}, true)
	if err != nil {
		t.Fatalf("WriteTCPResult returned error: %v", err)
	}

	got := out.String()
	for _, want := range []string{
		"Meta",
		"Address 127.0.0.1:9000",
		"Duration 25ms",
		"BytesSent 4",
		"BytesReceived 4",
		"TLS",
		"Version TLS 1.3",
		"Sent (4 bytes)",
		"ping",
		"Received (4 bytes)",
		"pong",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("output %q does not contain %q", got, want)
		}
	}
}

func TestWriteTCPResultHexOutput(t *testing.T) {
	var out bytes.Buffer

	err := WriteTCPResult(&out, sampleTCPResult(), domain.OutputOptions{
		Format: domain.OutputFormatText,
		Pretty: true,
		Hex:    true,
	}, false)
	if err != nil {
		t.Fatalf("WriteTCPResult returned error: %v", err)
	}

	got := out.String()
	if !strings.Contains(got, "00000000") || !strings.Contains(got, "70 69 6e 67") || !strings.Contains(got, "70 6f 6e 67") {
		t.Fatalf("hex output = %q, want hexdump for sent/received payloads", got)
	}
}

func TestWriteTCPResultJSONOutput(t *testing.T) {
	var out bytes.Buffer

	err := WriteTCPResult(&out, sampleTCPResult(), domain.OutputOptions{
		Format:      domain.OutputFormatJSON,
		Pretty:      true,
		Hex:         true,
		IncludeMeta: true,
	}, true)
	if err != nil {
		t.Fatalf("WriteTCPResult returned error: %v", err)
	}

	var payload struct {
		Address string `json:"address"`
		Sent    struct {
			Encoding string `json:"encoding"`
			Size     int    `json:"size"`
			Hex      string `json:"hex"`
		} `json:"sent"`
		Received struct {
			Encoding string `json:"encoding"`
			Size     int    `json:"size"`
			Hex      string `json:"hex"`
		} `json:"received"`
		Meta struct {
			Duration      string `json:"duration"`
			BytesSent     int    `json:"bytes_sent"`
			BytesReceived int    `json:"bytes_received"`
		} `json:"meta"`
		TLS struct {
			Version string `json:"version"`
		} `json:"tls"`
	}

	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}

	if payload.Address != "127.0.0.1:9000" {
		t.Fatalf("Address = %q, want %q", payload.Address, "127.0.0.1:9000")
	}
	if payload.Sent.Encoding != "hex" || payload.Sent.Hex == "" || payload.Sent.Size != 4 {
		t.Fatalf("Sent = %#v, want hex payload", payload.Sent)
	}
	if payload.Received.Encoding != "hex" || payload.Received.Hex == "" || payload.Received.Size != 4 {
		t.Fatalf("Received = %#v, want hex payload", payload.Received)
	}
	if payload.Meta.Duration != "25ms" {
		t.Fatalf("Meta.Duration = %q, want %q", payload.Meta.Duration, "25ms")
	}
	if payload.Meta.BytesSent != 4 || payload.Meta.BytesReceived != 4 {
		t.Fatalf("Meta = %#v, want bytes sent/received", payload.Meta)
	}
	if payload.TLS.Version != "TLS 1.3" {
		t.Fatalf("TLS.Version = %q, want %q", payload.TLS.Version, "TLS 1.3")
	}
}

func TestWriteTCPResultJSONOmitsTLSWithoutFlag(t *testing.T) {
	var out bytes.Buffer

	err := WriteTCPResult(&out, sampleTCPResult(), domain.OutputOptions{
		Format: domain.OutputFormatJSON,
		Pretty: false,
	}, false)
	if err != nil {
		t.Fatalf("WriteTCPResult returned error: %v", err)
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}

	if _, ok := payload["tls"]; ok {
		t.Fatalf("JSON payload unexpectedly contains tls field: %s", out.String())
	}
}

func TestWriteTCPResultToFile(t *testing.T) {
	tempFile := filepath.Join(t.TempDir(), "tcp-output.txt")
	var stdout bytes.Buffer

	err := WriteTCPResult(&stdout, sampleTCPResult(), domain.OutputOptions{
		Format:     domain.OutputFormatText,
		OutputFile: tempFile,
		Pretty:     false,
	}, false)
	if err != nil {
		t.Fatalf("WriteTCPResult returned error: %v", err)
	}

	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty output when writing to file", stdout.String())
	}

	data, err := os.ReadFile(tempFile)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if !strings.Contains(string(data), "Received (4 bytes)") {
		t.Fatalf("file output = %q, want TCP response text", string(data))
	}
}

func sampleTCPResult() domain.TCPResult {
	return domain.TCPResult{
		Address:  "127.0.0.1:9000",
		Sent:     []byte("ping"),
		Received: []byte("pong"),
		Duration: 25 * time.Millisecond,
		TLS: &domain.TLSInfo{
			Version:     "TLS 1.3",
			CipherSuite: "TLS_AES_128_GCM_SHA256",
			ServerName:  "example.com",
		},
	}
}
