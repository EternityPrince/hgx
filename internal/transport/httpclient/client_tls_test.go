package httpclient

import (
	"bytes"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func TestExecuteHTTPSWithCAFileAndTLSInfo(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("secure"))
	}))
	defer server.Close()

	caFile := writeServerCertificate(t, server)

	result, err := Execute(domain.HTTPCommand{
		Method:  "GET",
		URL:     server.URL,
		Timeout: 2 * time.Second,
		Body:    domain.BodyInput{Kind: domain.BodyInputNone},
		TLS: domain.TLSOptions{
			CAFile:     caFile,
			MinVersion: "1.2",
			MaxVersion: "1.3",
		},
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if result.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want %d", result.StatusCode, http.StatusOK)
	}
	if result.TLS == nil {
		t.Fatal("TLS = nil, want summary")
	}
	if result.TLS.Version == "" {
		t.Fatal("TLS.Version is empty")
	}
	if result.TLS.CipherSuite == "" {
		t.Fatal("TLS.CipherSuite is empty")
	}
	if result.TLS.ServerName == "" {
		t.Fatal("TLS.ServerName is empty")
	}
	if result.TLS.PeerSubject == "" {
		t.Fatal("TLS.PeerSubject is empty")
	}
	if result.TLS.PeerIssuer == "" {
		t.Fatal("TLS.PeerIssuer is empty")
	}
	if result.TLS.ValidFrom.IsZero() || result.TLS.ValidUntil.IsZero() {
		t.Fatal("TLS validity dates must be populated")
	}
}

func TestExecuteHTTPSWithInsecure(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("secure"))
	}))
	defer server.Close()

	result, err := Execute(domain.HTTPCommand{
		Method:  "GET",
		URL:     server.URL,
		Timeout: 2 * time.Second,
		Body:    domain.BodyInput{Kind: domain.BodyInputNone},
		TLS: domain.TLSOptions{
			Insecure: true,
		},
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if result.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want %d", result.StatusCode, http.StatusOK)
	}
	if result.TLS == nil {
		t.Fatal("TLS = nil, want summary")
	}
}

func TestExecuteHTTPSWithServerNameOverride(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("override"))
	}))
	defer server.Close()

	caFile := writeServerCertificate(t, server)

	result, err := Execute(domain.HTTPCommand{
		Method:  "GET",
		URL:     server.URL,
		Timeout: 2 * time.Second,
		Body:    domain.BodyInput{Kind: domain.BodyInputNone},
		TLS: domain.TLSOptions{
			CAFile:     caFile,
			ServerName: "example.com",
		},
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if result.TLS == nil {
		t.Fatal("TLS = nil, want summary")
	}
	if result.TLS.ServerName != "example.com" {
		t.Fatalf("TLS.ServerName = %q, want %q", result.TLS.ServerName, "example.com")
	}
}

func writeServerCertificate(t *testing.T, server *httptest.Server) string {
	t.Helper()

	certFile := filepath.Join(t.TempDir(), "server-ca.pem")
	pemData := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: server.Certificate().Raw,
	})

	if err := os.WriteFile(certFile, pemData, 0o600); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	return certFile
}
