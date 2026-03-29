package httpstate

import (
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func TestJarMatchesDomainAndPath(t *testing.T) {
	jar := NewJar()
	jar.ImportPersistentCookies([]domain.Cookie{
		{Name: "root", Value: "1", Domain: "example.com", Path: "/"},
		{Name: "api", Value: "2", Domain: "example.com", Path: "/api"},
		{Name: "hostonly", Value: "3", Domain: "api.example.com", Path: "/", HostOnly: true},
	})

	target, err := url.Parse("https://api.example.com/api/v1")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	cookies := jar.Cookies(target)
	if len(cookies) != 3 {
		t.Fatalf("len(Cookies) = %d, want 3", len(cookies))
	}
	if cookies[0].Name != "api" {
		t.Fatalf("Cookies[0].Name = %q, want path-specific cookie first", cookies[0].Name)
	}
}

func TestCookieJarSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cookies.json")
	jar := NewJar()
	jar.ImportPersistentCookies([]domain.Cookie{
		{
			Name:     "session",
			Value:    "abc123",
			Domain:   "example.com",
			Path:     "/",
			HTTPOnly: true,
			Expires:  time.Date(2026, 3, 30, 0, 0, 0, 0, time.UTC),
		},
	})

	if err := SaveCookieJar(path, jar); err != nil {
		t.Fatalf("SaveCookieJar returned error: %v", err)
	}

	loaded, err := LoadCookieJar(path)
	if err != nil {
		t.Fatalf("LoadCookieJar returned error: %v", err)
	}

	target, err := url.Parse("https://example.com/")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	cookies := loaded.Cookies(target)
	if len(cookies) != 1 || cookies[0].Name != "session" || cookies[0].Value != "abc123" {
		t.Fatalf("Cookies = %#v, want saved session cookie", cookies)
	}
}

func TestSessionSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	jar := NewJar()
	jar.ImportPersistentCookies([]domain.Cookie{
		{Name: "session", Value: "abc123", Domain: "example.com", Path: "/"},
	})

	if err := SaveSession(path, Session{
		BasicAuth:   "user:pass",
		BearerToken: "token",
	}, jar); err != nil {
		t.Fatalf("SaveSession returned error: %v", err)
	}

	session, loadedJar, err := LoadSession(path)
	if err != nil {
		t.Fatalf("LoadSession returned error: %v", err)
	}
	if session.BasicAuth != "user:pass" || session.BearerToken != "token" {
		t.Fatalf("session = %#v, want auth fields", session)
	}

	target, err := url.Parse("https://example.com/")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	cookies := loadedJar.Cookies(target)
	if len(cookies) != 1 || cookies[0].Name != "session" {
		t.Fatalf("Cookies = %#v, want session cookie from saved session", cookies)
	}
}
