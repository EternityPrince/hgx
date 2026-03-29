package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
)

func parseHTTP(args []string) (domain.Command, error) {
	fs := newFlagSet("http")

	var method string
	var headersRaw multiValue
	var queryRaw multiValue

	var data string
	var dataFile string
	var jsonBody string
	var stdinBody bool

	var timeout time.Duration
	var followRedirects bool

	var basicAuth string
	var bearerToken string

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
	var dumpRequest bool
	var dumpResponse bool
	var verbose bool

	fs.StringVar(&method, "X", "", "HTTP method")
	fs.StringVar(&method, "method", "", "HTTP method")

	fs.Var(&headersRaw, "H", "Header in Key:Value form")
	fs.Var(&headersRaw, "header", "Header in Key:Value form")
	fs.Var(&queryRaw, "query", "Query parameter in key=value form")

	fs.StringVar(&data, "d", "", "Request body as string")
	fs.StringVar(&data, "data", "", "Request body as string")
	fs.StringVar(&dataFile, "data-file", "", "Read request body from file")
	fs.StringVar(&jsonBody, "json", "", "Request JSON body")
	fs.BoolVar(&stdinBody, "stdin-body", false, "Read request body from stdin")

	fs.DurationVar(&timeout, "timeout", 30*time.Second, "Request timeout")
	fs.BoolVar(&followRedirects, "L", false, "Follow redirects")
	fs.BoolVar(&followRedirects, "follow-redirects", false, "Follow redirects")

	fs.StringVar(&basicAuth, "basic", "", "Basic auth in user:pass form")
	fs.StringVar(&bearerToken, "bearer", "", "Bearer token")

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
	fs.BoolVar(&dumpRequest, "dump-request", false, "Include raw outbound request dump in output")
	fs.BoolVar(&dumpResponse, "dump-response", false, "Include raw inbound response dump in output")
	fs.BoolVar(&verbose, "verbose", false, "Verbose output")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	rest := fs.Args()

	var url string
	switch len(rest) {
	case 1:
		if method == "" {
			method = "GET"
		}
		url = rest[0]
	case 2:
		if method != "" {
			return nil, fmt.Errorf("use either positional METHOD or -X/--method, not both")
		}
		method = strings.ToUpper(rest[0])
		url = rest[1]
	default:
		return nil, fmt.Errorf("usage: hgx http [flags] [METHOD] <URL>")
	}

	headers, err := parseHeaders(headersRaw)
	if err != nil {
		return nil, err
	}

	queryParams, err := parseQueryParams(queryRaw)
	if err != nil {
		return nil, err
	}

	bodySources := countBodySources(data, dataFile, jsonBody, stdinBody)
	if bodySources > 1 {
		return nil, fmt.Errorf("only one body source may be used: --data, --data-file, --json, or --stdin-body")
	}

	body := domain.BodyInput{Kind: domain.BodyInputNone}

	switch {
	case data != "":
		body = domain.BodyInput{
			Kind:  domain.BodyInputString,
			Value: data,
		}
	case dataFile != "":
		body = domain.BodyInput{
			Kind:  domain.BodyInputFile,
			Value: dataFile,
		}
	case jsonBody != "":
		body = domain.BodyInput{
			Kind:  domain.BodyInputString,
			Value: jsonBody,
		}
		if !hasHeader(headers, "Content-Type") {
			headers = append(headers, domain.Header{
				Key:   "Content-Type",
				Value: "application/json",
			})
		}
	case stdinBody:
		body = domain.BodyInput{
			Kind: domain.BodyInputStdin,
		}
	}

	outputFormat, err := parseOutputFormat(outputFormatRaw)
	if err != nil {
		return nil, err
	}

	return domain.HTTPCommand{
		Method:          strings.ToUpper(method),
		URL:             url,
		Headers:         headers,
		QueryParams:     queryParams,
		Body:            body,
		Timeout:         timeout,
		FollowRedirects: followRedirects,
		BasicAuth:       basicAuth,
		BearerToken:     bearerToken,
		TLS: domain.TLSOptions{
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
			Format:       outputFormat,
			OutputFile:   outputPath,
			Verbose:      verbose,
			Pretty:       true,
			IncludeMeta:  true,
			DumpRequest:  dumpRequest,
			DumpResponse: dumpResponse,
		},
	}, nil
}
