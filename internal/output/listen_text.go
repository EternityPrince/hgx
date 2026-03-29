package output

import (
	"bytes"
	"fmt"

	"github.com/EternityPrince/hgx/internal/domain"
)

func formatListenText(result domain.ListenResult, opts domain.OutputOptions, render listenRenderOptions) []byte {
	var out bytes.Buffer
	style := newStyler(opts.Pretty, render.Colorize)

	if shouldShowMeta(opts) {
		writeSectionTitle(&out, style, "Meta")
		writeSectionLine(&out, style, "Listener", result.LocalAddress)
		writeSectionLine(&out, style, "Connections", len(result.Connections))
		if result.Duration > 0 {
			writeSectionLine(&out, style, "Duration", result.Duration)
		}
		writeSectionLine(&out, style, "BytesReceived", totalListenReceivedBytes(result))
		writeSectionLine(&out, style, "BytesSent", totalListenSentBytes(result))
	}

	for i, event := range result.Connections {
		if i > 0 || shouldShowMeta(opts) {
			_, _ = fmt.Fprintln(&out)
		}
		writeListenEventText(&out, style, event, render)

		if i < len(result.Connections)-1 {
			_, _ = fmt.Fprintln(&out)
		}
	}

	return out.Bytes()
}

func totalListenReceivedBytes(result domain.ListenResult) int {
	total := 0
	for _, event := range result.Connections {
		total += event.ReceivedBytes
	}
	return total
}

func writeListenEventText(out *bytes.Buffer, style styler, event domain.ListenEvent, render listenRenderOptions) {
	writeSectionTitle(out, style, fmt.Sprintf("Connection #%d", event.Index))
	writeSectionLine(out, style, "Accepted", event.AcceptedAt.Format("2006-01-02T15:04:05.000000000Z07:00"))
	writeSectionLine(out, style, "Local", event.LocalAddress)
	writeSectionLine(out, style, "Remote", event.RemoteAddress)
	writeSectionLine(out, style, "BytesReceived", event.ReceivedBytes)
	writeSectionLine(out, style, "BytesSent", event.SentBytes)
	if render.ShowTLS && event.TLS != nil {
		_, _ = fmt.Fprintln(out)
		writeSectionTitle(out, style, "TLS")
		writeTLSSummary(out, event.TLS, style)
	}
	_, _ = fmt.Fprintln(out)
	writePayloadSection(out, style, "Received", event.Payload, render.Hex)
	if event.SentBytes > 0 {
		_, _ = fmt.Fprintln(out)
		writePayloadSection(out, style, "Responded", event.Response, render.Hex)
	}
}

func totalListenSentBytes(result domain.ListenResult) int {
	total := 0
	for _, event := range result.Connections {
		total += event.SentBytes
	}
	return total
}
