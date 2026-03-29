package httpclient

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"strings"
	"sync"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

type traceCapture struct {
	trace           bool
	captureRequest  bool
	captureResponse bool

	mu                   sync.Mutex
	dnsDuration          time.Duration
	connectDuration      time.Duration
	tlsHandshakeDuration time.Duration
	hops                 []domain.HTTPTraceHop
	lastRequestDump      []byte
	lastResponseDump     []byte
}

func newTraceCapture(opts domain.OutputOptions) *traceCapture {
	return &traceCapture{
		trace:           opts.Trace,
		captureRequest:  opts.Trace || opts.DumpRequest,
		captureResponse: opts.Trace || opts.DumpResponse,
	}
}

func (c *traceCapture) needsRoundTripper() bool {
	return c.captureRequest || c.captureResponse
}

func (c *traceCapture) needsRawResponseWire() bool {
	return c.captureResponse
}

func (c *traceCapture) recordHop(hop domain.HTTPTraceHop, dnsDuration, connectDuration, tlsHandshakeDuration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.dnsDuration += dnsDuration
	c.connectDuration += connectDuration
	c.tlsHandshakeDuration += tlsHandshakeDuration

	if len(hop.Request) > 0 {
		c.lastRequestDump = append([]byte(nil), hop.Request...)
	}
	if len(hop.Response) > 0 {
		c.lastResponseDump = append([]byte(nil), hop.Response...)
	}
	if c.trace {
		c.hops = append(c.hops, hop)
	}
}

func (c *traceCapture) finalRequestDump() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]byte(nil), c.lastRequestDump...)
}

func (c *traceCapture) finalResponseDump() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]byte(nil), c.lastResponseDump...)
}

func (c *traceCapture) result() *domain.HTTPTrace {
	if !c.trace {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	trace := &domain.HTTPTrace{
		DNSDuration:          c.dnsDuration,
		ConnectDuration:      c.connectDuration,
		TLSHandshakeDuration: c.tlsHandshakeDuration,
		Hops:                 make([]domain.HTTPTraceHop, 0, len(c.hops)),
	}

	for _, hop := range c.hops {
		copyHop := hop
		copyHop.Request = append([]byte(nil), hop.Request...)
		copyHop.Response = append([]byte(nil), hop.Response...)
		trace.Hops = append(trace.Hops, copyHop)
	}

	return trace
}

type traceRoundTripper struct {
	next    http.RoundTripper
	capture *traceCapture
}

func (t *traceRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	hopMetrics := &httpHopMetrics{start: time.Now()}

	requestDump, err := captureRequestDump(req, t.capture.captureRequest)
	if err != nil {
		return nil, problem.RequestBuild("could not render HTTP request dump", err)
	}

	tracedReq := req.Clone(httptrace.WithClientTrace(req.Context(), hopMetrics.clientTrace()))
	resp, err := t.next.RoundTrip(tracedReq)
	if err != nil {
		return nil, err
	}

	responseDump, err := captureResponseDump(resp, t.capture.captureResponse)
	if err != nil {
		return nil, problem.RequestBuild("could not render HTTP response dump", err)
	}

	t.capture.recordHop(domain.HTTPTraceHop{
		URL:               req.URL.String(),
		Method:            req.Method,
		Status:            responseStatus(resp),
		Duration:          time.Since(hopMetrics.start),
		FirstByteDuration: hopMetrics.firstByteDuration,
		RemoteAddr:        hopMetrics.remoteAddr,
		ReusedConn:        hopMetrics.reusedConn,
		WasIdleConn:       hopMetrics.wasIdleConn,
		IdleTime:          hopMetrics.idleTime,
		Request:           requestDump,
		Response:          responseDump,
	}, hopMetrics.dnsDuration, hopMetrics.connectDuration, hopMetrics.tlsHandshakeDuration)

	return resp, nil
}

type httpHopMetrics struct {
	start                time.Time
	dnsStart             time.Time
	connectStart         time.Time
	tlsHandshakeStart    time.Time
	dnsDuration          time.Duration
	connectDuration      time.Duration
	tlsHandshakeDuration time.Duration
	firstByteDuration    time.Duration
	remoteAddr           string
	reusedConn           bool
	wasIdleConn          bool
	idleTime             time.Duration
}

func (m *httpHopMetrics) clientTrace() *httptrace.ClientTrace {
	return &httptrace.ClientTrace{
		DNSStart: func(httptrace.DNSStartInfo) {
			m.dnsStart = time.Now()
		},
		DNSDone: func(httptrace.DNSDoneInfo) {
			if !m.dnsStart.IsZero() {
				m.dnsDuration += time.Since(m.dnsStart)
			}
		},
		ConnectStart: func(string, string) {
			m.connectStart = time.Now()
		},
		ConnectDone: func(string, string, error) {
			if !m.connectStart.IsZero() {
				m.connectDuration += time.Since(m.connectStart)
			}
		},
		TLSHandshakeStart: func() {
			m.tlsHandshakeStart = time.Now()
		},
		TLSHandshakeDone: func(_ tls.ConnectionState, _ error) {
			if !m.tlsHandshakeStart.IsZero() {
				m.tlsHandshakeDuration += time.Since(m.tlsHandshakeStart)
			}
		},
		GotConn: func(info httptrace.GotConnInfo) {
			m.reusedConn = info.Reused
			m.wasIdleConn = info.WasIdle
			m.idleTime = info.IdleTime
			if info.Conn != nil && info.Conn.RemoteAddr() != nil {
				m.remoteAddr = info.Conn.RemoteAddr().String()
			}
		},
		GotFirstResponseByte: func() {
			if m.firstByteDuration == 0 {
				m.firstByteDuration = time.Since(m.start)
			}
		},
	}
}

func captureRequestDump(req *http.Request, enabled bool) ([]byte, error) {
	if !enabled {
		return nil, nil
	}

	body, err := snapshotRequestBody(req)
	if err != nil {
		return nil, err
	}

	return dumpRequest(req, body)
}

func snapshotRequestBody(req *http.Request) ([]byte, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return nil, nil
	}

	if req.GetBody != nil {
		reader, err := req.GetBody()
		if err != nil {
			return nil, err
		}
		defer reader.Close()
		return io.ReadAll(reader)
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	req.Body = io.NopCloser(bytes.NewReader(body))
	req.ContentLength = int64(len(body))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}

	return body, nil
}

func captureResponseDump(resp *http.Response, enabled bool) ([]byte, error) {
	if !enabled {
		return nil, nil
	}

	body, err := snapshotResponseBody(resp)
	if err != nil {
		return nil, err
	}

	return dumpResponse(resp, body)
}

func snapshotResponseBody(resp *http.Response) ([]byte, error) {
	if resp.Body == nil {
		return nil, nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))

	return body, nil
}

func normalizeResponsePresentation(resp *http.Response, rawBody []byte, rawWire bool) ([]byte, http.Header, error) {
	headers := resp.Header.Clone()
	if !rawWire {
		return rawBody, headers, nil
	}

	if !hasGzipEncoding(headers.Get("Content-Encoding")) {
		return rawBody, headers, nil
	}

	reader, err := gzip.NewReader(bytes.NewReader(rawBody))
	if err != nil {
		return nil, nil, fmt.Errorf("decode gzip response body: %w", err)
	}
	defer reader.Close()

	decoded, err := io.ReadAll(reader)
	if err != nil {
		return nil, nil, fmt.Errorf("decode gzip response body: %w", err)
	}

	headers.Del("Content-Encoding")
	headers.Del("Content-Length")

	return decoded, headers, nil
}

func hasGzipEncoding(raw string) bool {
	for _, part := range strings.Split(raw, ",") {
		if strings.EqualFold(strings.TrimSpace(part), "gzip") {
			return true
		}
	}
	return false
}

func responseStatus(resp *http.Response) string {
	if resp == nil {
		return ""
	}
	if strings.TrimSpace(resp.Status) != "" {
		return resp.Status
	}
	return fmt.Sprintf("%d", resp.StatusCode)
}
