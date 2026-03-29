package httpclient

import (
	"bytes"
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
