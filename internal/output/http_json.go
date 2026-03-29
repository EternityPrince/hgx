package output

import (
	"encoding/json"

	"github.com/EternityPrince/hgx/internal/domain"
)

type httpJSONResult struct {
	Schema  jsonSchemaInfo    `json:"schema"`
	Mode    string            `json:"mode"`
	Status  httpJSONStatus    `json:"status"`
	Proto   string            `json:"proto"`
	Headers []httpJSONHeader  `json:"headers"`
	Cookies []httpJSONCookie  `json:"cookies,omitempty"`
	Body    payloadJSON       `json:"body"`
	Meta    *httpJSONMeta     `json:"meta,omitempty"`
	TLS     *tlsJSONSummary   `json:"tls,omitempty"`
	Trace   *httpJSONTrace    `json:"trace,omitempty"`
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

type httpJSONCookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain,omitempty"`
	Path     string `json:"path,omitempty"`
	Expires  string `json:"expires,omitempty"`
	Secure   bool   `json:"secure,omitempty"`
	HTTPOnly bool   `json:"http_only,omitempty"`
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
	Request  *payloadJSON `json:"request,omitempty"`
	Response *payloadJSON `json:"response,omitempty"`
}

type httpJSONTrace struct {
	DNSDuration          string             `json:"dns_duration,omitempty"`
	ConnectDuration      string             `json:"connect_duration,omitempty"`
	TLSHandshakeDuration string             `json:"tls_handshake_duration,omitempty"`
	Hops                 []httpJSONTraceHop `json:"hops,omitempty"`
}

type httpJSONTraceHop struct {
	URL               string       `json:"url,omitempty"`
	Method            string       `json:"method,omitempty"`
	Status            string       `json:"status,omitempty"`
	Duration          string       `json:"duration,omitempty"`
	FirstByteDuration string       `json:"first_byte_duration,omitempty"`
	RemoteAddr        string       `json:"remote_addr,omitempty"`
	ReusedConn        bool         `json:"reused_conn,omitempty"`
	WasIdleConn       bool         `json:"was_idle_conn,omitempty"`
	IdleTime          string       `json:"idle_time,omitempty"`
	Request           *payloadJSON `json:"request,omitempty"`
	Response          *payloadJSON `json:"response,omitempty"`
}

func formatHTTPJSON(result domain.HTTPResult, opts domain.OutputOptions, render httpRenderOptions) ([]byte, error) {
	payload := httpJSONResult{
		Schema: schemaInfo(),
		Mode:   "http",
		Status: httpJSONStatus{
			Code: result.StatusCode,
			Text: result.Status,
		},
		Proto:   result.Proto,
		Headers: jsonHeaders(result.Headers),
		Cookies: jsonCookies(result.Cookies),
		Body:    payloadForJSON(result.Body, false),
		Meta:    jsonMeta(result, opts),
		TLS:     jsonTLS(result.TLS, render.ShowTLS),
		Trace:   jsonHTTPTrace(result.Trace, opts),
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

func jsonCookies(cookies []domain.Cookie) []httpJSONCookie {
	if len(cookies) == 0 {
		return nil
	}

	result := make([]httpJSONCookie, 0, len(cookies))
	for _, cookie := range cookies {
		result = append(result, httpJSONCookie{
			Name:     cookie.Name,
			Value:    cookie.Value,
			Domain:   cookie.Domain,
			Path:     cookie.Path,
			Expires:  formatJSONTime(cookie.Expires),
			Secure:   cookie.Secure,
			HTTPOnly: cookie.HTTPOnly,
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
		raw.Request = jsonPayloadPointer(result.RequestDump)
	}
	if opts.DumpResponse {
		raw.Response = jsonPayloadPointer(result.ResponseDump)
	}

	return raw
}

func jsonHTTPTrace(trace *domain.HTTPTrace, opts domain.OutputOptions) *httpJSONTrace {
	if !opts.Trace || trace == nil {
		return nil
	}

	result := &httpJSONTrace{
		DNSDuration:          durationString(trace.DNSDuration),
		ConnectDuration:      durationString(trace.ConnectDuration),
		TLSHandshakeDuration: durationString(trace.TLSHandshakeDuration),
		Hops:                 make([]httpJSONTraceHop, 0, len(trace.Hops)),
	}

	for _, hop := range trace.Hops {
		result.Hops = append(result.Hops, httpJSONTraceHop{
			URL:               hop.URL,
			Method:            hop.Method,
			Status:            hop.Status,
			Duration:          durationString(hop.Duration),
			FirstByteDuration: durationString(hop.FirstByteDuration),
			RemoteAddr:        hop.RemoteAddr,
			ReusedConn:        hop.ReusedConn,
			WasIdleConn:       hop.WasIdleConn,
			IdleTime:          durationString(hop.IdleTime),
			Request:           jsonPayloadPointer(hop.Request),
			Response:          jsonPayloadPointer(hop.Response),
		})
	}

	return result
}

func jsonPayloadPointer(data []byte) *payloadJSON {
	if len(data) == 0 {
		return nil
	}

	payload := payloadForJSON(data, false)
	return &payload
}

func durationString(value interface{ String() string }) string {
	if value == nil {
		return ""
	}

	text := value.String()
	if text == "0s" {
		return ""
	}
	return text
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
