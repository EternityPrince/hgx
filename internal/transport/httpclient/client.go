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
	"github.com/EternityPrince/hgx/internal/httpstate"
	"github.com/EternityPrince/hgx/internal/input"
	"github.com/EternityPrince/hgx/internal/problem"
	"github.com/EternityPrince/hgx/internal/tlsutil"
)

func Execute(cmd domain.HTTPCommand, stdin io.Reader) (domain.HTTPResult, error) {
	cmd, stateJar, stateSession, err := prepareHTTPState(cmd)
	if err != nil {
		return domain.HTTPResult{}, err
	}

	if cmd.BasicAuth != "" && cmd.BearerToken != "" {
		return domain.HTTPResult{}, problem.Validation("basic and bearer auth cannot be used together")
	}

	finalURL, err := buildURL(cmd.URL, cmd.QueryParams)
	if err != nil {
		return domain.HTTPResult{}, err
	}

	bodySpec, err := input.ResolveHTTPBody(cmd, stdin)
	if err != nil {
		return domain.HTTPResult{}, err
	}

	var bodyReader io.Reader
	if len(bodySpec.Bytes) > 0 {
		bodyReader = bytes.NewReader(bodySpec.Bytes)
	}

	req, err := http.NewRequest(cmd.Method, finalURL.String(), bodyReader)
	if err != nil {
		return domain.HTTPResult{}, problem.RequestBuild("could not build HTTP request", err)
	}

	for _, h := range cmd.Headers {
		req.Header.Add(h.Key, h.Value)
	}
	if bodySpec.ContentType != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", bodySpec.ContentType)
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

	traceCapture := newTraceCapture(cmd.Output)

	transport := http.DefaultTransport.(*http.Transport).Clone()
	if traceCapture.needsRawResponseWire() {
		transport.DisableCompression = true
	}
	if strings.EqualFold(finalURL.Scheme, "https") {
		tlsConfig, err := tlsutil.BuildConfig(cmd.TLS, finalURL.Host)
		if err != nil {
			return domain.HTTPResult{}, err
		}
		transport.TLSClientConfig = tlsConfig
	}

	var roundTripper http.RoundTripper = transport
	if traceCapture.needsRoundTripper() {
		roundTripper = &traceRoundTripper{
			next:    transport,
			capture: traceCapture,
		}
	}

	client := &http.Client{
		Timeout:   cmd.Timeout,
		Transport: roundTripper,
	}
	if stateJar != nil {
		stateJar.AddRequestCookies(finalURL, cmd.Cookies)
		client.Jar = stateJar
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

	presentedBody, presentedHeaders, err := normalizeResponsePresentation(resp, respBody, traceCapture.needsRawResponseWire())
	if err != nil {
		return domain.HTTPResult{}, classifyReadError(err)
	}

	return domain.HTTPResult{
		StatusCode:   resp.StatusCode,
		Status:       resp.Status,
		Proto:        resp.Proto,
		Headers:      flattenHeaders(presentedHeaders),
		Cookies:      resultCookies(resp, stateJar),
		Body:         presentedBody,
		Duration:     time.Since(start),
		FinalURL:     resp.Request.URL.String(),
		TLS:          tlsutil.SummaryFromConnectionState(resp.TLS, resp.Request.URL.Hostname()),
		Trace:        traceCapture.result(),
		RequestDump:  traceCapture.finalRequestDump(),
		ResponseDump: traceCapture.finalResponseDump(),
	}, persistHTTPState(cmd, stateJar, stateSession)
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

func prepareHTTPState(cmd domain.HTTPCommand) (domain.HTTPCommand, *httpstate.Jar, *httpstate.Session, error) {
	if cmd.CookieJarFile == "" && cmd.SessionFile == "" {
		if len(cmd.Cookies) == 0 {
			return cmd, nil, nil, nil
		}
		return cmd, httpstate.NewJar(), nil, nil
	}

	if cmd.CookieJarFile != "" {
		jar, err := httpstate.LoadCookieJar(cmd.CookieJarFile)
		if err != nil {
			return domain.HTTPCommand{}, nil, nil, err
		}
		return cmd, jar, nil, nil
	}

	session, jar, err := httpstate.LoadSession(cmd.SessionFile)
	if err != nil {
		return domain.HTTPCommand{}, nil, nil, err
	}
	applied := httpstate.ApplySession(cmd, session)
	return applied, jar, &session, nil
}

func persistHTTPState(cmd domain.HTTPCommand, jar *httpstate.Jar, session *httpstate.Session) error {
	if cmd.CookieJarFile != "" {
		return httpstate.SaveCookieJar(cmd.CookieJarFile, jar)
	}
	if cmd.SessionFile != "" && session != nil {
		return httpstate.SaveSession(cmd.SessionFile, httpstate.Session{
			BasicAuth:   cmd.BasicAuth,
			BearerToken: cmd.BearerToken,
		}, jar)
	}
	return nil
}

func resultCookies(resp *http.Response, jar *httpstate.Jar) []domain.Cookie {
	if resp == nil {
		return nil
	}
	if jar != nil {
		return httpstate.EffectiveCookies(jar, resp.Request.URL)
	}

	result := make([]domain.Cookie, 0, len(resp.Cookies()))
	for _, cookie := range resp.Cookies() {
		result = append(result, domain.Cookie{
			Name:     cookie.Name,
			Value:    cookie.Value,
			Domain:   cookie.Domain,
			Path:     cookie.Path,
			Expires:  cookie.Expires,
			Secure:   cookie.Secure,
			HTTPOnly: cookie.HttpOnly,
		})
	}
	return result
}
