package httpclient

import (
	"crypto/x509"
	"errors"
	"testing"

	"github.com/EternityPrince/hgx/internal/problem"
)

func TestClassifyExecutionError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantKind problem.Kind
	}{
		{
			name:     "connect timeout",
			err:      timeoutError{},
			wantKind: problem.KindConnectTimeout,
		},
		{
			name:     "certificate validation",
			err:      x509.UnknownAuthorityError{},
			wantKind: problem.KindCertificateValidation,
		},
		{
			name:     "tls handshake",
			err:      errors.New("remote error: tls: handshake failure"),
			wantKind: problem.KindTLSHandshake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyExecutionError(tt.err)
			if problem.KindOf(got) != tt.wantKind {
				t.Fatalf("KindOf(got) = %q, want %q", problem.KindOf(got), tt.wantKind)
			}
		})
	}
}

func TestClassifyReadError(t *testing.T) {
	got := classifyReadError(timeoutError{})

	if problem.KindOf(got) != problem.KindReadTimeout {
		t.Fatalf("KindOf(got) = %q, want %q", problem.KindOf(got), problem.KindReadTimeout)
	}
}

type timeoutError struct{}

func (timeoutError) Error() string   { return "timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }
