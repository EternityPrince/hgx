package listenx

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/input"
	"github.com/EternityPrince/hgx/internal/tlsutil"
)

func Execute(cmd domain.ListenCommand, stdin io.Reader) (domain.ListenResult, error) {
	return execute(cmd, stdin, nil, nil)
}

func ExecuteSession(cmd domain.ListenCommand, stdin io.Reader, onReady func(string) error, onEvent func(domain.ListenEvent) error) (domain.ListenResult, error) {
	return execute(cmd, stdin, onReady, onEvent)
}

func execute(cmd domain.ListenCommand, stdin io.Reader, onReady func(string) error, onEvent func(domain.ListenEvent) error) (domain.ListenResult, error) {
	response, err := input.ResolveBody(cmd.Response, stdin)
	if err != nil {
		return domain.ListenResult{}, err
	}

	listener, localAddr, err := openListener(cmd)
	if err != nil {
		return domain.ListenResult{}, fmt.Errorf("could not listen on %q: %w", cmd.BindAddress, err)
	}
	defer listener.Close()

	if onReady != nil {
		if err := onReady(localAddr); err != nil {
			return domain.ListenResult{}, err
		}
	}

	start := time.Now()
	targetConns := targetConnectionCount(cmd)
	events := make([]domain.ListenEvent, 0, targetConns)

	for i := 0; i < targetConns; i++ {
		conn, err := listener.Accept()
		if err != nil {
			return domain.ListenResult{}, fmt.Errorf("could not accept connection: %w", err)
		}

		event, err := handleConnection(conn, i+1, cmd, response)
		conn.Close()
		if err != nil {
			return domain.ListenResult{}, err
		}

		events = append(events, event)
		if onEvent != nil {
			if err := onEvent(event); err != nil {
				return domain.ListenResult{}, err
			}
		}
	}

	return domain.ListenResult{
		LocalAddress: localAddr,
		Connections:  events,
		Duration:     time.Since(start),
	}, nil
}

func targetConnectionCount(cmd domain.ListenCommand) int {
	if cmd.Once {
		return 1
	}
	return cmd.MaxConns
}

func openListener(cmd domain.ListenCommand) (net.Listener, string, error) {
	rawListener, err := net.Listen("tcp", cmd.BindAddress)
	if err != nil {
		return nil, "", err
	}

	localAddr := rawListener.Addr().String()
	if !cmd.TLS.Enabled {
		return rawListener, localAddr, nil
	}

	tlsConfig, err := tlsutil.BuildServerConfig(cmd.TLS)
	if err != nil {
		rawListener.Close()
		return nil, "", err
	}

	return tls.NewListener(rawListener, tlsConfig), localAddr, nil
}

func handleConnection(conn net.Conn, index int, cmd domain.ListenCommand, response []byte) (domain.ListenEvent, error) {
	event := domain.ListenEvent{
		Index:         index,
		LocalAddress:  conn.LocalAddr().String(),
		RemoteAddress: conn.RemoteAddr().String(),
		AcceptedAt:    time.Now(),
	}

	tlsInfo, err := prepareConnection(conn, cmd)
	if err != nil {
		return domain.ListenEvent{}, err
	}
	event.TLS = tlsInfo

	payload, err := readPayload(conn, cmd.ReadTimeout)
	if err != nil {
		return domain.ListenEvent{}, err
	}
	event.Payload = payload
	event.ReceivedBytes = len(payload)

	if len(response) == 0 {
		return event, nil
	}

	written, err := writeResponse(conn, response)
	if err != nil {
		return domain.ListenEvent{}, err
	}
	event.Response = append([]byte(nil), response[:written]...)
	event.SentBytes = written

	return event, nil
}

func prepareConnection(conn net.Conn, cmd domain.ListenCommand) (*domain.TLSInfo, error) {
	tlsConn, ok := conn.(*tls.Conn)
	if !ok {
		return nil, nil
	}

	if cmd.ReadTimeout > 0 {
		if err := tlsConn.SetDeadline(time.Now().Add(cmd.ReadTimeout)); err != nil {
			return nil, err
		}
	}

	if err := tlsConn.Handshake(); err != nil {
		return nil, classifyHandshakeError(err)
	}

	if cmd.ReadTimeout > 0 {
		if err := tlsConn.SetDeadline(time.Time{}); err != nil {
			return nil, err
		}
	}

	state := tlsConn.ConnectionState()
	return tlsutil.SummaryFromConnectionState(&state, ""), nil
}

func readPayload(conn net.Conn, timeout time.Duration) ([]byte, error) {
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
			_, _ = buf.Write(chunk[:n])
		}

		switch {
		case err == nil:
			continue
		case errors.Is(err, io.EOF):
			return buf.Bytes(), nil
		case isTimeoutError(err):
			return buf.Bytes(), nil
		default:
			return nil, fmt.Errorf("could not read incoming connection payload: %w", err)
		}
	}
}

func writeResponse(conn net.Conn, response []byte) (int, error) {
	total := 0

	for len(response) > 0 {
		n, err := conn.Write(response)
		total += n
		if err != nil {
			return total, fmt.Errorf("could not write listener response: %w", err)
		}
		response = response[n:]
	}

	return total, nil
}
