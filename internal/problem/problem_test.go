package problem

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorRendering(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantText string
		wantKind Kind
	}{
		{
			name:     "new validation error",
			err:      Validation("http URL must not be empty"),
			wantText: "validation error: http URL must not be empty",
			wantKind: KindValidation,
		},
		{
			name:     "wrapped output write error",
			err:      OutputWrite("failed to write command output", errors.New("broken pipe")),
			wantText: "output write error: failed to write command output: broken pipe",
			wantKind: KindOutputWrite,
		},
		{
			name:     "wrapped certificate validation error",
			err:      CertificateValidation("TLS certificate validation failed", errors.New("x509: certificate signed by unknown authority")),
			wantText: "certificate validation error: TLS certificate validation failed: x509: certificate signed by unknown authority",
			wantKind: KindCertificateValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.wantText {
				t.Fatalf("Error() = %q, want %q", tt.err.Error(), tt.wantText)
			}
			if KindOf(tt.err) != tt.wantKind {
				t.Fatalf("KindOf(err) = %q, want %q", KindOf(tt.err), tt.wantKind)
			}
		})
	}
}

func TestKindOfWrappedError(t *testing.T) {
	err := fmt.Errorf("outer: %w", Validation("basic auth must be in user:pass form"))

	if KindOf(err) != KindValidation {
		t.Fatalf("KindOf(err) = %q, want %q", KindOf(err), KindValidation)
	}
}
