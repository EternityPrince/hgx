package tcpx

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/input"
	"github.com/EternityPrince/hgx/internal/problem"
	"github.com/EternityPrince/hgx/internal/tlsutil"
)

func Execute(cmd domain.TCPCommand, stdin io.Reader) (domain.TCPResult, error) {
	payload, err := input.ResolveBody(cmd.Input, stdin)
	if err != nil {
		return domain.TCPResult{}, err
	}

	start := time.Now()

	dialer := net.Dialer{
		Timeout: cmd.ConnectTimeout,
	}

	rawConn, conn, tlsInfo, err := openConnection(dialer, cmd)
	if err != nil {
		return domain.TCPResult{}, err
	}
	defer rawConn.Close()

	if err := writeRequest(conn, payload, cmd.WriteTimeout); err != nil {
		return domain.TCPResult{}, err
	}

	if cmd.HalfClose {
		if err := halfClose(conn); err != nil {
			return domain.TCPResult{}, err
		}
	}

	response, err := readResponse(conn, cmd.ReadTimeout)
	if err != nil {
		return domain.TCPResult{}, err
	}

	return domain.TCPResult{
		Address:  cmd.Address,
		Sent:     payload,
		Received: response,
		Duration: time.Since(start),
		TLS:      tlsInfo,
	}, nil
}

func ExecuteSession(cmd domain.TCPCommand, stdin io.Reader, stdout io.Writer, onReady func(*domain.TLSInfo) error) (domain.TCPResult, error) {
	hooks := SessionHooks{
		OnReady: onReady,
	}
	if stdout != nil {
		hooks.OnReceived = func(chunk []byte) error {
			if _, err := stdout.Write(chunk); err != nil {
				return problem.OutputWrite("failed to write tcp session output", err)
			}
			return nil
		}
	}
	return ExecuteSessionWithHooks(cmd, stdin, hooks)
}

type SessionHooks struct {
	OnReady    func(*domain.TLSInfo) error
	OnSent     func([]byte) error
	OnReceived func([]byte) error
}

func ExecuteSessionWithHooks(cmd domain.TCPCommand, stdin io.Reader, hooks SessionHooks) (domain.TCPResult, error) {
	start := time.Now()

	dialer := net.Dialer{
		Timeout: cmd.ConnectTimeout,
	}

	rawConn, conn, tlsInfo, err := openConnection(dialer, cmd)
	if err != nil {
		return domain.TCPResult{}, err
	}
	defer rawConn.Close()

	if hooks.OnReady != nil {
		if err := hooks.OnReady(tlsInfo); err != nil {
			return domain.TCPResult{}, err
		}
	}

	readCh := make(chan readResult, 1)
	go func() {
		received, err := readResponseInto(conn, cmd.ReadTimeout, hooks.OnReceived)
		readCh <- readResult{
			payload: received,
			err:     err,
		}
	}()

	sent, inputCompleted, err := writeSessionInput(conn, cmd, stdin, hooks.OnSent)
	if err != nil {
		_ = rawConn.Close()
		received := <-readCh
		if received.err != nil {
			return domain.TCPResult{}, received.err
		}
		return domain.TCPResult{}, err
	}

	if shouldHalfCloseAfterInput(cmd, inputCompleted) {
		if err := halfClose(conn); err != nil {
			return domain.TCPResult{}, err
		}
	}

	received := <-readCh
	if received.err != nil {
		return domain.TCPResult{}, received.err
	}

	return domain.TCPResult{
		Address:  cmd.Address,
		Sent:     sent,
		Received: received.payload,
		Duration: time.Since(start),
		TLS:      tlsInfo,
	}, nil
}

func IsSessionCommand(cmd domain.TCPCommand) bool {
	return cmd.Interactive || cmd.LineMode || cmd.KeepOpen
}

type readResult struct {
	payload []byte
	err     error
}

func openConnection(dialer net.Dialer, cmd domain.TCPCommand) (net.Conn, net.Conn, *domain.TLSInfo, error) {
	rawConn, err := dialer.Dial("tcp", cmd.Address)
	if err != nil {
		return nil, nil, nil, classifyConnectError(err)
	}

	conn := rawConn
	var tlsInfo *domain.TLSInfo

	if cmd.TLS.Enabled {
		tlsConn, info, err := wrapTLS(rawConn, cmd)
		if err != nil {
			_ = rawConn.Close()
			return nil, nil, nil, err
		}
		conn = tlsConn
		tlsInfo = info
	}

	return rawConn, conn, tlsInfo, nil
}

func wrapTLS(rawConn net.Conn, cmd domain.TCPCommand) (*tls.Conn, *domain.TLSInfo, error) {
	tlsConfig, err := tlsutil.BuildConfig(cmd.TLS, cmd.Address)
	if err != nil {
		return nil, nil, err
	}

	tlsConn := tls.Client(rawConn, tlsConfig)

	if cmd.ConnectTimeout > 0 {
		if err := tlsConn.SetDeadline(time.Now().Add(cmd.ConnectTimeout)); err != nil {
			return nil, nil, err
		}
	}

	if err := tlsConn.Handshake(); err != nil {
		return nil, nil, classifyConnectError(err)
	}

	if cmd.ConnectTimeout > 0 {
		if err := tlsConn.SetDeadline(time.Time{}); err != nil {
			return nil, nil, err
		}
	}

	state := tlsConn.ConnectionState()
	return tlsConn, tlsutil.SummaryFromConnectionState(&state, tlsConfig.ServerName), nil
}

func writeRequest(conn net.Conn, payload []byte, timeout time.Duration) error {
	if timeout > 0 {
		if err := conn.SetWriteDeadline(time.Now().Add(timeout)); err != nil {
			return err
		}
		defer conn.SetWriteDeadline(time.Time{})
	}

	for len(payload) > 0 {
		written, err := conn.Write(payload)
		if err != nil {
			return classifyWriteError(err)
		}
		payload = payload[written:]
	}

	return nil
}

func halfClose(conn net.Conn) error {
	type closeWriter interface {
		CloseWrite() error
	}

	cw, ok := conn.(closeWriter)
	if !ok {
		return problem.NotImplemented("tcp half-close is not supported by this connection type")
	}

	if err := cw.CloseWrite(); err != nil {
		return fmt.Errorf("half-close tcp connection: %w", err)
	}

	return nil
}

func readResponse(conn net.Conn, timeout time.Duration) ([]byte, error) {
	return readResponseInto(conn, timeout, nil)
}

func readResponseInto(conn net.Conn, timeout time.Duration, onChunk func([]byte) error) ([]byte, error) {
	var buf bytes.Buffer
	chunk := make([]byte, 4096)

	for {
		if timeout > 0 {
			if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
				return nil, err
			}
		}

		n, err := conn.Read(chunk)
		if n > 0 {
			copied := append([]byte(nil), chunk[:n]...)
			_, _ = buf.Write(copied)
			if onChunk != nil {
				if chunkErr := onChunk(copied); chunkErr != nil {
					return nil, chunkErr
				}
			}
		}

		switch {
		case err == nil:
			continue
		case errors.Is(err, io.EOF):
			return buf.Bytes(), nil
		case isTimeoutError(err):
			return buf.Bytes(), nil
		default:
			return nil, classifyReadError(err)
		}
	}
}

func writeSessionInput(conn net.Conn, cmd domain.TCPCommand, stdin io.Reader, onChunk func([]byte) error) ([]byte, bool, error) {
	switch {
	case cmd.Interactive || cmd.Input.Kind == domain.BodyInputStdin:
		if cmd.LineMode {
			return streamLinesToConnection(conn, stdin, cmd.WriteTimeout, onChunk)
		}
		return streamReaderToConnection(conn, stdin, cmd.WriteTimeout, onChunk)

	case cmd.Input.Kind == domain.BodyInputString || cmd.Input.Kind == domain.BodyInputFile:
		payload, err := input.ResolveBody(cmd.Input, stdin)
		if err != nil {
			return nil, false, err
		}
		if err := writeRequest(conn, payload, cmd.WriteTimeout); err != nil {
			return nil, false, err
		}
		if onChunk != nil && len(payload) > 0 {
			if err := onChunk(append([]byte(nil), payload...)); err != nil {
				return nil, false, err
			}
		}
		return payload, true, nil

	default:
		return nil, false, nil
	}
}

func streamReaderToConnection(conn net.Conn, reader io.Reader, timeout time.Duration, onChunk func([]byte) error) ([]byte, bool, error) {
	var sent bytes.Buffer
	buf := make([]byte, 4096)

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			chunk := append([]byte(nil), buf[:n]...)
			if writeErr := writeRequest(conn, chunk, timeout); writeErr != nil {
				return nil, false, writeErr
			}
			if onChunk != nil {
				if err := onChunk(chunk); err != nil {
					return nil, false, err
				}
			}
			_, _ = sent.Write(chunk)
		}

		switch {
		case err == nil:
			continue
		case errors.Is(err, io.EOF):
			return sent.Bytes(), true, nil
		default:
			return nil, false, problem.Input(fmt.Sprintf("could not read tcp session input: %v", err))
		}
	}
}

func streamLinesToConnection(conn net.Conn, reader io.Reader, timeout time.Duration, onChunk func([]byte) error) ([]byte, bool, error) {
	var sent bytes.Buffer
	lineReader := bufio.NewReader(reader)

	for {
		line, err := lineReader.ReadBytes('\n')
		if len(line) > 0 {
			if writeErr := writeRequest(conn, line, timeout); writeErr != nil {
				return nil, false, writeErr
			}
			if onChunk != nil {
				if err := onChunk(append([]byte(nil), line...)); err != nil {
					return nil, false, err
				}
			}
			_, _ = sent.Write(line)
		}

		switch {
		case err == nil:
			continue
		case errors.Is(err, io.EOF):
			return sent.Bytes(), true, nil
		default:
			return nil, false, problem.Input(fmt.Sprintf("could not read tcp session input line: %v", err))
		}
	}
}

func shouldHalfCloseAfterInput(cmd domain.TCPCommand, inputCompleted bool) bool {
	if !inputCompleted {
		return false
	}
	if cmd.KeepOpen {
		return false
	}
	if cmd.HalfClose {
		return true
	}

	return cmd.Interactive || cmd.LineMode || cmd.Input.Kind == domain.BodyInputStdin
}
