package cli

import (
	"errors"
	"flag"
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
	var cookiesRaw multiValue

	var data string
	var dataFile string
	var jsonBody string
	var stdinBody bool
	var form bool

	var timeout time.Duration
	var followRedirects bool

	var basicAuth string
	var bearerToken string
	var cookieJarFile string
	var sessionFile string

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
	var trace bool
	var dumpRequest bool
	var dumpResponse bool
	var verbose bool

	fs.StringVar(&method, "X", "", "HTTP method")
	fs.StringVar(&method, "method", "", "HTTP method")

	fs.Var(&headersRaw, "H", "Header in Key:Value form")
	fs.Var(&headersRaw, "header", "Header in Key:Value form")
	fs.Var(&queryRaw, "query", "Query parameter in key=value form")
	fs.Var(&cookiesRaw, "cookie", "Cookie in name=value form")

	fs.StringVar(&data, "d", "", "Request body as string")
	fs.StringVar(&data, "data", "", "Request body as string")
	fs.StringVar(&dataFile, "data-file", "", "Read request body from file")
	fs.StringVar(&jsonBody, "json", "", "Request JSON body")
	fs.BoolVar(&stdinBody, "stdin-body", false, "Read request body from stdin")
	fs.BoolVar(&form, "form", false, "Send request body as form data")

	fs.DurationVar(&timeout, "timeout", 30*time.Second, "Request timeout")
	fs.BoolVar(&followRedirects, "L", false, "Follow redirects")
	fs.BoolVar(&followRedirects, "follow-redirects", false, "Follow redirects")

	fs.StringVar(&basicAuth, "basic", "", "Basic auth in user:pass form")
	fs.StringVar(&bearerToken, "bearer", "", "Bearer token")
	fs.StringVar(&cookieJarFile, "cookie-jar", "", "Load/save cookies in a JSON cookie jar file")
	fs.StringVar(&sessionFile, "session", "", "Load/save HTTP auth and cookies in a JSON session file")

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
	fs.BoolVar(&trace, "trace", false, "Include HTTP trace/debug info with per-hop exchanges")
	fs.BoolVar(&dumpRequest, "dump-request", false, "Include raw outbound request dump in output")
	fs.BoolVar(&dumpResponse, "dump-response", false, "Include raw inbound response dump in output")
	fs.BoolVar(&verbose, "verbose", false, "Verbose output")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil, &HelpError{Text: httpHelp()}
		}
		return nil, err
	}

	rest := fs.Args()

	method, url, requestItemsRaw, err := parseHTTPPositionals(method, rest)
	if err != nil {
		return nil, err
	}

	headers, err := parseHeaders(headersRaw)
	if err != nil {
		return nil, err
	}

	queryParams, err := parseQueryParams(queryRaw)
	if err != nil {
		return nil, err
	}
	cookies, err := parseCookies(cookiesRaw)
	if err != nil {
		return nil, err
	}

	requestItems, err := parseHTTPRequestItems(requestItemsRaw)
	if err != nil {
		return nil, err
	}

	headers = append(headers, requestItems.headers...)
	queryParams = append(queryParams, requestItems.queryParams...)

	flagBodySources := countBodySources(data, dataFile, jsonBody, stdinBody)
	bodySources := flagBodySources
	if requestItems.hasBody() {
		bodySources++
	}
	if form && jsonBody != "" {
		return nil, fmt.Errorf("--form cannot be combined with --json")
	}
	if form && requestItems.hasRawJSONBody() {
		return nil, fmt.Errorf("--form does not support raw JSON request items; use key=value or field@file")
	}
	if cookieJarFile != "" && sessionFile != "" {
		return nil, fmt.Errorf("use either --cookie-jar or --session, not both")
	}
	if bodySources > 1 {
		if requestItems.hasBody() {
			return nil, fmt.Errorf("only one body source may be used: --data, --data-file, --json, request items, or --stdin-body")
		}
		return nil, fmt.Errorf("only one body source may be used: --data, --data-file, --json, or --stdin-body")
	}

	body := domain.BodyInput{Kind: domain.BodyInputNone}
	httpForm := domain.HTTPForm{Enabled: form}

	switch {
	case data != "":
		body = domain.BodyInput{
			Kind:  domain.BodyInputString,
			Value: data,
		}
		if form && !hasHeader(headers, "Content-Type") {
			headers = append(headers, domain.Header{
				Key:   "Content-Type",
				Value: "application/x-www-form-urlencoded",
			})
		}
	case dataFile != "":
		body = domain.BodyInput{
			Kind:  domain.BodyInputFile,
			Value: dataFile,
		}
		if form && !hasHeader(headers, "Content-Type") {
			headers = append(headers, domain.Header{
				Key:   "Content-Type",
				Value: "application/x-www-form-urlencoded",
			})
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
		if form && !hasHeader(headers, "Content-Type") {
			headers = append(headers, domain.Header{
				Key:   "Content-Type",
				Value: "application/x-www-form-urlencoded",
			})
		}
	case requestItems.hasBody():
		if form {
			httpForm = requestItems.form()
		} else {
			bodyValue, err := requestItems.jsonBodyString()
			if err != nil {
				return nil, err
			}
			body = domain.BodyInput{
				Kind:  domain.BodyInputString,
				Value: bodyValue,
			}
		}
		if method == "" {
			method = "POST"
		}
		if !form && !hasHeader(headers, "Content-Type") {
			headers = append(headers, domain.Header{
				Key:   "Content-Type",
				Value: "application/json",
			})
		}
	}

	if form && method == "" && (body.Kind != domain.BodyInputNone || len(httpForm.Fields) > 0 || len(httpForm.Files) > 0) {
		method = "POST"
	}
	if method == "" {
		method = "GET"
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
		Cookies:         cookies,
		CookieJarFile:   cookieJarFile,
		SessionFile:     sessionFile,
		Body:            body,
		Form:            httpForm,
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
			Trace:        trace,
			DumpRequest:  dumpRequest,
			DumpResponse: dumpResponse,
		},
	}, nil
}
