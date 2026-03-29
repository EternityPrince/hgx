package httpclient

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func TestExecuteHTTPFollowRedirectsCapturesFinalURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/final", http.StatusFound)
		case "/final":
			_, _ = w.Write([]byte("ok"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	result, err := Execute(domain.HTTPCommand{
		Method:          "GET",
		URL:             server.URL + "/redirect",
		Timeout:         2 * time.Second,
		FollowRedirects: true,
		Body:            domain.BodyInput{Kind: domain.BodyInputNone},
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if result.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want %d", result.StatusCode, http.StatusOK)
	}
	if result.FinalURL != server.URL+"/final" {
		t.Fatalf("FinalURL = %q, want %q", result.FinalURL, server.URL+"/final")
	}
	if string(result.Body) != "ok" {
		t.Fatalf("Body = %q, want %q", string(result.Body), "ok")
	}
}

func TestExecuteHTTPDoesNotFollowRedirectsByDefault(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/final", http.StatusFound)
	}))
	defer server.Close()

	result, err := Execute(domain.HTTPCommand{
		Method:  "GET",
		URL:     server.URL + "/redirect",
		Timeout: 2 * time.Second,
		Body:    domain.BodyInput{Kind: domain.BodyInputNone},
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if result.StatusCode != http.StatusFound {
		t.Fatalf("StatusCode = %d, want %d", result.StatusCode, http.StatusFound)
	}
	if result.FinalURL != server.URL+"/redirect" {
		t.Fatalf("FinalURL = %q, want %q", result.FinalURL, server.URL+"/redirect")
	}
}
