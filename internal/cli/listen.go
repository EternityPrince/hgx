package cli

import (
	"fmt"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func parseListen(args []string) (domain.Command, error) {
	fs := newFlagSet("listen")

	var once bool
	var maxConns int
	var readTimeout time.Duration

	var response string
	var responseFile string

	var useTLS bool
	var caFile string
	var certFile string
	var keyFile string
	var showTLS bool
	var tlsMin string
	var tlsMax string

	var outputPath string
	var outputFormatRaw string
	var stream bool
	var hex bool
	var verbose bool

	fs.BoolVar(&once, "once", false, "Accept only one connection")
	fs.IntVar(&maxConns, "max-conns", 1, "Maximum accepted connections")
	fs.DurationVar(&readTimeout, "read-timeout", 0, "Read timeout")
	fs.StringVar(&response, "response", "", "Response string")
	fs.StringVar(&responseFile, "response-file", "", "Response from file")

	fs.BoolVar(&useTLS, "tls", false, "Use TLS")
	fs.StringVar(&caFile, "ca-file", "", "Client CA file for mutual TLS")
	fs.StringVar(&certFile, "cert", "", "Server certificate file")
	fs.StringVar(&keyFile, "key", "", "Server key file")
	fs.BoolVar(&showTLS, "show-tls", false, "Show TLS summary per connection")
	fs.StringVar(&tlsMin, "tls-min", "", "Minimum TLS version")
	fs.StringVar(&tlsMax, "tls-max", "", "Maximum TLS version")

	fs.StringVar(&outputPath, "output", "", "Write output to file")
	fs.StringVar(&outputFormatRaw, "output-format", "text", "Output format: text|json")
	fs.BoolVar(&stream, "stream", false, "Stream long-running output as events")
	fs.BoolVar(&hex, "hex", false, "Render payloads as hex")
	fs.BoolVar(&verbose, "verbose", false, "Verbose output")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	rest := fs.Args()
	if len(rest) != 1 {
		return nil, fmt.Errorf("usage: hgx listen [flags] <ADDR>")
	}

	responseSources := countBodySources(response, responseFile, "", false)
	if responseSources > 1 {
		return nil, fmt.Errorf("only one response source may be used: --response or --response-file")
	}

	body := domain.BodyInput{Kind: domain.BodyInputNone}

	switch {
	case response != "":
		body = domain.BodyInput{
			Kind:  domain.BodyInputString,
			Value: response,
		}
	case responseFile != "":
		body = domain.BodyInput{
			Kind:  domain.BodyInputFile,
			Value: responseFile,
		}
	}

	outputFormat, err := parseOutputFormat(outputFormatRaw)
	if err != nil {
		return nil, err
	}

	return domain.ListenCommand{
		BindAddress: rest[0],
		Once:        once,
		MaxConns:    maxConns,
		ReadTimeout: readTimeout,
		Response:    body,
		TLS: domain.TLSOptions{
			Enabled:    useTLS,
			CAFile:     caFile,
			CertFile:   certFile,
			KeyFile:    keyFile,
			ShowTLS:    showTLS,
			MinVersion: tlsMin,
			MaxVersion: tlsMax,
		},
		Output: domain.OutputOptions{
			Format:      outputFormat,
			OutputFile:  outputPath,
			Pretty:      true,
			Hex:         hex,
			Verbose:     verbose,
			IncludeMeta: true,
			Stream:      stream,
		},
	}, nil
}
