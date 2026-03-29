package app

import (
	"fmt"
	"io"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/output"
	"github.com/EternityPrince/hgx/internal/problem"
	"github.com/EternityPrince/hgx/internal/transport/httpclient"
	"github.com/EternityPrince/hgx/internal/transport/listenx"
	"github.com/EternityPrince/hgx/internal/transport/tcpx"
	"github.com/EternityPrince/hgx/internal/validate"
)

func Run(cmd domain.Command, stdin io.Reader, out io.Writer) error {
	if err := validate.Command(cmd); err != nil {
		return err
	}

	switch c := cmd.(type) {
	case domain.HTTPCommand:
		result, err := httpclient.Execute(c, stdin)
		if err != nil {
			return err
		}
		return output.WriteHTTPResult(out, result, c.Output, c.TLS.ShowTLS)

	case domain.TCPCommand:
		if c.Output.Stream {
			return runTCPEventStream(c, stdin, out)
		}
		if tcpx.IsSessionCommand(c) {
			return runTCPSession(c, stdin, out)
		}

		result, err := tcpx.Execute(c, stdin)
		if err != nil {
			return err
		}
		return output.WriteTCPResult(out, result, c.Output, c.TLS.ShowTLS)

	case domain.ListenCommand:
		if c.Output.Stream {
			return runListenEventStream(c, stdin, out)
		}
		if output.ShouldStreamListenSession(c.Output) {
			return runListenSession(c, stdin, out)
		}

		result, err := listenx.Execute(c, stdin)
		if err != nil {
			return err
		}
		return output.WriteListenResult(out, result, c.Output, c.TLS.ShowTLS)

	default:
		return problem.Validation(fmt.Sprintf("unsupported command type %T", cmd))
	}
}

func runTCPSession(cmd domain.TCPCommand, stdin io.Reader, out io.Writer) error {
	if output.ShouldStreamTCPSession(out, cmd.Output) {
		result, err := tcpx.ExecuteSession(cmd, stdin, out, func(tlsInfo *domain.TLSInfo) error {
			return output.WriteTCPSessionStart(out, cmd, tlsInfo)
		})
		if err != nil {
			return err
		}
		return output.WriteTCPSessionEnd(out, result, cmd.Output)
	}

	result, err := tcpx.ExecuteSession(cmd, stdin, io.Discard, nil)
	if err != nil {
		return err
	}
	return output.WriteTCPResult(out, result, cmd.Output, cmd.TLS.ShowTLS)
}

func runListenSession(cmd domain.ListenCommand, stdin io.Reader, out io.Writer) error {
	result, err := listenx.ExecuteSession(cmd, stdin, func(localAddr string) error {
		return output.WriteListenSessionStart(out, cmd, localAddr)
	}, func(event domain.ListenEvent) error {
		return output.WriteListenSessionEvent(out, event, cmd.Output, cmd.TLS.ShowTLS)
	})
	if err != nil {
		return err
	}
	return output.WriteListenSessionEnd(out, result, cmd.Output)
}

func runTCPEventStream(cmd domain.TCPCommand, stdin io.Reader, out io.Writer) (err error) {
	writer, err := output.OpenTCPEventWriter(out, cmd.Output, cmd.TLS.ShowTLS)
	if err != nil {
		return err
	}
	defer func() {
		closeErr := writer.Close()
		if err == nil {
			err = closeErr
		}
	}()

	result, err := tcpx.ExecuteSessionWithHooks(cmd, stdin, tcpx.SessionHooks{
		OnReady: func(tlsInfo *domain.TLSInfo) error {
			return writer.Start(cmd, tlsInfo)
		},
		OnSent:     writer.Sent,
		OnReceived: writer.Received,
	})
	if err != nil {
		return err
	}
	return writer.End(result)
}

func runListenEventStream(cmd domain.ListenCommand, stdin io.Reader, out io.Writer) (err error) {
	writer, err := output.OpenListenEventWriter(out, cmd.Output, cmd.TLS.ShowTLS, true)
	if err != nil {
		return err
	}
	defer func() {
		closeErr := writer.Close()
		if err == nil {
			err = closeErr
		}
	}()

	result, err := listenx.ExecuteSession(cmd, stdin, func(localAddr string) error {
		return writer.Start(cmd, localAddr)
	}, writer.Event)
	if err != nil {
		return err
	}
	return writer.End(result)
}
