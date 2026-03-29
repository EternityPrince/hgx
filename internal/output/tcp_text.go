package output

import (
	"bytes"
	"fmt"

	"github.com/EternityPrince/hgx/internal/domain"
)

func formatTCPText(result domain.TCPResult, opts domain.OutputOptions, render tcpRenderOptions) []byte {
	var out bytes.Buffer
	style := newStyler(opts.Pretty, render.Colorize)

	if shouldShowMeta(opts) {
		writeSectionTitle(&out, style, "Meta")
		writeSectionLine(&out, style, "Address", result.Address)
		if result.Duration > 0 {
			writeSectionLine(&out, style, "Duration", result.Duration)
		}
		writeSectionLine(&out, style, "BytesSent", len(result.Sent))
		writeSectionLine(&out, style, "BytesReceived", len(result.Received))
	}

	if render.ShowTLS && result.TLS != nil {
		if shouldShowMeta(opts) {
			_, _ = fmt.Fprintln(&out)
		}
		writeSectionTitle(&out, style, "TLS")
		writeTLSSummary(&out, result.TLS, style)
	}

	if shouldShowMeta(opts) || (render.ShowTLS && result.TLS != nil) {
		_, _ = fmt.Fprintln(&out)
	}

	if len(result.Sent) > 0 {
		writePayloadSection(&out, style, "Sent", result.Sent, render.Hex)
		_, _ = fmt.Fprintln(&out)
	}

	writePayloadSection(&out, style, "Received", result.Received, render.Hex)

	return out.Bytes()
}
