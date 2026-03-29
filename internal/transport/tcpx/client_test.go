package tcpx

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func TestExecutePlainTCP(t *testing.T) {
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
		if string(buf) != "ping" {
			t.Errorf("server received %q, want %q", string(buf), "ping")
			return
		}
		_, _ = conn.Write([]byte("pong"))
	}()

	result, err := Execute(domain.TCPCommand{
		Address:        listener.Addr().String(),
		Input:          domain.BodyInput{Kind: domain.BodyInputString, Value: "ping"},
		ConnectTimeout: time.Second,
		ReadTimeout:    time.Second,
		WriteTimeout:   time.Second,
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	<-done

	if string(result.Sent) != "ping" {
		t.Fatalf("Sent = %q, want %q", string(result.Sent), "ping")
	}
	if string(result.Received) != "pong" {
		t.Fatalf("Received = %q, want %q", string(result.Received), "pong")
	}
	if result.TLS != nil {
		t.Fatalf("TLS = %#v, want nil", result.TLS)
	}
}

func TestExecuteTCPFromStdin(t *testing.T) {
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
		_, _ = conn.Write(buf)
	}()

	result, err := Execute(domain.TCPCommand{
		Address:        listener.Addr().String(),
		Input:          domain.BodyInput{Kind: domain.BodyInputStdin},
		ConnectTimeout: time.Second,
		ReadTimeout:    time.Second,
		WriteTimeout:   time.Second,
	}, bytes.NewBufferString("ping"))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	<-done

	if string(result.Sent) != "ping" || string(result.Received) != "ping" {
		t.Fatalf("sent/received = %q/%q, want ping/ping", string(result.Sent), string(result.Received))
	}
}

func TestExecuteTCPFromFile(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}
	defer listener.Close()

	filePath := filepath.Join(t.TempDir(), "payload.txt")
	if err := os.WriteFile(filePath, []byte("ping"), 0o600); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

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

	result, err := Execute(domain.TCPCommand{
		Address:        listener.Addr().String(),
		Input:          domain.BodyInput{Kind: domain.BodyInputFile, Value: filePath},
		ConnectTimeout: time.Second,
		ReadTimeout:    time.Second,
		WriteTimeout:   time.Second,
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	<-done

	if string(result.Sent) != "ping" || string(result.Received) != "pong" {
		t.Fatalf("sent/received = %q/%q, want ping/pong", string(result.Sent), string(result.Received))
	}
}

func TestExecuteTCPHalfClose(t *testing.T) {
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
		_, _ = conn.Write([]byte("done"))
	}()

	result, err := Execute(domain.TCPCommand{
		Address:        listener.Addr().String(),
		Input:          domain.BodyInput{Kind: domain.BodyInputString, Value: "ping"},
		ConnectTimeout: time.Second,
		ReadTimeout:    time.Second,
		WriteTimeout:   time.Second,
		HalfClose:      true,
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	<-done

	if string(result.Received) != "done" {
		t.Fatalf("Received = %q, want %q", string(result.Received), "done")
	}
}

func TestExecuteTCPNoResponse(t *testing.T) {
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
		_ = conn.Close()
	}()

	result, err := Execute(domain.TCPCommand{
		Address:        listener.Addr().String(),
		Input:          domain.BodyInput{Kind: domain.BodyInputNone},
		ConnectTimeout: time.Second,
		ReadTimeout:    100 * time.Millisecond,
		WriteTimeout:   time.Second,
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	<-done

	if len(result.Received) != 0 {
		t.Fatalf("Received = %q, want empty response", string(result.Received))
	}
}

func TestExecuteTCPReadTimeoutReturnsPartialResponse(t *testing.T) {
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

		_, _ = conn.Write([]byte("po"))
		time.Sleep(150 * time.Millisecond)
	}()

	result, err := Execute(domain.TCPCommand{
		Address:        listener.Addr().String(),
		Input:          domain.BodyInput{Kind: domain.BodyInputNone},
		ConnectTimeout: time.Second,
		ReadTimeout:    50 * time.Millisecond,
		WriteTimeout:   time.Second,
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	<-done

	if string(result.Received) != "po" {
		t.Fatalf("Received = %q, want %q", string(result.Received), "po")
	}
}

func TestExecuteTLSTCP(t *testing.T) {
	certificate := mustTLSCertificate(t)
	listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{certificate},
	})
	if err != nil {
		t.Fatalf("tls.Listen returned error: %v", err)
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

	result, err := Execute(domain.TCPCommand{
		Address:        listener.Addr().String(),
		Input:          domain.BodyInput{Kind: domain.BodyInputString, Value: "ping"},
		ConnectTimeout: time.Second,
		ReadTimeout:    time.Second,
		WriteTimeout:   time.Second,
		TLS: domain.TLSOptions{
			Enabled:    true,
			Insecure:   true,
			ShowTLS:    true,
			ServerName: "localhost",
		},
	}, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	<-done

	if string(result.Received) != "pong" {
		t.Fatalf("Received = %q, want %q", string(result.Received), "pong")
	}
	if result.TLS == nil {
		t.Fatal("TLS = nil, want summary")
	}
	if result.TLS.Version == "" || result.TLS.CipherSuite == "" {
		t.Fatalf("TLS = %#v, want populated summary", result.TLS)
	}
}

func mustTLSCertificate(t *testing.T) tls.Certificate {
	t.Helper()

	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey returned error: %v", err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName: "localhost",
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		BasicConstraintsValid: true,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &privateKey.PublicKey, privateKey)
	if err != nil {
		t.Fatalf("CreateCertificate returned error: %v", err)
	}

	certificate := tls.Certificate{
		Certificate: [][]byte{der},
		PrivateKey:  privateKey,
	}

	if _, err := x509.ParseCertificate(der); err != nil {
		t.Fatalf("ParseCertificate returned error: %v", err)
	}

	return certificate
}
