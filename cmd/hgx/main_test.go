package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

var hgxBinaryPath string

func TestMain(m *testing.M) {
	repoRoot, err := repoRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	tempDir, err := os.MkdirTemp("", "hgx-e2e-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer os.RemoveAll(tempDir)

	hgxBinaryPath = filepath.Join(tempDir, "hgx")

	buildCmd := exec.Command("go", "build", "-o", hgxBinaryPath, "./cmd/hgx")
	buildCmd.Dir = repoRoot
	buildOutput, err := buildCmd.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to build hgx binary: %v\n%s", err, string(buildOutput))
		os.Exit(1)
	}

	os.Exit(m.Run())
}

func TestCLIHTTPJSONOutput(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	stdout, stderr, exitCode := runHGX(t, "", "http", "-k", "--show-tls", "--output-format", "json", server.URL)
	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	var payload struct {
		Schema struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"schema"`
		Mode   string `json:"mode"`
		Status struct {
			Code int `json:"code"`
		} `json:"status"`
		Body struct {
			Text string `json:"text"`
		} `json:"body"`
		Meta struct {
			FinalURL string `json:"final_url"`
		} `json:"meta"`
		TLS struct {
			Version string `json:"version"`
		} `json:"tls"`
	}

	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v; stdout = %q", err, stdout)
	}

	if payload.Status.Code != http.StatusOK {
		t.Fatalf("Status.Code = %d, want %d", payload.Status.Code, http.StatusOK)
	}
	if payload.Schema.Name != "hgx" || payload.Schema.Version != "v1" || payload.Mode != "http" {
		t.Fatalf("schema envelope = %#v / %q, want hgx/v1 http", payload.Schema, payload.Mode)
	}
	if payload.Body.Text != `{"ok":true}` {
		t.Fatalf("Body.Text = %q, want %q", payload.Body.Text, `{"ok":true}`)
	}
	if payload.Meta.FinalURL != server.URL {
		t.Fatalf("Meta.FinalURL = %q, want %q", payload.Meta.FinalURL, server.URL)
	}
	if payload.TLS.Version == "" {
		t.Fatal("TLS.Version is empty")
	}
}

func TestCLIHTTPTraceJSONOutput(t *testing.T) {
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

	stdout, stderr, exitCode := runHGX(t, "", "http", "--trace", "--output-format", "json", "-L", server.URL+"/redirect")
	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	var payload struct {
		Schema struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"schema"`
		Mode string `json:"mode"`
		Meta struct {
			FinalURL string `json:"final_url"`
		} `json:"meta"`
		Trace struct {
			Hops []struct {
				URL      string `json:"url"`
				Status   string `json:"status"`
				Response struct {
					Text string `json:"text"`
				} `json:"response"`
			} `json:"hops"`
		} `json:"trace"`
	}

	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v; stdout = %q", err, stdout)
	}

	if payload.Meta.FinalURL != server.URL+"/final" {
		t.Fatalf("Meta.FinalURL = %q, want %q", payload.Meta.FinalURL, server.URL+"/final")
	}
	if payload.Schema.Name != "hgx" || payload.Schema.Version != "v1" || payload.Mode != "http" {
		t.Fatalf("schema envelope = %#v / %q, want hgx/v1 http", payload.Schema, payload.Mode)
	}
	if len(payload.Trace.Hops) != 2 {
		t.Fatalf("len(Trace.Hops) = %d, want 2", len(payload.Trace.Hops))
	}
	if payload.Trace.Hops[0].Status != "302 Found" || payload.Trace.Hops[1].Status != "200 OK" {
		t.Fatalf("Trace.Hops = %#v, want redirect then final hop", payload.Trace.Hops)
	}
	if !strings.Contains(payload.Trace.Hops[1].Response.Text, "HTTP/1.1 200 OK") {
		t.Fatalf("Trace.Hops[1].Response = %#v, want raw HTTP response dump", payload.Trace.Hops[1].Response)
	}
}

func TestCLIHTTPShorthandRequestItems(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Method = %q, want %q", r.Method, http.MethodPost)
		}
		if got := r.Header.Get("X-Token"); got != "abc123" {
			t.Errorf("X-Token = %q, want %q", got, "abc123")
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want %q", got, "application/json")
		}
		if got := r.URL.Query().Get("page"); got != "2" {
			t.Errorf("page = %q, want %q", got, "2")
		}

		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("Decode returned error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"method": r.Method,
			"token":  r.Header.Get("X-Token"),
			"page":   r.URL.Query().Get("page"),
			"body":   body,
		})
	}))
	defer server.Close()

	stdout, stderr, exitCode := runHGX(
		t,
		"",
		"http",
		"--output-format", "json",
		server.URL,
		"X-Token:abc123",
		"page==2",
		"name=hgx",
		"enabled:=true",
		"count:=3",
	)
	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	var payload struct {
		Body struct {
			Text string `json:"text"`
		} `json:"body"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v; stdout = %q", err, stdout)
	}

	var response struct {
		Method string         `json:"method"`
		Token  string         `json:"token"`
		Page   string         `json:"page"`
		Body   map[string]any `json:"body"`
	}
	if err := json.Unmarshal([]byte(payload.Body.Text), &response); err != nil {
		t.Fatalf("json.Unmarshal(body.text) returned error: %v; body = %q", err, payload.Body.Text)
	}

	if response.Method != http.MethodPost {
		t.Fatalf("response.Method = %q, want %q", response.Method, http.MethodPost)
	}
	if response.Token != "abc123" || response.Page != "2" {
		t.Fatalf("response = %#v, want token/page from shorthand items", response)
	}
	if response.Body["name"] != "hgx" || response.Body["enabled"] != true || response.Body["count"] != float64(3) {
		t.Fatalf("response.Body = %#v, want shorthand JSON object", response.Body)
	}
}

func TestCLIHTTPFormURLEncoded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Method = %q, want %q", r.Method, http.MethodPost)
		}
		if got := r.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
			t.Errorf("Content-Type = %q, want %q", got, "application/x-www-form-urlencoded")
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm returned error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"method": r.Method,
			"name":   r.Form.Get("name"),
			"role":   r.Form.Get("role"),
		})
	}))
	defer server.Close()

	stdout, stderr, exitCode := runHGX(
		t,
		"",
		"http",
		"--form",
		"--output-format", "json",
		server.URL,
		"name=hgx",
		"role=cli",
	)
	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	var payload struct {
		Body struct {
			Text string `json:"text"`
		} `json:"body"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v; stdout = %q", err, stdout)
	}

	var response struct {
		Method string `json:"method"`
		Name   string `json:"name"`
		Role   string `json:"role"`
	}
	if err := json.Unmarshal([]byte(payload.Body.Text), &response); err != nil {
		t.Fatalf("json.Unmarshal(body.text) returned error: %v; body = %q", err, payload.Body.Text)
	}
	if response.Method != http.MethodPost || response.Name != "hgx" || response.Role != "cli" {
		t.Fatalf("response = %#v, want form values", response)
	}
}

func TestCLIHTTPFormMultipartFile(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "payload.txt")
	if err := os.WriteFile(filePath, []byte("hello from file"), 0o600); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Method = %q, want %q", r.Method, http.MethodPost)
		}
		if got := r.Header.Get("Content-Type"); !strings.HasPrefix(got, "multipart/form-data; boundary=") {
			t.Errorf("Content-Type = %q, want multipart/form-data", got)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("ParseMultipartForm returned error: %v", err)
		}

		file, header, err := r.FormFile("upload")
		if err != nil {
			t.Fatalf("FormFile returned error: %v", err)
		}
		defer file.Close()

		fileBody, err := io.ReadAll(file)
		if err != nil {
			t.Fatalf("ReadAll(file) returned error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"method":   r.Method,
			"note":     r.FormValue("note"),
			"filename": header.Filename,
			"body":     string(fileBody),
		})
	}))
	defer server.Close()

	stdout, stderr, exitCode := runHGX(
		t,
		"",
		"http",
		"--form",
		"--output-format", "json",
		server.URL,
		"note=hi",
		"upload@"+filePath,
	)
	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	var payload struct {
		Body struct {
			Text string `json:"text"`
		} `json:"body"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v; stdout = %q", err, stdout)
	}

	var response struct {
		Method   string `json:"method"`
		Note     string `json:"note"`
		Filename string `json:"filename"`
		Body     string `json:"body"`
	}
	if err := json.Unmarshal([]byte(payload.Body.Text), &response); err != nil {
		t.Fatalf("json.Unmarshal(body.text) returned error: %v; body = %q", err, payload.Body.Text)
	}
	if response.Method != http.MethodPost || response.Note != "hi" || response.Filename != "payload.txt" || response.Body != "hello from file" {
		t.Fatalf("response = %#v, want multipart field + uploaded file", response)
	}
}

func TestCLIHTTPCookieJar(t *testing.T) {
	var seenCookie string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie("session"); err == nil {
			seenCookie = cookie.Value
		}
		if seenCookie == "" {
			http.SetCookie(w, &http.Cookie{
				Name:     "session",
				Value:    "abc123",
				Path:     "/",
				HttpOnly: true,
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"cookie": seenCookie,
		})
	}))
	defer server.Close()

	jarPath := filepath.Join(t.TempDir(), "cookies.json")

	_, stderr, exitCode := runHGX(t, "", "http", "--cookie-jar", jarPath, "--output-format", "json", server.URL)
	if exitCode != 0 {
		t.Fatalf("first exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}

	stdout, stderr, exitCode := runHGX(t, "", "http", "--cookie-jar", jarPath, "--output-format", "json", server.URL)
	if exitCode != 0 {
		t.Fatalf("second exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	var payload struct {
		Body struct {
			Text string `json:"text"`
		} `json:"body"`
		Cookies []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"cookies"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v; stdout = %q", err, stdout)
	}
	if len(payload.Cookies) != 1 || payload.Cookies[0].Name != "session" || payload.Cookies[0].Value != "abc123" {
		t.Fatalf("payload.Cookies = %#v, want persisted session cookie", payload.Cookies)
	}
	if !strings.Contains(payload.Body.Text, `"cookie":"abc123"`) {
		t.Fatalf("body.text = %q, want echoed cookie value", payload.Body.Text)
	}
}

func TestCLIHTTPSessionPersistsAuthAndCookies(t *testing.T) {
	sessionPath := filepath.Join(t.TempDir(), "session.json")
	var authHeader string
	var seenCookie string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		if cookie, err := r.Cookie("session"); err == nil {
			seenCookie = cookie.Value
		}
		if seenCookie == "" {
			http.SetCookie(w, &http.Cookie{
				Name:     "session",
				Value:    "abc123",
				Path:     "/",
				HttpOnly: true,
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"auth":   authHeader,
			"cookie": seenCookie,
		})
	}))
	defer server.Close()

	_, stderr, exitCode := runHGX(t, "", "http", "--session", sessionPath, "--bearer", "token123", "--output-format", "json", server.URL)
	if exitCode != 0 {
		t.Fatalf("first exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}

	stdout, stderr, exitCode := runHGX(t, "", "http", "--session", sessionPath, "--output-format", "json", server.URL)
	if exitCode != 0 {
		t.Fatalf("second exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	var payload struct {
		Body struct {
			Text string `json:"text"`
		} `json:"body"`
		Cookies []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"cookies"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v; stdout = %q", err, stdout)
	}
	if len(payload.Cookies) != 1 || payload.Cookies[0].Name != "session" || payload.Cookies[0].Value != "abc123" {
		t.Fatalf("payload.Cookies = %#v, want persisted session cookie", payload.Cookies)
	}
	if !strings.Contains(payload.Body.Text, `"auth":"Bearer token123"`) || !strings.Contains(payload.Body.Text, `"cookie":"abc123"`) {
		t.Fatalf("body.text = %q, want persisted auth and cookie", payload.Body.Text)
	}
}

func TestCLITCPTextOutput(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}
	defer listener.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)

		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		data, _ := io.ReadAll(conn)
		if string(data) != "ping" {
			t.Errorf("server received %q, want %q", string(data), "ping")
			return
		}
		_, _ = conn.Write([]byte("pong"))
	}()

	stdout, stderr, exitCode := runHGX(t, "", "tcp", "--send", "ping", "--half-close", "--read-timeout", "1s", listener.Addr().String())
	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	<-done

	for _, want := range []string{
		"Meta",
		"BytesSent 4",
		"BytesReceived 4",
		"Sent (4 bytes)",
		"Received (4 bytes)",
		"pong",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout %q does not contain %q", stdout, want)
		}
	}
}

func TestCLITCPInteractiveTextOutput(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}
	defer listener.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)

		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		data, _ := io.ReadAll(conn)
		if string(data) != "ping" {
			t.Errorf("server received %q, want %q", string(data), "ping")
			return
		}
		_, _ = conn.Write([]byte("pong"))
	}()

	stdout, stderr, exitCode := runHGX(t, "ping", "tcp", "--interactive", "--read-timeout", "1s", listener.Addr().String())
	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	<-done

	if !strings.Contains(stdout, "Sent (4 bytes)") || !strings.Contains(stdout, "Received (4 bytes)") || !strings.Contains(stdout, "pong") {
		t.Fatalf("stdout = %q, want interactive sent/received output", stdout)
	}
}

func TestCLIListenTextOutput(t *testing.T) {
	addr := reserveTCPAddress(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, hgxBinaryPath, "listen", "--once", "--response", "pong", "--read-timeout", "1s", addr)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	conn := dialEventually(t, addr)
	defer conn.Close()

	if _, err := conn.Write([]byte("ping")); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}

	tcpConn, ok := conn.(*net.TCPConn)
	if !ok {
		t.Fatalf("conn = %T, want *net.TCPConn", conn)
	}
	if err := tcpConn.CloseWrite(); err != nil {
		t.Fatalf("CloseWrite returned error: %v", err)
	}

	reply, err := io.ReadAll(conn)
	if err != nil {
		t.Fatalf("ReadAll returned error: %v", err)
	}
	if string(reply) != "pong" {
		t.Fatalf("reply = %q, want %q", string(reply), "pong")
	}

	if err := cmd.Wait(); err != nil {
		t.Fatalf("Wait returned error: %v; stderr = %q", err, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}

	for _, want := range []string{
		"Listening",
		"Address " + addr,
		"Connection #1",
		"Received (4 bytes)",
		"Responded (4 bytes)",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("stdout %q does not contain %q", stdout.String(), want)
		}
	}
}

func TestCLITCPStreamJSONOutput(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}
	defer listener.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)

		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		data, _ := io.ReadAll(conn)
		if string(data) != "ping" {
			t.Errorf("server received %q, want %q", string(data), "ping")
			return
		}
		_, _ = conn.Write([]byte("pong"))
	}()

	stdout, stderr, exitCode := runHGX(t, "", "tcp", "--stream", "--output-format", "json", "--send", "ping", "--half-close", "--read-timeout", "1s", listener.Addr().String())
	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	<-done

	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) != 4 {
		t.Fatalf("len(lines) = %d, want 4; stdout = %q", len(lines), stdout)
	}

	var payload struct {
		Schema struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"schema"`
		Mode  string `json:"mode"`
		Event string `json:"event"`
	}
	if err := json.Unmarshal([]byte(lines[2]), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v; line = %q", err, lines[2])
	}
	if payload.Schema.Name != "hgx" || payload.Schema.Version != "v1" || payload.Mode != "tcp" || payload.Event != "received" {
		t.Fatalf("payload = %#v, want hgx/v1 tcp received", payload)
	}
}

func TestCLIListenStreamJSONOutput(t *testing.T) {
	addr := reserveTCPAddress(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, hgxBinaryPath, "listen", "--stream", "--output-format", "json", "--once", addr)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	conn := dialEventually(t, addr)
	defer conn.Close()
	if _, err := conn.Write([]byte("ping")); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		if err := tcpConn.CloseWrite(); err != nil {
			t.Fatalf("CloseWrite returned error: %v", err)
		}
	}

	if err := cmd.Wait(); err != nil {
		t.Fatalf("Wait returned error: %v; stderr = %q", err, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("len(lines) = %d, want 3; stdout = %q", len(lines), stdout.String())
	}

	var payload struct {
		Schema struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"schema"`
		Mode  string `json:"mode"`
		Event string `json:"event"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v; line = %q", err, lines[1])
	}
	if payload.Schema.Name != "hgx" || payload.Schema.Version != "v1" || payload.Mode != "listen" || payload.Event != "connection" {
		t.Fatalf("payload = %#v, want hgx/v1 listen connection", payload)
	}
}

func TestCLIParseErrorExitCode(t *testing.T) {
	_, stderr, exitCode := runHGX(t, "", "http", "-H", "broken", "https://example.com")
	if exitCode != 2 {
		t.Fatalf("exitCode = %d, want 2; stderr = %q", exitCode, stderr)
	}
	if !strings.Contains(stderr, `input error: invalid header "broken": expected Key:Value`) {
		t.Fatalf("stderr = %q, want parse error message", stderr)
	}
}

func TestCLIValidationErrorExitCode(t *testing.T) {
	_, stderr, exitCode := runHGX(t, "", "tcp", "--line", "127.0.0.1:9000")
	if exitCode != 1 {
		t.Fatalf("exitCode = %d, want 1; stderr = %q", exitCode, stderr)
	}
	if !strings.Contains(stderr, "validation error: tcp line mode requires --interactive or --stdin") {
		t.Fatalf("stderr = %q, want validation/not implemented message", stderr)
	}
}

func runHGX(t *testing.T, stdin string, args ...string) (stdout string, stderr string, exitCode int) {
	t.Helper()

	cmd := exec.Command(hgxBinaryPath, args...)
	cmd.Stdin = strings.NewReader(stdin)

	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut

	err := cmd.Run()
	if err == nil {
		return out.String(), errOut.String(), 0
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("Run returned unexpected error: %v", err)
	}

	return out.String(), errOut.String(), exitErr.ExitCode()
}

func reserveTCPAddress(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}
	defer listener.Close()

	return listener.Addr().String()
}

func dialEventually(t *testing.T, addr string) net.Conn {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			return conn
		}
		if time.Now().After(deadline) {
			t.Fatalf("Dial(%q) kept failing: %v", addr, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func repoRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("could not determine caller path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..")), nil
}
