package cli

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

type httpRequestItems struct {
	headers       []domain.Header
	queryParams   []domain.QueryParam
	stringFields  map[string]string
	rawJSONFields map[string]any
	formFiles     []domain.HTTPFormFile
}

func parseHTTPPositionals(methodFlag string, rest []string) (method string, rawURL string, items []string, err error) {
	if len(rest) == 0 {
		return "", "", nil, fmt.Errorf("usage: hgx http [flags] [METHOD] <URL> [ITEM ...]")
	}

	if methodFlag != "" {
		if len(rest) >= 2 && looksLikeURL(rest[1]) {
			return "", "", nil, fmt.Errorf("use either positional METHOD or -X/--method, not both")
		}

		return strings.ToUpper(methodFlag), rest[0], rest[1:], nil
	}

	if len(rest) >= 2 && looksLikeURL(rest[1]) {
		return strings.ToUpper(rest[0]), rest[1], rest[2:], nil
	}

	return "", rest[0], rest[1:], nil
}

func parseHTTPRequestItems(values []string) (httpRequestItems, error) {
	result := httpRequestItems{
		stringFields:  make(map[string]string),
		rawJSONFields: make(map[string]any),
	}

	for _, raw := range values {
		switch {
		case hasQueryItem(raw):
			param, err := parseQueryItem(raw)
			if err != nil {
				return httpRequestItems{}, err
			}
			result.queryParams = append(result.queryParams, param)

		case hasRawJSONItem(raw):
			key, value, err := parseRawJSONItem(raw)
			if err != nil {
				return httpRequestItems{}, err
			}
			result.rawJSONFields[key] = value

		case hasStringJSONItem(raw):
			key, value, err := parseStringJSONItem(raw)
			if err != nil {
				return httpRequestItems{}, err
			}
			result.stringFields[key] = value

		case hasFormFileItem(raw):
			file, err := parseFormFileItem(raw)
			if err != nil {
				return httpRequestItems{}, err
			}
			result.formFiles = append(result.formFiles, file)

		case hasHeaderItem(raw):
			header, err := parseHeaderItem(raw)
			if err != nil {
				return httpRequestItems{}, err
			}
			result.headers = append(result.headers, header)

		default:
			return httpRequestItems{}, fmt.Errorf(
				"invalid request item %q: expected Header:Value, key==value, key=value, key:=json, or field@file",
				raw,
			)
		}
	}

	if len(result.stringFields) == 0 {
		result.stringFields = nil
	}
	if len(result.rawJSONFields) == 0 {
		result.rawJSONFields = nil
	}

	return result, nil
}

func (i httpRequestItems) hasBody() bool {
	return len(i.stringFields) > 0 || len(i.rawJSONFields) > 0 || len(i.formFiles) > 0
}

func (i httpRequestItems) hasRawJSONBody() bool {
	return len(i.rawJSONFields) > 0
}

func (i httpRequestItems) jsonBodyString() (string, error) {
	if len(i.stringFields) == 0 && len(i.rawJSONFields) == 0 {
		return "", nil
	}

	body := make(map[string]any, len(i.stringFields)+len(i.rawJSONFields))
	for key, value := range i.stringFields {
		body[key] = value
	}
	for key, value := range i.rawJSONFields {
		body[key] = value
	}

	data, err := json.Marshal(body)
	if err != nil {
		return "", problem.Validation(fmt.Sprintf("could not encode request item body as JSON: %v", err))
	}

	return string(data), nil
}

func (i httpRequestItems) form() domain.HTTPForm {
	form := domain.HTTPForm{
		Enabled: len(i.stringFields) > 0 || len(i.formFiles) > 0,
		Files:   append([]domain.HTTPFormFile(nil), i.formFiles...),
	}

	if len(i.stringFields) > 0 {
		form.Fields = make([]domain.HTTPFormField, 0, len(i.stringFields))
		for key, value := range i.stringFields {
			form.Fields = append(form.Fields, domain.HTTPFormField{
				Name:  key,
				Value: value,
			})
		}
	}

	return form
}

func looksLikeURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}

	if strings.Contains(trimmed, "://") {
		return true
	}

	switch {
	case strings.HasPrefix(trimmed, "localhost:"),
		strings.HasPrefix(trimmed, "127.0.0.1:"),
		strings.HasPrefix(trimmed, "[::1]"),
		strings.HasPrefix(trimmed, "http://"),
		strings.HasPrefix(trimmed, "https://"):
		return true
	}

	if strings.Contains(trimmed, ".") && !strings.Contains(trimmed, "==") && !strings.Contains(trimmed, ":=") && !strings.Contains(trimmed, "=") {
		return true
	}

	parsed, err := url.Parse(trimmed)
	return err == nil && parsed.Scheme != "" && parsed.Host != ""
}

func hasQueryItem(raw string) bool {
	idx := strings.Index(raw, "==")
	return idx > 0
}

func hasRawJSONItem(raw string) bool {
	idx := strings.Index(raw, ":=")
	return idx > 0
}

func hasStringJSONItem(raw string) bool {
	idx := strings.Index(raw, "=")
	if idx <= 0 {
		return false
	}

	colonIdx := strings.Index(raw, ":")
	return colonIdx == -1 || idx < colonIdx
}

func hasHeaderItem(raw string) bool {
	idx := strings.Index(raw, ":")
	return idx > 0
}

func hasFormFileItem(raw string) bool {
	idx := strings.Index(raw, "@")
	if idx <= 0 {
		return false
	}

	return !strings.Contains(raw, "==") &&
		!strings.Contains(raw, ":=") &&
		!strings.Contains(raw, "=") &&
		!strings.Contains(raw, ":")
}

func parseQueryItem(raw string) (domain.QueryParam, error) {
	key, value, ok := strings.Cut(raw, "==")
	if !ok {
		return domain.QueryParam{}, fmt.Errorf("invalid request item %q: expected key==value", raw)
	}

	key = strings.TrimSpace(key)
	if key == "" {
		return domain.QueryParam{}, fmt.Errorf("invalid request item %q: empty query parameter name", raw)
	}

	return domain.QueryParam{
		Key:   key,
		Value: strings.TrimSpace(value),
	}, nil
}

func parseRawJSONItem(raw string) (string, any, error) {
	key, value, ok := strings.Cut(raw, ":=")
	if !ok {
		return "", nil, fmt.Errorf("invalid request item %q: expected key:=json", raw)
	}

	key = strings.TrimSpace(key)
	if key == "" {
		return "", nil, fmt.Errorf("invalid request item %q: empty JSON field name", raw)
	}

	rawValue := strings.TrimSpace(value)
	if strings.HasPrefix(rawValue, "@") {
		return "", nil, problem.NotImplemented(fmt.Sprintf(
			"request item %q: file-based JSON items are not implemented yet",
			raw,
		))
	}

	var decoded any
	if err := json.Unmarshal([]byte(rawValue), &decoded); err != nil {
		return "", nil, fmt.Errorf("invalid request item %q: raw JSON value must be valid JSON", raw)
	}

	return key, decoded, nil
}

func parseStringJSONItem(raw string) (string, string, error) {
	key, value, ok := strings.Cut(raw, "=")
	if !ok {
		return "", "", fmt.Errorf("invalid request item %q: expected key=value", raw)
	}

	key = strings.TrimSpace(key)
	if key == "" {
		return "", "", fmt.Errorf("invalid request item %q: empty JSON field name", raw)
	}

	return key, strings.TrimSpace(value), nil
}

func parseHeaderItem(raw string) (domain.Header, error) {
	key, value, ok := strings.Cut(raw, ":")
	if !ok {
		return domain.Header{}, fmt.Errorf("invalid request item %q: expected Header:Value", raw)
	}

	key = strings.TrimSpace(key)
	if key == "" {
		return domain.Header{}, fmt.Errorf("invalid request item %q: empty header name", raw)
	}

	return domain.Header{
		Key:   key,
		Value: strings.TrimSpace(value),
	}, nil
}

func parseFormFileItem(raw string) (domain.HTTPFormFile, error) {
	key, value, ok := strings.Cut(raw, "@")
	if !ok {
		return domain.HTTPFormFile{}, fmt.Errorf("invalid request item %q: expected field@file", raw)
	}

	key = strings.TrimSpace(key)
	if key == "" {
		return domain.HTTPFormFile{}, fmt.Errorf("invalid request item %q: empty form field name", raw)
	}

	path := strings.TrimSpace(value)
	if path == "" {
		return domain.HTTPFormFile{}, fmt.Errorf("invalid request item %q: empty form file path", raw)
	}

	return domain.HTTPFormFile{
		Name: key,
		Path: path,
	}, nil
}
