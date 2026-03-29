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

	var outputPath string
	var outputFormatRaw string
	var hex bool
	var verbose bool

	fs.BoolVar(&once, "once", false, "Accept only one connection")
	fs.IntVar(&maxConns, "max-conns", 1, "Maximum accepted connections")
	fs.DurationVar(&readTimeout, "read-timeout", 0, "Read timeout")
	fs.StringVar(&response, "response", "", "Response string")
	fs.StringVar(&responseFile, "response-file", "", "Response from file")

	fs.StringVar(&outputPath, "output", "", "Write output to file")
	fs.StringVar(&outputFormatRaw, "output-format", "text", "Output format: text|json")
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
		Output: domain.OutputOptions{
			Format:      outputFormat,
			OutputFile:  outputPath,
			Pretty:      true,
			Hex:         hex,
			Verbose:     verbose,
			IncludeMeta: true,
		},
	}, nil
}
