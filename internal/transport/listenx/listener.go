package listenx

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/input"
)

func Execute(cmd domain.ListenCommand, stdin io.Reader) (domain.ListenResult, error) {
	return execute(cmd, stdin, nil)
}

func execute(cmd domain.ListenCommand, stdin io.Reader, ready func(string)) (domain.ListenResult, error) {
	response, err := input.ResolveBody(cmd.Response, stdin)
	if err != nil {
		return domain.ListenResult{}, err
	}

	listener, err := net.Listen("tcp", cmd.BindAddress)
	if err != nil {
		return domain.ListenResult{}, fmt.Errorf("could not listen on %q: %w", cmd.BindAddress, err)
	}
	defer listener.Close()

	if ready != nil {
		ready(listener.Addr().String())
	}

	start := time.Now()
	targetConns := targetConnectionCount(cmd)
	events := make([]domain.ListenEvent, 0, targetConns)

	for i := 0; i < targetConns; i++ {
		conn, err := listener.Accept()
		if err != nil {
			return domain.ListenResult{}, fmt.Errorf("could not accept connection: %w", err)
		}

		event, err := handleConnection(conn, i+1, cmd.ReadTimeout, response)
		conn.Close()
		if err != nil {
			return domain.ListenResult{}, err
		}

		events = append(events, event)
	}

	return domain.ListenResult{
		LocalAddress: listener.Addr().String(),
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

func handleConnection(conn net.Conn, index int, readTimeout time.Duration, response []byte) (domain.ListenEvent, error) {
	event := domain.ListenEvent{
		Index:         index,
		LocalAddress:  conn.LocalAddr().String(),
		RemoteAddress: conn.RemoteAddr().String(),
		AcceptedAt:    time.Now(),
	}

	payload, err := readPayload(conn, readTimeout)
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
