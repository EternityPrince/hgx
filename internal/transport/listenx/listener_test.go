package listenx

import (
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func TestExecuteListenOnce(t *testing.T) {
	ready := make(chan string, 1)
	resultCh := make(chan domain.ListenResult, 1)
	errCh := make(chan error, 1)

	go func() {
		result, err := execute(domain.ListenCommand{
			BindAddress: "127.0.0.1:0",
			Once:        true,
			MaxConns:    3,
			ReadTimeout: time.Second,
			Response:    domain.BodyInput{Kind: domain.BodyInputNone},
		}, bytes.NewReader(nil), func(addr string) error {
			ready <- addr
			return nil
		}, nil)
		if err != nil {
			errCh <- err
			return
		}
		resultCh <- result
	}()

	addr := <-ready
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Dial returned error: %v", err)
	}
	_, _ = conn.Write([]byte("ping"))
	_ = conn.Close()

	select {
	case err := <-errCh:
		t.Fatalf("execute returned error: %v", err)
	case result := <-resultCh:
		if result.LocalAddress != addr {
			t.Fatalf("LocalAddress = %q, want %q", result.LocalAddress, addr)
		}
		if len(result.Connections) != 1 {
			t.Fatalf("len(Connections) = %d, want 1", len(result.Connections))
		}

		event := result.Connections[0]
		if event.Index != 1 {
			t.Fatalf("Index = %d, want 1", event.Index)
		}
		if event.ReceivedBytes != 4 || string(event.Payload) != "ping" {
			t.Fatalf("event payload = %q (%d bytes), want ping/4", string(event.Payload), event.ReceivedBytes)
		}
		if event.RemoteAddress == "" || event.LocalAddress == "" {
			t.Fatalf("event addresses = %#v, want populated local/remote", event)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for listener result")
	}
}

func TestExecuteListenMultipleConnectionsWithResponse(t *testing.T) {
	ready := make(chan string, 1)
	resultCh := make(chan domain.ListenResult, 1)
	errCh := make(chan error, 1)

	go func() {
		result, err := execute(domain.ListenCommand{
			BindAddress: "127.0.0.1:0",
			MaxConns:    2,
			ReadTimeout: time.Second,
			Response:    domain.BodyInput{Kind: domain.BodyInputString, Value: "pong"},
		}, bytes.NewReader(nil), func(addr string) error {
			ready <- addr
			return nil
		}, nil)
		if err != nil {
			errCh <- err
			return
		}
		resultCh <- result
	}()

	addr := <-ready

	firstResponse := sendAndReceive(t, addr, "ping")
	secondResponse := sendAndReceive(t, addr, "pong?")

	if firstResponse != "pong" || secondResponse != "pong" {
		t.Fatalf("responses = %q and %q, want both pong", firstResponse, secondResponse)
	}

	select {
	case err := <-errCh:
		t.Fatalf("execute returned error: %v", err)
	case result := <-resultCh:
		if len(result.Connections) != 2 {
			t.Fatalf("len(Connections) = %d, want 2", len(result.Connections))
		}
		if result.Connections[0].SentBytes != 4 || string(result.Connections[0].Response) != "pong" {
			t.Fatalf("first response event = %#v, want pong/4", result.Connections[0])
		}
		if result.Connections[1].ReceivedBytes != 5 || string(result.Connections[1].Payload) != "pong?" {
			t.Fatalf("second event = %#v, want pong?/5", result.Connections[1])
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for listener result")
	}
}

func TestExecuteListenReadTimeoutEndsConnection(t *testing.T) {
	ready := make(chan string, 1)
	resultCh := make(chan domain.ListenResult, 1)
	errCh := make(chan error, 1)

	go func() {
		result, err := execute(domain.ListenCommand{
			BindAddress: "127.0.0.1:0",
			Once:        true,
			MaxConns:    1,
			ReadTimeout: 50 * time.Millisecond,
			Response:    domain.BodyInput{Kind: domain.BodyInputString, Value: "ok"},
		}, bytes.NewReader(nil), func(addr string) error {
			ready <- addr
			return nil
		}, nil)
		if err != nil {
			errCh <- err
			return
		}
		resultCh <- result
	}()

	addr := <-ready
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Dial returned error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatalf("SetReadDeadline returned error: %v", err)
	}

	_, _ = conn.Write([]byte("slow"))

	reply, err := io.ReadAll(conn)
	if err != nil && !strings.Contains(err.Error(), "use of closed network connection") {
		t.Fatalf("ReadAll returned error: %v", err)
	}
	if string(reply) != "ok" {
		t.Fatalf("reply = %q, want %q", string(reply), "ok")
	}

	select {
	case err := <-errCh:
		t.Fatalf("execute returned error: %v", err)
	case result := <-resultCh:
		if len(result.Connections) != 1 {
			t.Fatalf("len(Connections) = %d, want 1", len(result.Connections))
		}
		if string(result.Connections[0].Payload) != "slow" {
			t.Fatalf("payload = %q, want %q", string(result.Connections[0].Payload), "slow")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for listener result")
	}
}

func TestExecuteListenSessionCallsEventCallback(t *testing.T) {
	ready := make(chan string, 1)
	errCh := make(chan error, 1)
	eventsCh := make(chan domain.ListenEvent, 1)

	go func() {
		_, err := ExecuteSession(domain.ListenCommand{
			BindAddress: "127.0.0.1:0",
			Once:        true,
			MaxConns:    1,
			ReadTimeout: time.Second,
			Response:    domain.BodyInput{Kind: domain.BodyInputNone},
		}, bytes.NewReader(nil), func(addr string) error {
			ready <- addr
			return nil
		}, func(event domain.ListenEvent) error {
			eventsCh <- event
			return nil
		})
		errCh <- err
	}()

	addr := <-ready
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Dial returned error: %v", err)
	}
	_, _ = conn.Write([]byte("ping"))
	_ = conn.Close()

	select {
	case event := <-eventsCh:
		if string(event.Payload) != "ping" {
			t.Fatalf("event payload = %q, want %q", string(event.Payload), "ping")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for callback event")
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("ExecuteSession returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ExecuteSession")
	}
}

func sendAndReceive(t *testing.T, addr, payload string) string {
	t.Helper()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Dial returned error: %v", err)
	}
	defer conn.Close()

	if _, err := conn.Write([]byte(payload)); err != nil {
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

	return string(reply)
}
