package output

import (
	"bytes"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

type TCPEventWriter struct {
	target  outputTarget
	opts    domain.OutputOptions
	showTLS bool
	mu      sync.Mutex
}

func OpenTCPEventWriter(stdout io.Writer, opts domain.OutputOptions, showTLS bool) (*TCPEventWriter, error) {
	target, err := openOutputTarget(stdout, opts.OutputFile)
	if err != nil {
		return nil, err
	}

	return &TCPEventWriter{
		target:  target,
		opts:    opts,
		showTLS: showTLS,
	}, nil
}

func (w *TCPEventWriter) Close() error {
	return closeOutputTarget(w.target)
}

func (w *TCPEventWriter) Start(cmd domain.TCPCommand, tlsInfo *domain.TLSInfo) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	payload, err := formatTCPStreamStart(cmd, tlsInfo, w.opts, w.target.colorize)
	if err != nil {
		return err
	}
	return writeStreamPayload(w.target, payload)
}

func (w *TCPEventWriter) Sent(chunk []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	payload, err := formatTCPStreamChunk("sent", chunk, w.opts, w.target.colorize)
	if err != nil {
		return err
	}
	return writeStreamPayload(w.target, payload)
}

func (w *TCPEventWriter) Received(chunk []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	payload, err := formatTCPStreamChunk("received", chunk, w.opts, w.target.colorize)
	if err != nil {
		return err
	}
	return writeStreamPayload(w.target, payload)
}

func (w *TCPEventWriter) End(result domain.TCPResult) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	payload, err := formatTCPStreamEnd(result, w.opts, w.target.colorize)
	if err != nil {
		return err
	}
	return writeStreamPayload(w.target, payload)
}

type tcpStreamStartJSON struct {
	At          string          `json:"at"`
	Address     string          `json:"address"`
	Interactive bool            `json:"interactive,omitempty"`
	LineMode    bool            `json:"line_mode,omitempty"`
	KeepOpen    bool            `json:"keep_open,omitempty"`
	HalfClose   bool            `json:"half_close,omitempty"`
	TLS         *tlsJSONSummary `json:"tls,omitempty"`
}

type tcpStreamChunkJSON struct {
	At      string      `json:"at"`
	Bytes   int         `json:"bytes"`
	Payload payloadJSON `json:"payload"`
}

type tcpStreamEndJSON struct {
	At            string `json:"at"`
	Duration      string `json:"duration,omitempty"`
	BytesSent     int    `json:"bytes_sent"`
	BytesReceived int    `json:"bytes_received"`
}

func formatTCPStreamStart(cmd domain.TCPCommand, tlsInfo *domain.TLSInfo, opts domain.OutputOptions, colorize bool) ([]byte, error) {
	switch opts.Format {
	case domain.OutputFormatText:
		var buf bytes.Buffer
		style := newStyler(opts.Pretty, colorize)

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
		if cmd.HalfClose {
			writeSectionLine(&buf, style, "HalfClose", true)
		}
		if tlsInfo != nil && cmd.TLS.ShowTLS {
			_, _ = fmt.Fprintln(&buf)
			writeSectionTitle(&buf, style, "TLS")
			writeTLSSummary(&buf, tlsInfo, style)
		}
		_, _ = fmt.Fprintln(&buf)
		return buf.Bytes(), nil

	case domain.OutputFormatJSON:
		return formatJSONStreamEvent("tcp", "session_start", tcpStreamStartJSON{
			At:          time.Now().Format(time.RFC3339Nano),
			Address:     cmd.Address,
			Interactive: cmd.Interactive,
			LineMode:    cmd.LineMode,
			KeepOpen:    cmd.KeepOpen,
			HalfClose:   cmd.HalfClose,
			TLS:         jsonTLS(tlsInfo, cmd.TLS.ShowTLS),
		})

	default:
		return nil, unsupportedOutputFormat(opts.Format)
	}
}

func formatTCPStreamChunk(kind string, chunk []byte, opts domain.OutputOptions, colorize bool) ([]byte, error) {
	switch opts.Format {
	case domain.OutputFormatText:
		var buf bytes.Buffer
		style := newStyler(opts.Pretty, colorize)

		title := "Received"
		if kind == "sent" {
			title = "Sent"
		}
		writePayloadSection(&buf, style, title, chunk, opts.Hex)
		_, _ = fmt.Fprintln(&buf)
		return buf.Bytes(), nil

	case domain.OutputFormatJSON:
		return formatJSONStreamEvent("tcp", kind, tcpStreamChunkJSON{
			At:      time.Now().Format(time.RFC3339Nano),
			Bytes:   len(chunk),
			Payload: payloadForJSON(chunk, opts.Hex),
		})

	default:
		return nil, unsupportedOutputFormat(opts.Format)
	}
}

func formatTCPStreamEnd(result domain.TCPResult, opts domain.OutputOptions, colorize bool) ([]byte, error) {
	switch opts.Format {
	case domain.OutputFormatText:
		var buf bytes.Buffer
		style := newStyler(opts.Pretty, colorize)

		writeSectionTitle(&buf, style, "Summary")
		if result.Duration > 0 {
			writeSectionLine(&buf, style, "Duration", result.Duration)
		}
		writeSectionLine(&buf, style, "BytesSent", len(result.Sent))
		writeSectionLine(&buf, style, "BytesReceived", len(result.Received))
		return buf.Bytes(), nil

	case domain.OutputFormatJSON:
		return formatJSONStreamEvent("tcp", "session_end", tcpStreamEndJSON{
			At:            time.Now().Format(time.RFC3339Nano),
			Duration:      durationString(result.Duration),
			BytesSent:     len(result.Sent),
			BytesReceived: len(result.Received),
		})

	default:
		return nil, unsupportedOutputFormat(opts.Format)
	}
}
