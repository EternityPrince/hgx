package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func TestRunRejectsInvalidCommandBeforeExecution(t *testing.T) {
	err := Run(domain.HTTPCommand{
		Method: "GET",
		Body:   domain.BodyInput{Kind: domain.BodyInputNone},
	}, bytes.NewReader(nil), &bytes.Buffer{})
	if err == nil {
		t.Fatal("Run succeeded, want error")
	}

	want := "validation error: http URL must not be empty"
	if err.Error() != want {
		t.Fatalf("error = %q, want %q", err.Error(), want)
	}
	if problem.KindOf(err) != problem.KindValidation {
		t.Fatalf("KindOf(err) = %q, want %q", problem.KindOf(err), problem.KindValidation)
	}
}

func TestRunTCPWritesOutput(t *testing.T) {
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

		buf := make([]byte, 4)
		_, _ = io.ReadFull(conn, buf)
		_, _ = conn.Write([]byte("pong"))
	}()

	var out bytes.Buffer
	err = Run(domain.TCPCommand{
		Address:        listener.Addr().String(),
		Input:          domain.BodyInput{Kind: domain.BodyInputString, Value: "ping"},
		HalfClose:      true,
		ConnectTimeout: time.Second,
		ReadTimeout:    time.Second,
		WriteTimeout:   time.Second,
		Output: domain.OutputOptions{
			Format: domain.OutputFormatText,
			Pretty: false,
		},
	}, bytes.NewReader(nil), &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	<-done

	got := out.String()
	if !strings.Contains(got, "Sent (4 bytes)") || !strings.Contains(got, "Received (4 bytes)") || !strings.Contains(got, "pong") {
		t.Fatalf("output = %q, want sent/received sections with pong", got)
	}
}

func TestRunTCPInteractiveWritesBufferedOutput(t *testing.T) {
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

		buf := make([]byte, 4)
		if _, err := io.ReadFull(conn, buf); err != nil {
			t.Errorf("ReadFull returned error: %v", err)
			return
		}
		if string(buf) != "ping" {
			t.Errorf("server received %q, want %q", string(buf), "ping")
			return
		}
		_, _ = conn.Write([]byte("pong"))
	}()

	var out bytes.Buffer
	err = Run(domain.TCPCommand{
		Address:        listener.Addr().String(),
		Input:          domain.BodyInput{Kind: domain.BodyInputNone},
		Interactive:    true,
		ConnectTimeout: time.Second,
		ReadTimeout:    time.Second,
		WriteTimeout:   time.Second,
		Output: domain.OutputOptions{
			Format: domain.OutputFormatText,
			Pretty: false,
		},
	}, bytes.NewBufferString("ping"), &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	<-done

	got := out.String()
	if !strings.Contains(got, "Sent (4 bytes)") || !strings.Contains(got, "Received (4 bytes)") || !strings.Contains(got, "pong") {
		t.Fatalf("output = %q, want interactive sent/received sections with pong", got)
	}
}

func TestRunListenWritesOutput(t *testing.T) {
	addr := reserveTCPAddress(t)

	var out bytes.Buffer
	errCh := make(chan error, 1)

	go func() {
		errCh <- Run(domain.ListenCommand{
			BindAddress: addr,
			Once:        true,
			MaxConns:    3,
			ReadTimeout: time.Second,
			Response:    domain.BodyInput{Kind: domain.BodyInputString, Value: "pong"},
			Output: domain.OutputOptions{
				Format: domain.OutputFormatText,
				Pretty: false,
			},
		}, bytes.NewReader(nil), &out)
	}()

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

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Run to finish")
	}

	got := out.String()
	if !strings.Contains(got, "Connection #1") || !strings.Contains(got, "Received (4 bytes)") || !strings.Contains(got, "Responded (4 bytes)") {
		t.Fatalf("output = %q, want connection details with response", got)
	}
}

func TestRunTCPStreamJSONOutput(t *testing.T) {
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

		data, err := io.ReadAll(conn)
		if err != nil {
			t.Errorf("ReadAll returned error: %v", err)
			return
		}
		if string(data) != "ping" {
			t.Errorf("server received %q, want %q", string(data), "ping")
			return
		}
		_, _ = conn.Write([]byte("pong"))
	}()

	var out bytes.Buffer
	err = Run(domain.TCPCommand{
		Address:        listener.Addr().String(),
		Input:          domain.BodyInput{Kind: domain.BodyInputString, Value: "ping"},
		HalfClose:      true,
		ConnectTimeout: time.Second,
		ReadTimeout:    time.Second,
		WriteTimeout:   time.Second,
		Output: domain.OutputOptions{
			Format: domain.OutputFormatJSON,
			Stream: true,
		},
	}, bytes.NewReader(nil), &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	<-done

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("len(lines) = %d, want 4; output = %q", len(lines), out.String())
	}

	var payload struct {
		Mode  string `json:"mode"`
		Event string `json:"event"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}
	if payload.Mode != "tcp" || payload.Event != "sent" {
		t.Fatalf("payload = %#v, want tcp sent event", payload)
	}
}

func TestRunWrapsOutputWriteError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	sinkErr := errors.New("sink failed")
	err := Run(domain.HTTPCommand{
		Method:  "GET",
		URL:     server.URL,
		Timeout: time.Second,
		Body:    domain.BodyInput{Kind: domain.BodyInputNone},
		Output: domain.OutputOptions{
			Format: domain.OutputFormatText,
			Pretty: false,
		},
	}, bytes.NewReader(nil), failingWriter{err: sinkErr})
	if err == nil {
		t.Fatal("Run succeeded, want error")
	}

	if problem.KindOf(err) != problem.KindOutputWrite {
		t.Fatalf("KindOf(err) = %q, want %q", problem.KindOf(err), problem.KindOutputWrite)
	}
	if !errors.Is(err, sinkErr) {
		t.Fatal("wrapped error does not contain sink error")
	}
}

type failingWriter struct {
	err error
}

func (w failingWriter) Write(p []byte) (int, error) {
	return 0, w.err
}

func reserveTCPAddress(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	return addr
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
