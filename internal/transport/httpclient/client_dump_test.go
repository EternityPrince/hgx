package httpclient

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func TestExecuteHTTPWithRequestAndResponseDumps(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("pong"))
	}))
	defer server.Close()

	result, err := Execute(domain.HTTPCommand{
		Method:  "POST",
		URL:     server.URL + "/debug",
		Timeout: 2 * time.Second,
		Body:    domain.BodyInput{Kind: domain.BodyInputString, Value: "ping"},
		Output: domain.OutputOptions{
			DumpRequest:  true,
			DumpResponse: true,
		},
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if !strings.Contains(string(result.RequestDump), "POST /debug HTTP/1.1") {
		t.Fatalf("RequestDump = %q, want request line", string(result.RequestDump))
	}
	if !strings.Contains(string(result.RequestDump), "ping") {
		t.Fatalf("RequestDump = %q, want request body", string(result.RequestDump))
	}
	if !strings.Contains(string(result.ResponseDump), "HTTP/1.1 200 OK") {
		t.Fatalf("ResponseDump = %q, want status line", string(result.ResponseDump))
	}
	if !strings.Contains(string(result.ResponseDump), "pong") {
		t.Fatalf("ResponseDump = %q, want response body", string(result.ResponseDump))
	}
}

func TestExecuteHTTPTraceCapturesRedirectHops(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/final", http.StatusFound)
		case "/final":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("ok"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	result, err := Execute(domain.HTTPCommand{
		Method:          "GET",
		URL:             server.URL + "/redirect",
		Timeout:         2 * time.Second,
		FollowRedirects: true,
		Body:            domain.BodyInput{Kind: domain.BodyInputNone},
		Output: domain.OutputOptions{
			Trace: true,
		},
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if result.Trace == nil {
		t.Fatal("Trace = nil, want populated trace")
	}
	if len(result.Trace.Hops) != 2 {
		t.Fatalf("len(Trace.Hops) = %d, want 2", len(result.Trace.Hops))
	}
	if result.Trace.Hops[0].Status != "302 Found" || !strings.Contains(string(result.Trace.Hops[0].Request), "GET /redirect HTTP/1.1") {
		t.Fatalf("Trace.Hops[0] = %#v, want redirect exchange", result.Trace.Hops[0])
	}
	if result.Trace.Hops[1].Status != "200 OK" || !strings.Contains(string(result.Trace.Hops[1].Response), "HTTP/1.1 200 OK") {
		t.Fatalf("Trace.Hops[1] = %#v, want final exchange", result.Trace.Hops[1])
	}
	if result.Trace.Hops[1].Duration <= 0 {
		t.Fatalf("Trace.Hops[1].Duration = %s, want > 0", result.Trace.Hops[1].Duration)
	}
}

func TestExecuteHTTPDumpResponsePreservesDecodedBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload bytes.Buffer
		gzipWriter := gzip.NewWriter(&payload)
		if _, err := gzipWriter.Write([]byte("compressed")); err != nil {
			t.Fatalf("gzip write returned error: %v", err)
		}
		if err := gzipWriter.Close(); err != nil {
			t.Fatalf("gzip close returned error: %v", err)
		}

		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write(payload.Bytes())
	}))
	defer server.Close()

	result, err := Execute(domain.HTTPCommand{
		Method:  "GET",
		URL:     server.URL,
		Timeout: 2 * time.Second,
		Body:    domain.BodyInput{Kind: domain.BodyInputNone},
		Output: domain.OutputOptions{
			DumpResponse: true,
		},
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if string(result.Body) != "compressed" {
		t.Fatalf("Body = %q, want decoded body", string(result.Body))
	}
	if !strings.Contains(string(result.ResponseDump), "Content-Encoding: gzip") {
		t.Fatalf("ResponseDump = %q, want raw gzip header preserved", string(result.ResponseDump))
	}
	if findHeader(result.Headers, "Content-Encoding") != "" {
		t.Fatalf("Headers unexpectedly contain Content-Encoding after presentation normalization: %#v", result.Headers)
	}
}

func findHeader(headers []domain.Header, want string) string {
	for _, header := range headers {
		if strings.EqualFold(header.Key, want) {
			return header.Value
		}
	}
	return ""
}
