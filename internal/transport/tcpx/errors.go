package tcpx

import (
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/EternityPrince/hgx/internal/problem"
)

func classifyConnectError(err error) error {
	switch {
	case isCertificateValidationError(err):
		return problem.CertificateValidation("TLS certificate validation failed", err)
	case isTLSHandshakeError(err):
		return problem.TLSHandshake("TLS handshake failed", err)
	case isTimeoutError(err):
		return problem.ConnectTimeout("connection timed out", err)
	default:
		return fmt.Errorf("connect to tcp address: %w", err)
	}
}

func classifyWriteError(err error) error {
	if isTimeoutError(err) {
		return problem.WriteTimeout("write timed out", err)
	}
	return fmt.Errorf("write to tcp connection: %w", err)
}

func classifyReadError(err error) error {
	if isTimeoutError(err) {
		return problem.ReadTimeout("read timed out", err)
	}
	return fmt.Errorf("read from tcp connection: %w", err)
}

func isTimeoutError(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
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
