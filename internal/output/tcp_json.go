package output

import (
	"encoding/json"

	"github.com/EternityPrince/hgx/internal/domain"
)

type tcpJSONResult struct {
	Schema   jsonSchemaInfo  `json:"schema"`
	Mode     string          `json:"mode"`
	Address  string          `json:"address"`
	Sent     payloadJSON     `json:"sent"`
	Received payloadJSON     `json:"received"`
	Meta     *tcpJSONMeta    `json:"meta,omitempty"`
	TLS      *tlsJSONSummary `json:"tls,omitempty"`
}

type tcpJSONMeta struct {
	Duration      string `json:"duration,omitempty"`
	BytesSent     int    `json:"bytes_sent"`
	BytesReceived int    `json:"bytes_received"`
}

func formatTCPJSON(result domain.TCPResult, opts domain.OutputOptions, render tcpRenderOptions) ([]byte, error) {
	payload := tcpJSONResult{
		Schema:   schemaInfo(),
		Mode:     "tcp",
		Address:  result.Address,
		Sent:     payloadForJSON(result.Sent, render.Hex),
		Received: payloadForJSON(result.Received, render.Hex),
		Meta:     jsonTCPMeta(result, opts),
		TLS:      jsonTLS(result.TLS, render.ShowTLS),
	}

	var (
		data []byte
		err  error
	)

	if opts.Pretty {
		data, err = json.MarshalIndent(payload, "", "  ")
	} else {
		data, err = json.Marshal(payload)
	}
	if err != nil {
		return nil, err
	}

	return append(data, '\n'), nil
}

func jsonTCPMeta(result domain.TCPResult, opts domain.OutputOptions) *tcpJSONMeta {
	if !shouldShowMeta(opts) {
		return nil
	}
	return &tcpJSONMeta{
		Duration:      result.Duration.String(),
		BytesSent:     len(result.Sent),
		BytesReceived: len(result.Received),
	}
}
