package output

import (
	"encoding/json"

	"github.com/EternityPrince/hgx/internal/domain"
)

type httpJSONResult struct {
	Status  httpJSONStatus    `json:"status"`
	Proto   string            `json:"proto"`
	Headers []httpJSONHeader  `json:"headers"`
	Body    payloadJSON       `json:"body"`
	Meta    *httpJSONMeta     `json:"meta,omitempty"`
	TLS     *tlsJSONSummary   `json:"tls,omitempty"`
	Raw     *httpJSONRawDumps `json:"raw,omitempty"`
}

type httpJSONStatus struct {
	Code int    `json:"code"`
	Text string `json:"text"`
}

type httpJSONHeader struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type httpJSONMeta struct {
	Duration string `json:"duration,omitempty"`
	FinalURL string `json:"final_url,omitempty"`
}

type tlsJSONSummary struct {
	Version     string `json:"version,omitempty"`
	CipherSuite string `json:"cipher_suite,omitempty"`
	ServerName  string `json:"server_name,omitempty"`
	PeerSubject string `json:"peer_subject,omitempty"`
	PeerIssuer  string `json:"peer_issuer,omitempty"`
	ValidFrom   string `json:"valid_from,omitempty"`
	ValidUntil  string `json:"valid_until,omitempty"`
}

type httpJSONRawDumps struct {
	Request  string `json:"request,omitempty"`
	Response string `json:"response,omitempty"`
}

func formatHTTPJSON(result domain.HTTPResult, opts domain.OutputOptions, render httpRenderOptions) ([]byte, error) {
	payload := httpJSONResult{
		Status: httpJSONStatus{
			Code: result.StatusCode,
			Text: result.Status,
		},
		Proto:   result.Proto,
		Headers: jsonHeaders(result.Headers),
		Body:    payloadForJSON(result.Body, false),
		Meta:    jsonMeta(result, opts),
		TLS:     jsonTLS(result.TLS, render.ShowTLS),
		Raw:     jsonHTTPRawDumps(result, opts),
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

func jsonHeaders(headers []domain.Header) []httpJSONHeader {
	sorted := sortedHeaders(headers)
	result := make([]httpJSONHeader, 0, len(sorted))
	for _, header := range sorted {
		result = append(result, httpJSONHeader{
			Key:   header.Key,
			Value: header.Value,
		})
	}
	return result
}

func jsonMeta(result domain.HTTPResult, opts domain.OutputOptions) *httpJSONMeta {
	if !shouldShowMeta(opts) || (result.Duration <= 0 && result.FinalURL == "") {
		return nil
	}
	return &httpJSONMeta{
		Duration: result.Duration.String(),
		FinalURL: result.FinalURL,
	}
}

func jsonTLS(info *domain.TLSInfo, include bool) *tlsJSONSummary {
	if !include || info == nil {
		return nil
	}
	return &tlsJSONSummary{
		Version:     info.Version,
		CipherSuite: info.CipherSuite,
		ServerName:  info.ServerName,
		PeerSubject: info.PeerSubject,
		PeerIssuer:  info.PeerIssuer,
		ValidFrom:   formatJSONTime(info.ValidFrom),
		ValidUntil:  formatJSONTime(info.ValidUntil),
	}
}

func jsonHTTPRawDumps(result domain.HTTPResult, opts domain.OutputOptions) *httpJSONRawDumps {
	if (!opts.DumpRequest || len(result.RequestDump) == 0) && (!opts.DumpResponse || len(result.ResponseDump) == 0) {
		return nil
	}

	raw := &httpJSONRawDumps{}
	if opts.DumpRequest {
		raw.Request = string(result.RequestDump)
	}
	if opts.DumpResponse {
		raw.Response = string(result.ResponseDump)
	}

	return raw
}

func formatJSONTime(value interface {
	IsZero() bool
	Format(string) string
}) string {
	if value.IsZero() {
		return ""
	}
	return value.Format("2006-01-02T15:04:05Z07:00")
}
