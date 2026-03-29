package output

import (
	"bytes"
	"fmt"
	"io"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func ShouldStreamListenSession(opts domain.OutputOptions) bool {
	return opts.Format == domain.OutputFormatText && opts.OutputFile == ""
}

func WriteListenSessionStart(out io.Writer, cmd domain.ListenCommand, localAddr string) error {
	var buf bytes.Buffer
	style := newStyler(cmd.Output.Pretty, IsTerminalWriter(out))

	writeSectionTitle(&buf, style, "Listening")
	writeSectionLine(&buf, style, "Address", localAddr)
	if cmd.TLS.Enabled {
		writeSectionLine(&buf, style, "TLS", "enabled")
	}
	if cmd.Once {
		writeSectionLine(&buf, style, "Once", true)
	} else {
		writeSectionLine(&buf, style, "MaxConns", cmd.MaxConns)
	}
	if cmd.Output.Verbose && cmd.ReadTimeout > 0 {
		writeSectionLine(&buf, style, "ReadTimeout", cmd.ReadTimeout)
	}
	_, _ = fmt.Fprintln(&buf)

	if _, err := out.Write(buf.Bytes()); err != nil {
		return problem.OutputWrite("failed to write listen session preamble", err)
	}
	return nil
}

func WriteListenSessionEvent(out io.Writer, event domain.ListenEvent, opts domain.OutputOptions, showTLS bool) error {
	var buf bytes.Buffer
	style := newStyler(opts.Pretty, IsTerminalWriter(out))

	writeListenEventText(&buf, style, event, listenRenderOptions{
		ShowTLS:  showTLS,
		Colorize: style.enabled,
		Hex:      opts.Hex,
	})
	_, _ = fmt.Fprintln(&buf)

	if _, err := out.Write(buf.Bytes()); err != nil {
		return problem.OutputWrite("failed to write listen connection event", err)
	}
	return nil
}

func WriteListenSessionEnd(out io.Writer, result domain.ListenResult, opts domain.OutputOptions) error {
	if !opts.Verbose {
		return nil
	}

	var buf bytes.Buffer
	style := newStyler(opts.Pretty, IsTerminalWriter(out))

	writeSectionTitle(&buf, style, "Summary")
	writeSectionLine(&buf, style, "Connections", len(result.Connections))
	if result.Duration > 0 {
		writeSectionLine(&buf, style, "Duration", result.Duration)
	}
	writeSectionLine(&buf, style, "BytesReceived", totalListenReceivedBytes(result))
	writeSectionLine(&buf, style, "BytesSent", totalListenSentBytes(result))

	if _, err := out.Write(buf.Bytes()); err != nil {
		return problem.OutputWrite("failed to write listen session summary", err)
	}
	return nil
}
