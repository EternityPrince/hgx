package output

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/EternityPrince/hgx/internal/domain"
)

func TestJSONSchemaEnvelopeIsStableAcrossModes(t *testing.T) {
	tests := []struct {
		name string
		mode string
		run  func(*testing.T) []byte
	}{
		{
			name: "http",
			mode: "http",
			run: func(t *testing.T) []byte {
				t.Helper()

				var out bytes.Buffer
				err := WriteHTTPResult(&out, sampleHTTPResult([]byte("ok")), domain.OutputOptions{
					Format: domain.OutputFormatJSON,
					Pretty: false,
				}, false)
				if err != nil {
					t.Fatalf("WriteHTTPResult returned error: %v", err)
				}
				return out.Bytes()
			},
		},
		{
			name: "tcp",
			mode: "tcp",
			run: func(t *testing.T) []byte {
				t.Helper()

				var out bytes.Buffer
				err := WriteTCPResult(&out, sampleTCPResult(), domain.OutputOptions{
					Format: domain.OutputFormatJSON,
					Pretty: false,
				}, false)
				if err != nil {
					t.Fatalf("WriteTCPResult returned error: %v", err)
				}
				return out.Bytes()
			},
		},
		{
			name: "listen",
			mode: "listen",
			run: func(t *testing.T) []byte {
				t.Helper()

				var out bytes.Buffer
				err := WriteListenResult(&out, sampleListenResult(), domain.OutputOptions{
					Format: domain.OutputFormatJSON,
					Pretty: false,
				}, false)
				if err != nil {
					t.Fatalf("WriteListenResult returned error: %v", err)
				}
				return out.Bytes()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := tt.run(t)

			var root struct {
				Schema struct {
					Name    string `json:"name"`
					Version string `json:"version"`
				} `json:"schema"`
				Mode string `json:"mode"`
			}

			if err := json.Unmarshal(payload, &root); err != nil {
				t.Fatalf("json.Unmarshal returned error: %v; payload = %q", err, string(payload))
			}

			if root.Schema.Name != jsonSchemaName {
				t.Fatalf("schema.name = %q, want %q", root.Schema.Name, jsonSchemaName)
			}
			if root.Schema.Version != jsonSchemaVersion {
				t.Fatalf("schema.version = %q, want %q", root.Schema.Version, jsonSchemaVersion)
			}
			if root.Mode != tt.mode {
				t.Fatalf("mode = %q, want %q", root.Mode, tt.mode)
			}
		})
	}
}
