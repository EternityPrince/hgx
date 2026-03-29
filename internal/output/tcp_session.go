package output

import (
	"bytes"
	"fmt"
	"io"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func ShouldStreamTCPSession(out io.Writer, opts domain.OutputOptions) bool {
	return opts.Format == domain.OutputFormatText &&
		opts.OutputFile == "" &&
		!opts.Hex &&
		IsTerminalWriter(out)
}

func WriteTCPSessionStart(out io.Writer, cmd domain.TCPCommand, tlsInfo *domain.TLSInfo) error {
	if !cmd.Output.Verbose && (!cmd.TLS.ShowTLS || tlsInfo == nil) {
		return nil
	}

	var buf bytes.Buffer
	style := newStyler(cmd.Output.Pretty, IsTerminalWriter(out))

	writeSectionTitle(&buf, style, "Session")
	writeSectionLine(&buf, style, "Address", cmd.Address)
	if cmd.Interactive {
		writeSectionLine(&buf, style, "Interactive", true)
	}
	if cmd.LineMode {
		writeSectionLine(&buf, style, "LineMode", true)
	}
	if cmd.KeepOpen {
		writeSectionLine(&buf, style, "KeepOpen", true)
	}
	if cmd.TLS.ShowTLS && tlsInfo != nil {
		_, _ = fmt.Fprintln(&buf)
		writeSectionTitle(&buf, style, "TLS")
		writeTLSSummary(&buf, tlsInfo, style)
	}
	_, _ = fmt.Fprintln(&buf)

	_, err := out.Write(buf.Bytes())
	if err != nil {
		return problem.OutputWrite("failed to write tcp session preamble", err)
	}
	return nil
}

func WriteTCPSessionEnd(out io.Writer, result domain.TCPResult, opts domain.OutputOptions) error {
	if !opts.Verbose {
		return nil
	}

	var buf bytes.Buffer
	style := newStyler(opts.Pretty, IsTerminalWriter(out))

	_, _ = fmt.Fprintln(&buf)
	writeSectionTitle(&buf, style, "Summary")
	if result.Duration > 0 {
		writeSectionLine(&buf, style, "Duration", result.Duration)
	}
	writeSectionLine(&buf, style, "BytesSent", len(result.Sent))
	writeSectionLine(&buf, style, "BytesReceived", len(result.Received))

	_, err := out.Write(buf.Bytes())
	if err != nil {
		return problem.OutputWrite("failed to write tcp session summary", err)
	}
	return nil
}
