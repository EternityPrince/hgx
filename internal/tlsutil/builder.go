package tlsutil

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func ValidateOptions(opts domain.TLSOptions) error {
	if _, _, err := resolveVersions(opts.MinVersion, opts.MaxVersion); err != nil {
		return err
	}

	if (opts.CertFile == "") != (opts.KeyFile == "") {
		return problem.Validation("client certificate and key must be provided together")
	}

	return nil
}

func ValidateServerOptions(opts domain.TLSOptions) error {
	if _, _, err := resolveVersions(opts.MinVersion, opts.MaxVersion); err != nil {
		return err
	}

	if opts.Insecure {
		return problem.Validation("listen TLS does not support --insecure")
	}
	if strings.TrimSpace(opts.ServerName) != "" {
		return problem.Validation("listen TLS does not support --server-name")
	}
	if (opts.CertFile == "") != (opts.KeyFile == "") {
		return problem.Validation("server certificate and key must be provided together")
	}
	if opts.Enabled && (opts.CertFile == "" || opts.KeyFile == "") {
		return problem.Validation("listen TLS requires --cert and --key")
	}

	return nil
}

func BuildConfig(opts domain.TLSOptions, targetHost string) (*tls.Config, error) {
	minVersion, maxVersion, err := resolveVersions(opts.MinVersion, opts.MaxVersion)
	if err != nil {
		return nil, err
	}

	if (opts.CertFile == "") != (opts.KeyFile == "") {
		return nil, problem.Validation("client certificate and key must be provided together")
	}

	cfg := &tls.Config{
		InsecureSkipVerify: opts.Insecure,
		ServerName:         NormalizeServerName(opts.ServerName, targetHost),
		MinVersion:         minVersion,
		MaxVersion:         maxVersion,
	}

	if opts.CAFile != "" {
		rootCAs, err := loadRootCAs(opts.CAFile)
		if err != nil {
			return nil, err
		}
		cfg.RootCAs = rootCAs
	}

	if opts.CertFile != "" {
		certificate, err := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
		if err != nil {
			return nil, problem.Input(fmt.Sprintf("could not load client certificate %q and key %q: %v", opts.CertFile, opts.KeyFile, err))
		}
		cfg.Certificates = []tls.Certificate{certificate}
	}

	return cfg, nil
}

func BuildServerConfig(opts domain.TLSOptions) (*tls.Config, error) {
	if err := ValidateServerOptions(opts); err != nil {
		return nil, err
	}

	minVersion, maxVersion, err := resolveVersions(opts.MinVersion, opts.MaxVersion)
	if err != nil {
		return nil, err
	}

	certificate, err := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
	if err != nil {
		return nil, problem.Input(fmt.Sprintf("could not load server certificate %q and key %q: %v", opts.CertFile, opts.KeyFile, err))
	}

	cfg := &tls.Config{
		Certificates: []tls.Certificate{certificate},
		MinVersion:   minVersion,
		MaxVersion:   maxVersion,
	}

	if opts.CAFile != "" {
		clientCAs, err := loadRootCAs(opts.CAFile)
		if err != nil {
			return nil, err
		}
		cfg.ClientCAs = clientCAs
		cfg.ClientAuth = tls.RequireAndVerifyClientCert
	}

	return cfg, nil
}

func ParseVersion(raw string) (uint16, error) {
	switch normalizeVersion(raw) {
	case "":
		return 0, nil
	case "1.0":
		return tls.VersionTLS10, nil
	case "1.1":
		return tls.VersionTLS11, nil
	case "1.2":
		return tls.VersionTLS12, nil
	case "1.3":
		return tls.VersionTLS13, nil
	default:
		return 0, problem.Validation(fmt.Sprintf("unsupported TLS version %q; expected one of 1.0, 1.1, 1.2, 1.3", raw))
	}
}

func NormalizeServerName(explicit, targetHost string) string {
	if strings.TrimSpace(explicit) != "" {
		return normalizeHost(strings.TrimSpace(explicit))
	}
	return normalizeHost(targetHost)
}

func resolveVersions(minRaw, maxRaw string) (uint16, uint16, error) {
	minVersion, err := ParseVersion(minRaw)
	if err != nil {
		return 0, 0, err
	}

	maxVersion, err := ParseVersion(maxRaw)
	if err != nil {
		return 0, 0, err
	}

	if minVersion != 0 && maxVersion != 0 && minVersion > maxVersion {
		return 0, 0, problem.Validation("tls-min must be less than or equal to tls-max")
	}

	return minVersion, maxVersion, nil
}

func normalizeVersion(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	value = strings.TrimPrefix(value, "tls")
	value = strings.TrimPrefix(value, "v")
	return value
}

func normalizeHost(raw string) string {
	host := strings.TrimSpace(raw)
	if host == "" {
		return ""
	}

	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		return strings.Trim(host, "[]")
	}

	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		return strings.Trim(parsedHost, "[]")
	}

	return strings.Trim(host, "[]")
}

func loadRootCAs(path string) (*x509.CertPool, error) {
	pemData, err := os.ReadFile(path)
	if err != nil {
		return nil, problem.Input(fmt.Sprintf("could not read CA file %q: %v", path, err))
	}

	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}

	if ok := pool.AppendCertsFromPEM(pemData); !ok {
		return nil, problem.Input(fmt.Sprintf("CA file %q does not contain any valid certificates", path))
	}

	return pool, nil
}
