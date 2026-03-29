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

func TestWriteHTTPResultTextOutput(t *testing.T) {
	var out bytes.Buffer

	err := WriteHTTPResult(&out, sampleHTTPResult([]byte(`{"name":"hgx"}`)), domain.OutputOptions{
		Format:       domain.OutputFormatText,
		Pretty:       true,
		Verbose:      true,
		IncludeMeta:  true,
		DumpRequest:  true,
		DumpResponse: true,
	}, true)
	if err != nil {
		t.Fatalf("WriteHTTPResult returned error: %v", err)
	}

	got := out.String()
	for _, want := range []string{
		"HTTP/1.1 200 OK",
		"Meta",
		"FinalURL https://example.com/final",
		"Duration 150ms",
		"BodyBytes 14",
		"TLS",
		"Version TLS 1.3",
		"Cipher TLS_AES_128_GCM_SHA256",
		"ServerName example.com",
		"Subject CN=example.com",
		"Issuer CN=Example CA",
		"ValidFrom 2026-03-20",
		"ValidUntil 2027-03-20",
		"Headers",
		"Body (14 bytes)",
		"Content-Type: application/json",
		"{\n  \"name\": \"hgx\"\n}",
		"Request",
		"GET /final HTTP/1.1",
		"Response",
		"HTTP/1.1 200 OK",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("output %q does not contain %q", got, want)
		}
	}
}

func TestWriteHTTPResultJSONOutput(t *testing.T) {
	var out bytes.Buffer

	err := WriteHTTPResult(&out, sampleHTTPResult([]byte("hello")), domain.OutputOptions{
		Format:       domain.OutputFormatJSON,
		Pretty:       true,
		IncludeMeta:  true,
		DumpRequest:  true,
		DumpResponse: true,
	}, true)
	if err != nil {
		t.Fatalf("WriteHTTPResult returned error: %v", err)
	}

	var payload struct {
		Status struct {
			Code int    `json:"code"`
			Text string `json:"text"`
		} `json:"status"`
		Proto   string `json:"proto"`
		Headers []struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"headers"`
		Body struct {
			Encoding string `json:"encoding"`
			Size     int    `json:"size"`
			Text     string `json:"text"`
		} `json:"body"`
		Meta struct {
			Duration string `json:"duration"`
			FinalURL string `json:"final_url"`
		} `json:"meta"`
		TLS struct {
			Version     string `json:"version"`
			CipherSuite string `json:"cipher_suite"`
			ServerName  string `json:"server_name"`
			PeerSubject string `json:"peer_subject"`
			PeerIssuer  string `json:"peer_issuer"`
			ValidFrom   string `json:"valid_from"`
			ValidUntil  string `json:"valid_until"`
		} `json:"tls"`
		Raw struct {
			Request  string `json:"request"`
			Response string `json:"response"`
		} `json:"raw"`
	}

	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}

	if payload.Status.Code != 200 || payload.Status.Text != "200 OK" {
		t.Fatalf("status = %#v, want 200/200 OK", payload.Status)
	}
	if payload.Proto != "HTTP/1.1" {
		t.Fatalf("Proto = %q, want %q", payload.Proto, "HTTP/1.1")
	}
	if len(payload.Headers) == 0 {
		t.Fatal("Headers must not be empty")
	}
	if payload.Body.Encoding != "utf-8" || payload.Body.Text != "hello" || payload.Body.Size != 5 {
		t.Fatalf("Body = %#v, want utf-8 text body", payload.Body)
	}
	if payload.Meta.Duration != "150ms" || payload.Meta.FinalURL != "https://example.com/final" {
		t.Fatalf("Meta = %#v, want duration/final_url", payload.Meta)
	}
	if payload.TLS.Version != "TLS 1.3" || payload.TLS.ServerName != "example.com" {
		t.Fatalf("TLS = %#v, want populated TLS summary", payload.TLS)
	}
	if !strings.Contains(payload.Raw.Request, "GET /final HTTP/1.1") || !strings.Contains(payload.Raw.Response, "HTTP/1.1 200 OK") {
		t.Fatalf("Raw = %#v, want request/response dumps", payload.Raw)
	}
}

func TestWriteHTTPResultJSONBinaryBodyUsesBase64(t *testing.T) {
	var out bytes.Buffer

	err := WriteHTTPResult(&out, sampleHTTPResult([]byte{0xff, 0x00, 0x01}), domain.OutputOptions{
		Format: domain.OutputFormatJSON,
		Pretty: false,
	}, false)
	if err != nil {
		t.Fatalf("WriteHTTPResult returned error: %v", err)
	}

	var payload struct {
		Body struct {
			Encoding string `json:"encoding"`
			Size     int    `json:"size"`
			Base64   string `json:"base64"`
		} `json:"body"`
	}

	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}

	if payload.Body.Encoding != "base64" || payload.Body.Size != 3 || payload.Body.Base64 == "" {
		t.Fatalf("Body = %#v, want base64 representation", payload.Body)
	}
}

func TestWriteHTTPResultJSONOmitsTLSWithoutFlag(t *testing.T) {
	var out bytes.Buffer

	err := WriteHTTPResult(&out, sampleHTTPResult([]byte("hello")), domain.OutputOptions{
		Format: domain.OutputFormatJSON,
		Pretty: false,
	}, false)
	if err != nil {
		t.Fatalf("WriteHTTPResult returned error: %v", err)
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}

	if _, ok := payload["tls"]; ok {
		t.Fatalf("JSON payload unexpectedly contains tls field: %s", out.String())
	}
}

func TestWriteHTTPResultToFile(t *testing.T) {
	tempFile := filepath.Join(t.TempDir(), "http-output.txt")
	var stdout bytes.Buffer

	err := WriteHTTPResult(&stdout, sampleHTTPResult([]byte("saved")), domain.OutputOptions{
		Format:     domain.OutputFormatText,
		OutputFile: tempFile,
		Pretty:     true,
	}, false)
	if err != nil {
		t.Fatalf("WriteHTTPResult returned error: %v", err)
	}

	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty output when writing to file", stdout.String())
	}

	data, err := os.ReadFile(tempFile)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if !strings.Contains(string(data), "HTTP/1.1 200 OK") {
		t.Fatalf("file output = %q, want HTTP response text", string(data))
	}
}

func TestWriteHTTPResultDoesNotEmitANSIOnNonTTY(t *testing.T) {
	var out bytes.Buffer

	err := WriteHTTPResult(&out, sampleHTTPResult([]byte("plain")), domain.OutputOptions{
		Format: domain.OutputFormatText,
		Pretty: true,
	}, false)
	if err != nil {
		t.Fatalf("WriteHTTPResult returned error: %v", err)
	}

	if strings.Contains(out.String(), "\x1b[") {
		t.Fatalf("output contains ANSI escape sequence: %q", out.String())
	}
}

func sampleHTTPResult(body []byte) domain.HTTPResult {
	return domain.HTTPResult{
		StatusCode: 200,
		Status:     "200 OK",
		Proto:      "HTTP/1.1",
		Headers: []domain.Header{
			{Key: "X-Test", Value: "1"},
			{Key: "Content-Type", Value: "application/json"},
		},
		Body:         body,
		Duration:     150 * time.Millisecond,
		FinalURL:     "https://example.com/final",
		RequestDump:  []byte("GET /final HTTP/1.1\r\nHost: example.com\r\n\r\n"),
		ResponseDump: []byte("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n\r\n" + string(body)),
		TLS: &domain.TLSInfo{
			Version:     "TLS 1.3",
			CipherSuite: "TLS_AES_128_GCM_SHA256",
			ServerName:  "example.com",
			PeerSubject: "CN=example.com",
			PeerIssuer:  "CN=Example CA",
			ValidFrom:   time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC),
			ValidUntil:  time.Date(2027, 3, 20, 0, 0, 0, 0, time.UTC),
		},
	}
}
