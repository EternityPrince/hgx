package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/EternityPrince/hgx/internal/domain"
)

type multiValue []string

func (m *multiValue) String() string {
	return strings.Join(*m, ",")
}

func (m *multiValue) Set(value string) error {
	*m = append(*m, value)
	return nil
}

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func parseOutputFormat(raw string) (domain.OutputFormat, error) {
	switch strings.ToLower(raw) {
	case "text":
		return domain.OutputFormatText, nil
	case "json":
		return domain.OutputFormatJSON, nil
	default:
		return "", fmt.Errorf("unsupported output format: %s", raw)
	}
}

func parseHeaders(values []string) ([]domain.Header, error) {
	headers := make([]domain.Header, 0, len(values))

	for _, raw := range values {
		key, value, ok := strings.Cut(raw, ":")
		if !ok {
			return nil, fmt.Errorf("invalid header %q: expected Key:Value", raw)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		if key == "" {
			return nil, fmt.Errorf("invalid header %q: empty header name", raw)
		}

		headers = append(headers, domain.Header{
			Key:   key,
			Value: value,
		})
	}

	return headers, nil
}

func parseQueryParams(values []string) ([]domain.QueryParam, error) {
	params := make([]domain.QueryParam, 0, len(values))

	for _, raw := range values {
		key, value, ok := strings.Cut(raw, "=")
		if !ok {
			return nil, fmt.Errorf("invalid query parameter %q: expected key=value", raw)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		if key == "" {
			return nil, fmt.Errorf("invalid query parameter %q: empty key", raw)
		}

		params = append(params, domain.QueryParam{
			Key:   key,
			Value: value,
		})
	}

	return params, nil
}

func parseCookies(values []string) ([]domain.Cookie, error) {
	cookies := make([]domain.Cookie, 0, len(values))

	for _, raw := range values {
		name, value, ok := strings.Cut(raw, "=")
		if !ok {
			return nil, fmt.Errorf("invalid cookie %q: expected name=value", raw)
		}

		name = strings.TrimSpace(name)
		value = strings.TrimSpace(value)

		if name == "" {
			return nil, fmt.Errorf("invalid cookie %q: empty cookie name", raw)
		}

		cookies = append(cookies, domain.Cookie{
			Name:  name,
			Value: value,
			Path:  "/",
		})
	}

	return cookies, nil
}

func hasHeader(headers []domain.Header, want string) bool {
	for _, h := range headers {
		if strings.EqualFold(h.Key, want) {
			return true
		}
	}
	return false
}

func countBodySources(data string, dataFile string, jsonBody string, stdin bool) int {
	count := 0

	if data != "" {
		count++
	}
	if dataFile != "" {
		count++
	}
	if jsonBody != "" {
		count++
	}
	if stdin {
		count++
	}

	return count
}
