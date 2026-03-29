package cli

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func TestParseSuccess(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		check func(*testing.T, domain.Command)
	}{
		{
			name: "http shorthand request items",
			args: []string{
				"http",
				"https://example.com/api",
				"X-Token:abc123",
				"page==2",
				"name=hgx",
				"enabled:=true",
				"count:=3",
			},
			check: func(t *testing.T, cmd domain.Command) {
				t.Helper()

				httpCmd, ok := cmd.(domain.HTTPCommand)
				if !ok {
					t.Fatalf("Parse returned %T, want domain.HTTPCommand", cmd)
				}
				if httpCmd.Method != "POST" {
					t.Fatalf("Method = %q, want %q", httpCmd.Method, "POST")
				}
				if httpCmd.URL != "https://example.com/api" {
					t.Fatalf("URL = %q, want %q", httpCmd.URL, "https://example.com/api")
				}
				if !hasHeader(httpCmd.Headers, "X-Token") {
					t.Fatalf("Headers = %#v, want X-Token from shorthand item", httpCmd.Headers)
				}
				if len(httpCmd.QueryParams) != 1 || httpCmd.QueryParams[0] != (domain.QueryParam{Key: "page", Value: "2"}) {
					t.Fatalf("QueryParams = %#v, want page==2", httpCmd.QueryParams)
				}
				if !hasHeader(httpCmd.Headers, "Content-Type") {
					t.Fatalf("Headers = %#v, want auto application/json content type", httpCmd.Headers)
				}
				if httpCmd.Body.Kind != domain.BodyInputString {
					t.Fatalf("Body.Kind = %q, want %q", httpCmd.Body.Kind, domain.BodyInputString)
				}

				var body map[string]any
				if err := json.Unmarshal([]byte(httpCmd.Body.Value), &body); err != nil {
					t.Fatalf("body JSON = %q is invalid: %v", httpCmd.Body.Value, err)
				}
				if body["name"] != "hgx" {
					t.Fatalf("body[name] = %#v, want %q", body["name"], "hgx")
				}
				if body["enabled"] != true {
					t.Fatalf("body[enabled] = %#v, want true", body["enabled"])
				}
				if body["count"] != float64(3) {
					t.Fatalf("body[count] = %#v, want 3", body["count"])
				}
			},
		},
		{
			name: "http form request items",
			args: []string{
				"http",
				"--form",
				"https://example.com/form",
				"X-Token:abc123",
				"page==2",
				"name=hgx",
				"role=cli",
			},
			check: func(t *testing.T, cmd domain.Command) {
				t.Helper()

				httpCmd, ok := cmd.(domain.HTTPCommand)
				if !ok {
					t.Fatalf("Parse returned %T, want domain.HTTPCommand", cmd)
				}
				if httpCmd.Method != "POST" {
					t.Fatalf("Method = %q, want %q", httpCmd.Method, "POST")
				}
				if !httpCmd.Form.Enabled {
					t.Fatal("Form.Enabled = false, want true")
				}
				if len(httpCmd.Form.Fields) != 2 {
					t.Fatalf("len(Form.Fields) = %d, want 2", len(httpCmd.Form.Fields))
				}
				if len(httpCmd.Form.Files) != 0 {
					t.Fatalf("len(Form.Files) = %d, want 0", len(httpCmd.Form.Files))
				}
				if httpCmd.Body.Kind != domain.BodyInputNone {
					t.Fatalf("Body.Kind = %q, want none for structured form body", httpCmd.Body.Kind)
				}
				if !hasHeader(httpCmd.Headers, "X-Token") {
					t.Fatalf("Headers = %#v, want X-Token from shorthand item", httpCmd.Headers)
				}
				if len(httpCmd.QueryParams) != 1 || httpCmd.QueryParams[0] != (domain.QueryParam{Key: "page", Value: "2"}) {
					t.Fatalf("QueryParams = %#v, want page==2", httpCmd.QueryParams)
				}
			},
		},
		{
			name: "http form file request item",
			args: []string{
				"http",
				"--form",
				"https://example.com/upload",
				"note=hi",
				"upload@payload.txt",
			},
			check: func(t *testing.T, cmd domain.Command) {
				t.Helper()

				httpCmd, ok := cmd.(domain.HTTPCommand)
				if !ok {
					t.Fatalf("Parse returned %T, want domain.HTTPCommand", cmd)
				}
				if !httpCmd.Form.Enabled {
					t.Fatal("Form.Enabled = false, want true")
				}
				if len(httpCmd.Form.Fields) != 1 || httpCmd.Form.Fields[0].Name != "note" || httpCmd.Form.Fields[0].Value != "hi" {
					t.Fatalf("Form.Fields = %#v, want note=hi", httpCmd.Form.Fields)
				}
				if len(httpCmd.Form.Files) != 1 || httpCmd.Form.Files[0] != (domain.HTTPFormFile{Name: "upload", Path: "payload.txt"}) {
					t.Fatalf("Form.Files = %#v, want upload@payload.txt", httpCmd.Form.Files)
				}
			},
		},
		{
			name: "http positional method and url",
			args: []string{"http", "--trace", "--dump-request", "--dump-response", "POST", "https://example.com/api"},
			check: func(t *testing.T, cmd domain.Command) {
				t.Helper()

				httpCmd, ok := cmd.(domain.HTTPCommand)
				if !ok {
					t.Fatalf("Parse returned %T, want domain.HTTPCommand", cmd)
				}
				if httpCmd.Method != "POST" {
					t.Fatalf("Method = %q, want %q", httpCmd.Method, "POST")
				}
				if httpCmd.URL != "https://example.com/api" {
					t.Fatalf("URL = %q, want %q", httpCmd.URL, "https://example.com/api")
				}
				if httpCmd.Timeout != 30*time.Second {
					t.Fatalf("Timeout = %s, want %s", httpCmd.Timeout, 30*time.Second)
				}
				if httpCmd.Output.Format != domain.OutputFormatText {
					t.Fatalf("Output.Format = %q, want %q", httpCmd.Output.Format, domain.OutputFormatText)
				}
				if !httpCmd.Output.Pretty {
					t.Fatal("Output.Pretty = false, want true")
				}
				if !httpCmd.Output.IncludeMeta {
					t.Fatal("Output.IncludeMeta = false, want true")
				}
				if !httpCmd.Output.Trace {
					t.Fatal("Output.Trace = false, want true")
				}
				if !httpCmd.Output.DumpRequest || !httpCmd.Output.DumpResponse {
					t.Fatal("HTTP dump flags were not parsed into OutputOptions")
				}
			},
		},
		{
			name: "http cookies and session parse",
			args: []string{
				"http",
				"--cookie", "session=abc123",
				"--cookie", "theme=dark",
				"--session", "session.json",
				"https://example.com/api",
			},
			check: func(t *testing.T, cmd domain.Command) {
				t.Helper()

				httpCmd, ok := cmd.(domain.HTTPCommand)
				if !ok {
					t.Fatalf("Parse returned %T, want domain.HTTPCommand", cmd)
				}
				if len(httpCmd.Cookies) != 2 {
					t.Fatalf("len(Cookies) = %d, want 2", len(httpCmd.Cookies))
				}
				if httpCmd.Cookies[0].Name != "session" || httpCmd.Cookies[0].Value != "abc123" {
					t.Fatalf("Cookies[0] = %#v, want session=abc123", httpCmd.Cookies[0])
				}
				if httpCmd.SessionFile != "session.json" {
					t.Fatalf("SessionFile = %q, want %q", httpCmd.SessionFile, "session.json")
				}
			},
		},
		{
			name: "tcp parse",
			args: []string{
				"tcp",
				"--tls",
				"--tls-min", "1.2",
				"--tls-max", "1.3",
				"--send", "ping",
				"--connect-timeout", "5s",
				"--read-timeout", "7s",
				"--write-timeout", "9s",
				"--stream",
				"--hex",
				"--line",
				"localhost:9000",
			},
			check: func(t *testing.T, cmd domain.Command) {
				t.Helper()

				tcpCmd, ok := cmd.(domain.TCPCommand)
				if !ok {
					t.Fatalf("Parse returned %T, want domain.TCPCommand", cmd)
				}
				if tcpCmd.Address != "localhost:9000" {
					t.Fatalf("Address = %q, want %q", tcpCmd.Address, "localhost:9000")
				}
				if tcpCmd.Input != (domain.BodyInput{Kind: domain.BodyInputString, Value: "ping"}) {
					t.Fatalf("Input = %#v, want string payload", tcpCmd.Input)
				}
				if !tcpCmd.TLS.Enabled {
					t.Fatal("TLS.Enabled = false, want true")
				}
				if !tcpCmd.LineMode {
					t.Fatal("LineMode = false, want true")
				}
				if tcpCmd.ConnectTimeout != 5*time.Second {
					t.Fatalf("ConnectTimeout = %s, want %s", tcpCmd.ConnectTimeout, 5*time.Second)
				}
				if tcpCmd.ReadTimeout != 7*time.Second {
					t.Fatalf("ReadTimeout = %s, want %s", tcpCmd.ReadTimeout, 7*time.Second)
				}
				if tcpCmd.WriteTimeout != 9*time.Second {
					t.Fatalf("WriteTimeout = %s, want %s", tcpCmd.WriteTimeout, 9*time.Second)
				}
				if tcpCmd.TLS.MinVersion != "1.2" || tcpCmd.TLS.MaxVersion != "1.3" {
					t.Fatalf("TLS version range = %q..%q, want 1.2..1.3", tcpCmd.TLS.MinVersion, tcpCmd.TLS.MaxVersion)
				}
				if !tcpCmd.Output.Hex {
					t.Fatal("Output.Hex = false, want true")
				}
				if !tcpCmd.Output.Stream {
					t.Fatal("Output.Stream = false, want true")
				}
				if !tcpCmd.Output.Pretty {
					t.Fatal("Output.Pretty = false, want true")
				}
				if !tcpCmd.Output.IncludeMeta {
					t.Fatal("Output.IncludeMeta = false, want true")
				}
			},
		},
		{
			name: "listen parse",
			args: []string{
				"listen",
				"--once",
				"--max-conns", "3",
				"--read-timeout", "15s",
				"--tls",
				"--cert", "server.pem",
				"--key", "server.key",
				"--show-tls",
				"--tls-min", "1.2",
				"--tls-max", "1.3",
				"--stream",
				"--hex",
				"--response-file", "fixtures/response.txt",
				":8080",
			},
			check: func(t *testing.T, cmd domain.Command) {
				t.Helper()

				listenCmd, ok := cmd.(domain.ListenCommand)
				if !ok {
					t.Fatalf("Parse returned %T, want domain.ListenCommand", cmd)
				}
				if listenCmd.BindAddress != ":8080" {
					t.Fatalf("BindAddress = %q, want %q", listenCmd.BindAddress, ":8080")
				}
				if !listenCmd.Once {
					t.Fatal("Once = false, want true")
				}
				if listenCmd.MaxConns != 3 {
					t.Fatalf("MaxConns = %d, want %d", listenCmd.MaxConns, 3)
				}
				if listenCmd.ReadTimeout != 15*time.Second {
					t.Fatalf("ReadTimeout = %s, want %s", listenCmd.ReadTimeout, 15*time.Second)
				}
				if listenCmd.Response != (domain.BodyInput{Kind: domain.BodyInputFile, Value: "fixtures/response.txt"}) {
					t.Fatalf("Response = %#v, want file body input", listenCmd.Response)
				}
				if !listenCmd.TLS.Enabled {
					t.Fatal("TLS.Enabled = false, want true")
				}
				if listenCmd.TLS.CertFile != "server.pem" || listenCmd.TLS.KeyFile != "server.key" {
					t.Fatalf("TLS cert/key = %q/%q, want server.pem/server.key", listenCmd.TLS.CertFile, listenCmd.TLS.KeyFile)
				}
				if !listenCmd.TLS.ShowTLS {
					t.Fatal("TLS.ShowTLS = false, want true")
				}
				if listenCmd.TLS.MinVersion != "1.2" || listenCmd.TLS.MaxVersion != "1.3" {
					t.Fatalf("TLS version range = %q..%q, want 1.2..1.3", listenCmd.TLS.MinVersion, listenCmd.TLS.MaxVersion)
				}
				if !listenCmd.Output.Hex {
					t.Fatal("Output.Hex = false, want true")
				}
				if !listenCmd.Output.Stream {
					t.Fatal("Output.Stream = false, want true")
				}
				if !listenCmd.Output.Pretty {
					t.Fatal("Output.Pretty = false, want true")
				}
				if !listenCmd.Output.IncludeMeta {
					t.Fatal("Output.IncludeMeta = false, want true")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, err := Parse(tt.args)
			if err != nil {
				t.Fatalf("Parse returned error: %v", err)
			}

			tt.check(t, cmd)
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "http positional method conflicts with -X",
			args:    []string{"http", "-X", "POST", "GET", "https://example.com"},
			wantErr: "input error: use either positional METHOD or -X/--method, not both",
		},
		{
			name:    "http shorthand body conflicts with flag body",
			args:    []string{"http", "--json", `{"name":"flag"}`, "https://example.com", "name=item"},
			wantErr: "input error: only one body source may be used: --data, --data-file, --json, request items, or --stdin-body",
		},
		{
			name:    "http form conflicts with json flag",
			args:    []string{"http", "--form", "--json", `{"name":"hgx"}`, "https://example.com"},
			wantErr: "input error: --form cannot be combined with --json",
		},
		{
			name:    "http form rejects raw json item",
			args:    []string{"http", "--form", "https://example.com", "enabled:=true"},
			wantErr: "input error: --form does not support raw JSON request items; use key=value or field@file",
		},
		{
			name:    "http multiple body sources",
			args:    []string{"http", "--data", "one", "--json", `{"two":2}`, "https://example.com"},
			wantErr: "input error: only one body source may be used: --data, --data-file, --json, or --stdin-body",
		},
		{
			name:    "http invalid cookie format",
			args:    []string{"http", "--cookie", "broken", "https://example.com"},
			wantErr: `input error: invalid cookie "broken": expected name=value`,
		},
		{
			name:    "http cookie jar conflicts with session",
			args:    []string{"http", "--cookie-jar", "jar.json", "--session", "session.json", "https://example.com"},
			wantErr: "input error: use either --cookie-jar or --session, not both",
		},
		{
			name:    "invalid shorthand raw json item",
			args:    []string{"http", "https://example.com", "enabled:=nope"},
			wantErr: `input error: invalid request item "enabled:=nope": raw JSON value must be valid JSON`,
		},
		{
			name:    "invalid header format",
			args:    []string{"http", "-H", "broken", "https://example.com"},
			wantErr: `input error: invalid header "broken": expected Key:Value`,
		},
		{
			name:    "invalid query format",
			args:    []string{"http", "--query", "broken", "https://example.com"},
			wantErr: `input error: invalid query parameter "broken": expected key=value`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.args)
			if err == nil {
				t.Fatal("Parse succeeded, want error")
			}
			if err.Error() != tt.wantErr {
				t.Fatalf("error = %q, want %q", err.Error(), tt.wantErr)
			}
			if problem.KindOf(err) != problem.KindInput {
				t.Fatalf("KindOf(err) = %q, want %q", problem.KindOf(err), problem.KindInput)
			}
		})
	}
}
