package cli

import (
	"fmt"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func parseTCP(args []string) (domain.Command, error) {
	fs := newFlagSet("tcp")

	var send string
	var sendFile string
	var stdin bool

	var connectTimeout time.Duration
	var readTimeout time.Duration
	var writeTimeout time.Duration

	var interactive bool
	var lineMode bool
	var halfClose bool
	var keepOpen bool

	var useTLS bool
	var insecure bool
	var caFile string
	var certFile string
	var keyFile string
	var serverName string
	var showTLS bool
	var tlsMin string
	var tlsMax string

	var outputPath string
	var outputFormatRaw string
	var stream bool
	var verbose bool
	var hex bool

	fs.StringVar(&send, "send", "", "Send string payload")
	fs.StringVar(&sendFile, "send-file", "", "Send payload from file")
	fs.BoolVar(&stdin, "stdin", false, "Read payload from stdin")

	fs.DurationVar(&connectTimeout, "connect-timeout", 10*time.Second, "Connect timeout")
	fs.DurationVar(&readTimeout, "read-timeout", 30*time.Second, "Read timeout")
	fs.DurationVar(&writeTimeout, "write-timeout", 30*time.Second, "Write timeout")

	fs.BoolVar(&interactive, "interactive", false, "Interactive mode")
	fs.BoolVar(&lineMode, "line", false, "Line mode")
	fs.BoolVar(&halfClose, "half-close", false, "Half-close after write")
	fs.BoolVar(&keepOpen, "keep-open", false, "Keep connection open")

	fs.BoolVar(&useTLS, "tls", false, "Use TLS")
	fs.BoolVar(&insecure, "k", false, "Skip TLS verification")
	fs.BoolVar(&insecure, "insecure", false, "Skip TLS verification")
	fs.StringVar(&caFile, "ca-file", "", "Custom CA file")
	fs.StringVar(&certFile, "cert", "", "Client certificate file")
	fs.StringVar(&keyFile, "key", "", "Client key file")
	fs.StringVar(&serverName, "server-name", "", "TLS server name (SNI)")
	fs.BoolVar(&showTLS, "show-tls", false, "Show TLS summary")
	fs.StringVar(&tlsMin, "tls-min", "", "Minimum TLS version")
	fs.StringVar(&tlsMax, "tls-max", "", "Maximum TLS version")

	fs.StringVar(&outputPath, "output", "", "Write output to file")
	fs.StringVar(&outputFormatRaw, "output-format", "text", "Output format: text|json")
	fs.BoolVar(&stream, "stream", false, "Stream long-running output as events")
	fs.BoolVar(&verbose, "verbose", false, "Verbose output")
	fs.BoolVar(&hex, "hex", false, "Render payload and response as hex")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	rest := fs.Args()
	if len(rest) != 1 {
		return nil, fmt.Errorf("usage: hgx tcp [flags] <HOST:PORT>")
	}

	inputSources := countBodySources(send, sendFile, "", stdin)
	if inputSources > 1 {
		return nil, fmt.Errorf("only one input source may be used: --send, --send-file, or --stdin")
	}

	input := domain.BodyInput{Kind: domain.BodyInputNone}

	switch {
	case send != "":
		input = domain.BodyInput{
			Kind:  domain.BodyInputString,
			Value: send,
		}
	case sendFile != "":
		input = domain.BodyInput{
			Kind:  domain.BodyInputFile,
			Value: sendFile,
		}
	case stdin:
		input = domain.BodyInput{
			Kind: domain.BodyInputStdin,
		}
	}

	outputFormat, err := parseOutputFormat(outputFormatRaw)
	if err != nil {
		return nil, err
	}

	return domain.TCPCommand{
		Address:        rest[0],
		Input:          input,
		ConnectTimeout: connectTimeout,
		ReadTimeout:    readTimeout,
		WriteTimeout:   writeTimeout,
		Interactive:    interactive,
		LineMode:       lineMode,
		HalfClose:      halfClose,
		KeepOpen:       keepOpen,
		TLS: domain.TLSOptions{
			Enabled:    useTLS,
			Insecure:   insecure,
			CAFile:     caFile,
			CertFile:   certFile,
			KeyFile:    keyFile,
			ServerName: serverName,
			ShowTLS:    showTLS,
			MinVersion: tlsMin,
			MaxVersion: tlsMax,
		},
		Output: domain.OutputOptions{
			Format:      outputFormat,
			OutputFile:  outputPath,
			Verbose:     verbose,
			Pretty:      true,
			Hex:         hex,
			IncludeMeta: true,
			Stream:      stream,
		},
	}, nil
}
