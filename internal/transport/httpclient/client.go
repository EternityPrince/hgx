package httpclient

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/input"
	"github.com/EternityPrince/hgx/internal/problem"
	"github.com/EternityPrince/hgx/internal/tlsutil"
)

func Execute(cmd domain.HTTPCommand, stdin io.Reader) (domain.HTTPResult, error) {
	if cmd.BasicAuth != "" && cmd.BearerToken != "" {
		return domain.HTTPResult{}, problem.Validation("basic and bearer auth cannot be used together")
	}

	finalURL, err := buildURL(cmd.URL, cmd.QueryParams)
	if err != nil {
		return domain.HTTPResult{}, err
	}

	bodyBytes, err := input.ResolveBody(cmd.Body, stdin)
	if err != nil {
		return domain.HTTPResult{}, err
	}

	var bodyReader io.Reader
	if len(bodyBytes) > 0 {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequest(cmd.Method, finalURL.String(), bodyReader)
	if err != nil {
		return domain.HTTPResult{}, problem.RequestBuild("could not build HTTP request", err)
	}

	for _, h := range cmd.Headers {
		req.Header.Add(h.Key, h.Value)
	}

	if cmd.BasicAuth != "" {
		user, pass, ok := strings.Cut(cmd.BasicAuth, ":")
		if !ok {
			return domain.HTTPResult{}, problem.Validation("basic auth must be in user:pass form")
		}
		req.SetBasicAuth(user, pass)
	}

	if cmd.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+cmd.BearerToken)
	}

	var requestDump []byte
	if cmd.Output.DumpRequest {
		requestDump, err = dumpRequest(req, bodyBytes)
		if err != nil {
			return domain.HTTPResult{}, problem.RequestBuild("could not render HTTP request dump", err)
		}
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	if strings.EqualFold(finalURL.Scheme, "https") {
		tlsConfig, err := tlsutil.BuildConfig(cmd.TLS, finalURL.Host)
		if err != nil {
			return domain.HTTPResult{}, err
		}
		transport.TLSClientConfig = tlsConfig
	}

	client := &http.Client{
		Timeout:   cmd.Timeout,
		Transport: transport,
	}

	if !cmd.FollowRedirects {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return domain.HTTPResult{}, classifyExecutionError(err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return domain.HTTPResult{}, classifyReadError(err)
	}

	headers := flattenHeaders(resp.Header)
	var responseDump []byte
	if cmd.Output.DumpResponse {
		responseDump, err = dumpResponse(resp, respBody)
		if err != nil {
			return domain.HTTPResult{}, problem.RequestBuild("could not render HTTP response dump", err)
		}
	}

	return domain.HTTPResult{
		StatusCode:   resp.StatusCode,
		Status:       resp.Status,
		Proto:        resp.Proto,
		Headers:      headers,
		Body:         respBody,
		Duration:     time.Since(start),
		FinalURL:     resp.Request.URL.String(),
		TLS:          tlsutil.SummaryFromConnectionState(resp.TLS, resp.Request.URL.Hostname()),
		RequestDump:  requestDump,
		ResponseDump: responseDump,
	}, nil
}

func dumpRequest(req *http.Request, body []byte) ([]byte, error) {
	clone := req.Clone(req.Context())
	if len(body) > 0 {
		clone.Body = io.NopCloser(bytes.NewReader(body))
		clone.ContentLength = int64(len(body))
	}

	return httputil.DumpRequestOut(clone, true)
}

func dumpResponse(resp *http.Response, body []byte) ([]byte, error) {
	clone := new(http.Response)
	*clone = *resp
	clone.Body = io.NopCloser(bytes.NewReader(body))
	clone.ContentLength = int64(len(body))

	return httputil.DumpResponse(clone, true)
}

func buildURL(rawURL string, params []domain.QueryParam) (*url.URL, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, problem.RequestBuild(fmt.Sprintf("invalid URL %q", rawURL), err)
	}

	query := parsed.Query()
	for _, p := range params {
		query.Add(p.Key, p.Value)
	}
	parsed.RawQuery = query.Encode()

	return parsed, nil
}

func flattenHeaders(header http.Header) []domain.Header {
	var result []domain.Header

	for key, values := range header {
		for _, value := range values {
			result = append(result, domain.Header{
				Key:   key,
				Value: value,
			})
		}
	}

	return result
}
