package output

import (
	"encoding/base64"
	"encoding/hex"
	"unicode"
	"unicode/utf8"
)

type payloadJSON struct {
	Encoding string `json:"encoding"`
	Size     int    `json:"size"`
	Text     string `json:"text,omitempty"`
	Base64   string `json:"base64,omitempty"`
	Hex      string `json:"hex,omitempty"`
}

func payloadForJSON(body []byte, hexMode bool) payloadJSON {
	result := payloadJSON{
		Size: len(body),
	}

	switch {
	case hexMode:
		result.Encoding = "hex"
		result.Hex = hex.EncodeToString(body)
	case looksLikeText(body):
		result.Encoding = "utf-8"
		result.Text = string(body)
	default:
		result.Encoding = "base64"
		result.Base64 = base64.StdEncoding.EncodeToString(body)
	}

	return result
}

func payloadForText(body []byte, hexMode bool) []byte {
	if !hexMode {
		return body
	}

	if len(body) == 0 {
		return nil
	}

	return []byte(hex.Dump(body))
}

func looksLikeText(body []byte) bool {
	if len(body) == 0 {
		return true
	}
	if !utf8.Valid(body) {
		return false
	}
	for _, r := range string(body) {
		if r == 0 {
			return false
		}
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return false
		}
	}
	return true
}
