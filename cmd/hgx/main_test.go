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
		"Meta",
		"Connections 1",
		"Connection #1",
		"Received (4 bytes)",
		"Responded (4 bytes)",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("stdout %q does not contain %q", stdout.String(), want)
		}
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
	_, stderr, exitCode := runHGX(t, "", "tcp", "--interactive", "127.0.0.1:9000")
	if exitCode != 1 {
		t.Fatalf("exitCode = %d, want 1; stderr = %q", exitCode, stderr)
	}
	if !strings.Contains(stderr, "not implemented: tcp interactive mode is not implemented yet") {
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
