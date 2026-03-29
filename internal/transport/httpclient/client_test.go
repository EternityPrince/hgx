package httpclient

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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

func TestExecuteHTTPFormMultipart(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "payload.txt")
	if err := os.WriteFile(filePath, []byte("hello from file"), 0o600); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Method = %q, want %q", r.Method, http.MethodPost)
		}
		if got := r.Header.Get("Content-Type"); !strings.HasPrefix(got, "multipart/form-data") {
			t.Errorf("Content-Type = %q, want multipart/form-data", got)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("ParseMultipartForm returned error: %v", err)
		}

		file, header, err := r.FormFile("upload")
		if err != nil {
			t.Fatalf("FormFile returned error: %v", err)
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			t.Fatalf("ReadAll(file) returned error: %v", err)
		}

		if r.FormValue("note") != "hi" {
			t.Errorf("FormValue(note) = %q, want %q", r.FormValue("note"), "hi")
		}
		if header.Filename != "payload.txt" {
			t.Errorf("Filename = %q, want %q", header.Filename, "payload.txt")
		}
		if string(data) != "hello from file" {
			t.Errorf("Uploaded body = %q, want file contents", string(data))
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	result, err := Execute(domain.HTTPCommand{
		Method:  "POST",
		URL:     server.URL,
		Timeout: 2 * time.Second,
		Body:    domain.BodyInput{Kind: domain.BodyInputNone},
		Form: domain.HTTPForm{
			Enabled: true,
			Fields: []domain.HTTPFormField{
				{Name: "note", Value: "hi"},
			},
			Files: []domain.HTTPFormFile{
				{Name: "upload", Path: filePath},
			},
		},
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if result.StatusCode != http.StatusNoContent {
		t.Fatalf("StatusCode = %d, want %d", result.StatusCode, http.StatusNoContent)
	}
}

func TestExecuteHTTPCookieJarPersistsCookies(t *testing.T) {
	var seenCookie string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie("session"); err == nil {
			seenCookie = cookie.Value
		}
		if seenCookie == "" {
			http.SetCookie(w, &http.Cookie{
				Name:     "session",
				Value:    "abc123",
				Path:     "/",
				HttpOnly: true,
			})
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	jarPath := filepath.Join(t.TempDir(), "cookies.json")

	_, err := Execute(domain.HTTPCommand{
		Method:        "GET",
		URL:           server.URL,
		Timeout:       2 * time.Second,
		Body:          domain.BodyInput{Kind: domain.BodyInputNone},
		CookieJarFile: jarPath,
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("first Execute returned error: %v", err)
	}

	result, err := Execute(domain.HTTPCommand{
		Method:        "GET",
		URL:           server.URL,
		Timeout:       2 * time.Second,
		Body:          domain.BodyInput{Kind: domain.BodyInputNone},
		CookieJarFile: jarPath,
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("second Execute returned error: %v", err)
	}

	if seenCookie != "abc123" {
		t.Fatalf("seenCookie = %q, want %q", seenCookie, "abc123")
	}
	if len(result.Cookies) != 1 || result.Cookies[0].Name != "session" || result.Cookies[0].Value != "abc123" {
		t.Fatalf("result.Cookies = %#v, want active session cookie", result.Cookies)
	}
}

func TestExecuteHTTPSessionPersistsAuthAndCookies(t *testing.T) {
	sessionPath := filepath.Join(t.TempDir(), "session.json")
	var authHeader string
	var seenCookie string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		if cookie, err := r.Cookie("session"); err == nil {
			seenCookie = cookie.Value
		}
		if seenCookie == "" {
			http.SetCookie(w, &http.Cookie{
				Name:     "session",
				Value:    "abc123",
				Path:     "/",
				HttpOnly: true,
			})
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	_, err := Execute(domain.HTTPCommand{
		Method:      "GET",
		URL:         server.URL,
		Timeout:     2 * time.Second,
		Body:        domain.BodyInput{Kind: domain.BodyInputNone},
		BearerToken: "token123",
		SessionFile: sessionPath,
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("first Execute returned error: %v", err)
	}

	authHeader = ""
	seenCookie = ""

	result, err := Execute(domain.HTTPCommand{
		Method:      "GET",
		URL:         server.URL,
		Timeout:     2 * time.Second,
		Body:        domain.BodyInput{Kind: domain.BodyInputNone},
		SessionFile: sessionPath,
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("second Execute returned error: %v", err)
	}

	if authHeader != "Bearer token123" {
		t.Fatalf("Authorization = %q, want %q", authHeader, "Bearer token123")
	}
	if seenCookie != "abc123" {
		t.Fatalf("seenCookie = %q, want %q", seenCookie, "abc123")
	}
	if len(result.Cookies) != 1 || result.Cookies[0].Name != "session" {
		t.Fatalf("result.Cookies = %#v, want persisted session cookie", result.Cookies)
	}
}
