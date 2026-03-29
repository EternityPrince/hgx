package output

import (
	"encoding/json"

	"github.com/EternityPrince/hgx/internal/domain"
)

type listenJSONResult struct {
	Schema       jsonSchemaInfo    `json:"schema"`
	Mode         string            `json:"mode"`
	LocalAddress string            `json:"local_address"`
	Connections  []listenJSONEvent `json:"connections"`
	Meta         *listenJSONMeta   `json:"meta,omitempty"`
}

type listenJSONEvent struct {
	Index         int             `json:"index"`
	LocalAddress  string          `json:"local_address"`
	RemoteAddress string          `json:"remote_address"`
	AcceptedAt    string          `json:"accepted_at"`
	ReceivedBytes int             `json:"received_bytes"`
	Payload       payloadJSON     `json:"payload"`
	SentBytes     int             `json:"sent_bytes"`
	Response      payloadJSON     `json:"response"`
	TLS           *tlsJSONSummary `json:"tls,omitempty"`
}

type listenJSONMeta struct {
	ConnectionCount    int    `json:"connection_count"`
	Duration           string `json:"duration,omitempty"`
	TotalReceivedBytes int    `json:"total_received_bytes"`
	TotalSentBytes     int    `json:"total_sent_bytes"`
}

func formatListenJSON(result domain.ListenResult, opts domain.OutputOptions, render listenRenderOptions) ([]byte, error) {
	payload := listenJSONResult{
		Schema:       schemaInfo(),
		Mode:         "listen",
		LocalAddress: result.LocalAddress,
		Connections:  make([]listenJSONEvent, 0, len(result.Connections)),
		Meta:         jsonListenMeta(result, opts),
	}

	for _, event := range result.Connections {
		payload.Connections = append(payload.Connections, listenJSONEvent{
			Index:         event.Index,
			LocalAddress:  event.LocalAddress,
			RemoteAddress: event.RemoteAddress,
			AcceptedAt:    event.AcceptedAt.Format("2006-01-02T15:04:05.000000000Z07:00"),
			ReceivedBytes: event.ReceivedBytes,
			Payload:       payloadForJSON(event.Payload, render.Hex),
			SentBytes:     event.SentBytes,
			Response:      payloadForJSON(event.Response, render.Hex),
			TLS:           jsonTLS(event.TLS, render.ShowTLS),
		})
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

func jsonListenMeta(result domain.ListenResult, opts domain.OutputOptions) *listenJSONMeta {
	if !shouldShowMeta(opts) {
		return nil
	}
	meta := &listenJSONMeta{
		ConnectionCount: len(result.Connections),
	}
	if result.Duration > 0 {
		meta.Duration = result.Duration.String()
	}
	for _, event := range result.Connections {
		meta.TotalReceivedBytes += event.ReceivedBytes
		meta.TotalSentBytes += event.SentBytes
	}
	return meta
}
