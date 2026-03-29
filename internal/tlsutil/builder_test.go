package tlsutil

import (
	"crypto/tls"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func TestParseVersion(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    uint16
		wantErr string
	}{
		{name: "empty", raw: "", want: 0},
		{name: "tls 1.2", raw: "1.2", want: tls.VersionTLS12},
		{name: "prefixed tls 1.3", raw: "TLS1.3", want: tls.VersionTLS13},
		{
			name:    "invalid version",
			raw:     "ssl3",
			wantErr: `validation error: unsupported TLS version "ssl3"; expected one of 1.0, 1.1, 1.2, 1.3`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseVersion(tt.raw)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ParseVersion returned error: %v", err)
				}
				if got != tt.want {
					t.Fatalf("ParseVersion(%q) = %v, want %v", tt.raw, got, tt.want)
				}
				return
			}

			if err == nil {
				t.Fatal("ParseVersion succeeded, want error")
			}
			if err.Error() != tt.wantErr {
				t.Fatalf("error = %q, want %q", err.Error(), tt.wantErr)
			}
			if problem.KindOf(err) != problem.KindValidation {
				t.Fatalf("KindOf(err) = %q, want %q", problem.KindOf(err), problem.KindValidation)
			}
		})
	}
}

func TestBuildConfigAppliesVersionsAndServerName(t *testing.T) {
	cfg, err := BuildConfig(domain.TLSOptions{
		Insecure:   true,
		ServerName: " example.com:443 ",
		MinVersion: "1.2",
		MaxVersion: "1.3",
	}, "ignored.invalid:8443")
	if err != nil {
		t.Fatalf("BuildConfig returned error: %v", err)
	}

	if !cfg.InsecureSkipVerify {
		t.Fatal("InsecureSkipVerify = false, want true")
	}
	if cfg.ServerName != "example.com" {
		t.Fatalf("ServerName = %q, want %q", cfg.ServerName, "example.com")
	}
	if cfg.MinVersion != tls.VersionTLS12 {
		t.Fatalf("MinVersion = %v, want %v", cfg.MinVersion, tls.VersionTLS12)
	}
	if cfg.MaxVersion != tls.VersionTLS13 {
		t.Fatalf("MaxVersion = %v, want %v", cfg.MaxVersion, tls.VersionTLS13)
	}
}

func TestBuildConfigUsesFallbackServerNameFromAddress(t *testing.T) {
	cfg, err := BuildConfig(domain.TLSOptions{}, " api.example.com:8443 ")
	if err != nil {
		t.Fatalf("BuildConfig returned error: %v", err)
	}

	if cfg.ServerName != "api.example.com" {
		t.Fatalf("ServerName = %q, want %q", cfg.ServerName, "api.example.com")
	}
}

func TestBuildConfigRejectsInvalidVersionRange(t *testing.T) {
	_, err := BuildConfig(domain.TLSOptions{
		MinVersion: "1.3",
		MaxVersion: "1.2",
	}, "example.com:443")
	if err == nil {
		t.Fatal("BuildConfig succeeded, want error")
	}

	want := "validation error: tls-min must be less than or equal to tls-max"
	if err.Error() != want {
		t.Fatalf("error = %q, want %q", err.Error(), want)
	}
}

func TestBuildConfigCAAndCertErrorPaths(t *testing.T) {
	tmpDir := t.TempDir()

	invalidCA := filepath.Join(tmpDir, "invalid-ca.pem")
	if err := os.WriteFile(invalidCA, []byte("not a certificate"), 0o600); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	tests := []struct {
		name     string
		opts     domain.TLSOptions
		wantKind problem.Kind
		wantText string
	}{
		{
			name:     "missing ca file",
			opts:     domain.TLSOptions{CAFile: filepath.Join(tmpDir, "missing-ca.pem")},
			wantKind: problem.KindInput,
			wantText: `could not read CA file`,
		},
		{
			name:     "invalid ca file",
			opts:     domain.TLSOptions{CAFile: invalidCA},
			wantKind: problem.KindInput,
			wantText: `does not contain any valid certificates`,
		},
		{
			name: "missing cert and key files",
			opts: domain.TLSOptions{
				CertFile: filepath.Join(tmpDir, "missing-cert.pem"),
				KeyFile:  filepath.Join(tmpDir, "missing-key.pem"),
			},
			wantKind: problem.KindInput,
			wantText: `could not load client certificate`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := BuildConfig(tt.opts, "example.com:443")
			if err == nil {
				t.Fatal("BuildConfig succeeded, want error")
			}
			if problem.KindOf(err) != tt.wantKind {
				t.Fatalf("KindOf(err) = %q, want %q", problem.KindOf(err), tt.wantKind)
			}
			if !strings.Contains(err.Error(), tt.wantText) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tt.wantText)
			}
		})
	}
}

func TestValidateServerOptions(t *testing.T) {
	tests := []struct {
		name    string
		opts    domain.TLSOptions
		wantErr string
	}{
		{
			name: "valid",
			opts: domain.TLSOptions{
				Enabled:  true,
				CertFile: "server.pem",
				KeyFile:  "server.key",
			},
		},
		{
			name: "insecure unsupported",
			opts: domain.TLSOptions{
				Enabled:  true,
				Insecure: true,
				CertFile: "server.pem",
				KeyFile:  "server.key",
			},
			wantErr: "validation error: listen TLS does not support --insecure",
		},
		{
			name: "server name unsupported",
			opts: domain.TLSOptions{
				Enabled:    true,
				ServerName: "example.com",
				CertFile:   "server.pem",
				KeyFile:    "server.key",
			},
			wantErr: "validation error: listen TLS does not support --server-name",
		},
		{
			name: "missing cert and key",
			opts: domain.TLSOptions{
				Enabled: true,
			},
			wantErr: "validation error: listen TLS requires --cert and --key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateServerOptions(tt.opts)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateServerOptions returned error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("ValidateServerOptions succeeded, want error")
			}
			if err.Error() != tt.wantErr {
				t.Fatalf("error = %q, want %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestBuildServerConfigErrorPaths(t *testing.T) {
	tmpDir := t.TempDir()

	_, err := BuildServerConfig(domain.TLSOptions{
		Enabled:  true,
		CertFile: filepath.Join(tmpDir, "missing-cert.pem"),
		KeyFile:  filepath.Join(tmpDir, "missing-key.pem"),
	})
	if err == nil {
		t.Fatal("BuildServerConfig succeeded, want error")
	}
	if problem.KindOf(err) != problem.KindInput {
		t.Fatalf("KindOf(err) = %q, want %q", problem.KindOf(err), problem.KindInput)
	}
	if !strings.Contains(err.Error(), "could not load server certificate") {
		t.Fatalf("error = %q, want server certificate load failure", err.Error())
	}
}
