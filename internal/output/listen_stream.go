package output

import (
	"bytes"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

type ListenEventWriter struct {
	target   outputTarget
	opts     domain.OutputOptions
	showTLS  bool
	forceEnd bool
	mu       sync.Mutex
}

func OpenListenEventWriter(stdout io.Writer, opts domain.OutputOptions, showTLS bool, forceEnd bool) (*ListenEventWriter, error) {
	target, err := openOutputTarget(stdout, opts.OutputFile)
	if err != nil {
		return nil, err
	}

	return &ListenEventWriter{
		target:   target,
		opts:     opts,
		showTLS:  showTLS,
		forceEnd: forceEnd,
	}, nil
}

func (w *ListenEventWriter) Close() error {
	return closeOutputTarget(w.target)
}

func (w *ListenEventWriter) Start(cmd domain.ListenCommand, localAddr string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	payload, err := formatListenStreamStart(cmd, localAddr, w.opts, w.target.colorize)
	if err != nil {
		return err
	}
	return writeStreamPayload(w.target, payload)
}

func (w *ListenEventWriter) Event(event domain.ListenEvent) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	payload, err := formatListenStreamEvent(event, w.opts, w.showTLS, w.target.colorize)
	if err != nil {
		return err
	}
	return writeStreamPayload(w.target, payload)
}

func (w *ListenEventWriter) End(result domain.ListenResult) error {
	if !w.forceEnd && !w.opts.Verbose {
		return nil
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	payload, err := formatListenStreamEnd(result, w.opts, w.target.colorize)
	if err != nil {
		return err
	}
	return writeStreamPayload(w.target, payload)
}

type listenStreamStartJSON struct {
	At           string `json:"at"`
	LocalAddress string `json:"local_address"`
	TLS          bool   `json:"tls"`
	Once         bool   `json:"once,omitempty"`
	MaxConns     int    `json:"max_conns,omitempty"`
	ReadTimeout  string `json:"read_timeout,omitempty"`
}

type listenStreamEndJSON struct {
	At                 string `json:"at"`
	ConnectionCount    int    `json:"connection_count"`
	Duration           string `json:"duration,omitempty"`
	TotalReceivedBytes int    `json:"total_received_bytes"`
	TotalSentBytes     int    `json:"total_sent_bytes"`
}

func formatListenStreamStart(cmd domain.ListenCommand, localAddr string, opts domain.OutputOptions, colorize bool) ([]byte, error) {
	switch opts.Format {
	case domain.OutputFormatText:
		var buf bytes.Buffer
		style := newStyler(opts.Pretty, colorize)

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
		if cmd.ReadTimeout > 0 {
			writeSectionLine(&buf, style, "ReadTimeout", cmd.ReadTimeout)
		}
		_, _ = fmt.Fprintln(&buf)
		return buf.Bytes(), nil

	case domain.OutputFormatJSON:
		return formatJSONStreamEvent("listen", "listener_start", listenStreamStartJSON{
			At:           time.Now().Format(time.RFC3339Nano),
			LocalAddress: localAddr,
			TLS:          cmd.TLS.Enabled,
			Once:         cmd.Once,
			MaxConns:     cmd.MaxConns,
			ReadTimeout:  durationString(cmd.ReadTimeout),
		})

	default:
		return nil, unsupportedOutputFormat(opts.Format)
	}
}

func formatListenStreamEvent(event domain.ListenEvent, opts domain.OutputOptions, showTLS bool, colorize bool) ([]byte, error) {
	switch opts.Format {
	case domain.OutputFormatText:
		var buf bytes.Buffer
		style := newStyler(opts.Pretty, colorize)

		writeListenEventText(&buf, style, event, listenRenderOptions{
			ShowTLS:  showTLS,
			Colorize: colorize,
			Hex:      opts.Hex,
		})
		_, _ = fmt.Fprintln(&buf)
		return buf.Bytes(), nil

	case domain.OutputFormatJSON:
		return formatJSONStreamEvent("listen", "connection", listenJSONEvent{
			Index:         event.Index,
			LocalAddress:  event.LocalAddress,
			RemoteAddress: event.RemoteAddress,
			AcceptedAt:    event.AcceptedAt.Format(time.RFC3339Nano),
			ReceivedBytes: event.ReceivedBytes,
			Payload:       payloadForJSON(event.Payload, opts.Hex),
			SentBytes:     event.SentBytes,
			Response:      payloadForJSON(event.Response, opts.Hex),
			TLS:           jsonTLS(event.TLS, showTLS),
		})

	default:
		return nil, unsupportedOutputFormat(opts.Format)
	}
}

func formatListenStreamEnd(result domain.ListenResult, opts domain.OutputOptions, colorize bool) ([]byte, error) {
	switch opts.Format {
	case domain.OutputFormatText:
		var buf bytes.Buffer
		style := newStyler(opts.Pretty, colorize)

		writeSectionTitle(&buf, style, "Summary")
		writeSectionLine(&buf, style, "Connections", len(result.Connections))
		if result.Duration > 0 {
			writeSectionLine(&buf, style, "Duration", result.Duration)
		}
		writeSectionLine(&buf, style, "BytesReceived", totalListenReceivedBytes(result))
		writeSectionLine(&buf, style, "BytesSent", totalListenSentBytes(result))
		return buf.Bytes(), nil

	case domain.OutputFormatJSON:
		return formatJSONStreamEvent("listen", "listener_end", listenStreamEndJSON{
			At:                 time.Now().Format(time.RFC3339Nano),
			ConnectionCount:    len(result.Connections),
			Duration:           durationString(result.Duration),
			TotalReceivedBytes: totalListenReceivedBytes(result),
			TotalSentBytes:     totalListenSentBytes(result),
		})

	default:
		return nil, unsupportedOutputFormat(opts.Format)
	}
}
