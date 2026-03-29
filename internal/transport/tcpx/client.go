package tcpx

import (
	"bytes"
	"crypto/tls"
	"errors"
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

	rawConn, err := dialer.Dial("tcp", cmd.Address)
	if err != nil {
		return domain.TCPResult{}, classifyConnectError(err)
	}
	defer rawConn.Close()

	conn := rawConn
	var tlsInfo *domain.TLSInfo

	if cmd.TLS.Enabled {
		tlsConn, info, err := wrapTLS(rawConn, cmd)
		if err != nil {
			return domain.TCPResult{}, err
		}
		conn = tlsConn
		tlsInfo = info
	}

	if err := writeRequest(conn, payload, cmd.WriteTimeout); err != nil {
		return domain.TCPResult{}, err
	}

	if cmd.HalfClose {
		if err := halfClose(rawConn, cmd.TLS.Enabled); err != nil {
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

func halfClose(rawConn net.Conn, tlsEnabled bool) error {
	if tlsEnabled {
		return problem.NotImplemented("tcp half-close is not implemented for TLS connections yet")
	}

	type closeWriter interface {
		CloseWrite() error
	}

	conn, ok := rawConn.(closeWriter)
	if !ok {
		return problem.NotImplemented("tcp half-close is not supported by this connection type")
	}

	if err := conn.CloseWrite(); err != nil {
		return err
	}

	return nil
}

func readResponse(conn net.Conn, timeout time.Duration) ([]byte, error) {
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
			return nil, classifyReadError(err)
		}
	}
}
