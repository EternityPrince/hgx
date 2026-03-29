package listenx

import (
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"syscall"

	"github.com/EternityPrince/hgx/internal/problem"
)

func isTimeoutError(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func isClosedListenerError(err error) bool {
	return errors.Is(err, net.ErrClosed) || errors.Is(err, os.ErrClosed) || errors.Is(err, syscall.EINVAL)
}

func classifyHandshakeError(err error) error {
	switch {
	case isCertificateValidationError(err):
		return problem.CertificateValidation("TLS certificate validation failed", err)
	case isTLSHandshakeError(err):
		return problem.TLSHandshake("TLS handshake failed", err)
	case isTimeoutError(err):
		return problem.ReadTimeout("TLS handshake timed out", err)
	default:
		return fmt.Errorf("listen TLS handshake: %w", err)
	}
}

func isCertificateValidationError(err error) bool {
	var unknownAuthority x509.UnknownAuthorityError
	if errors.As(err, &unknownAuthority) {
		return true
	}

	var hostnameError x509.HostnameError
	if errors.As(err, &hostnameError) {
		return true
	}

	var invalidCert x509.CertificateInvalidError
	if errors.As(err, &invalidCert) {
		return true
	}

	var systemRoots x509.SystemRootsError
	return errors.As(err, &systemRoots)
}

func isTLSHandshakeError(err error) bool {
	if isCertificateValidationError(err) {
		return false
	}

	message := strings.ToLower(err.Error())
	return strings.Contains(message, "tls") || strings.Contains(message, "handshake")
}
