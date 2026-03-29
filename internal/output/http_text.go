package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime"
	"strings"
	"unicode"

	"github.com/EternityPrince/hgx/internal/domain"
)

func formatHTTPText(result domain.HTTPResult, opts domain.OutputOptions, render httpRenderOptions) []byte {
	var out bytes.Buffer
	style := newStyler(opts.Pretty, render.Colorize)

	statusLine := fmt.Sprintf("%s %s", result.Proto, result.Status)
	_, _ = fmt.Fprintln(&out, style.statusLine(result.StatusCode, statusLine))

	if shouldShowMeta(opts) {
		_, _ = fmt.Fprintln(&out)
		writeSectionTitle(&out, style, "Meta")
		if result.FinalURL != "" {
			writeSectionLine(&out, style, "FinalURL", result.FinalURL)
		}
		if result.Duration > 0 {
			writeSectionLine(&out, style, "Duration", result.Duration)
		}
		writeSectionLine(&out, style, "BodyBytes", len(result.Body))
	}

	if render.ShowTLS && result.TLS != nil {
		_, _ = fmt.Fprintln(&out)
		writeSectionTitle(&out, style, "TLS")
		writeTLSSummary(&out, result.TLS, style)
	}

	if len(result.Cookies) > 0 {
		_, _ = fmt.Fprintln(&out)
		writeSectionTitle(&out, style, "Cookies")
		writeCookiesText(&out, style, result.Cookies)
	}

	if opts.Trace && result.Trace != nil {
		_, _ = fmt.Fprintln(&out)
		writeHTTPTraceText(&out, style, result.Trace)
	}

	_, _ = fmt.Fprintln(&out)
	writeSectionTitle(&out, style, "Headers")
	for _, h := range sortedHeaders(result.Headers) {
		_, _ = fmt.Fprintf(&out, "%s: %s\n", style.headerName(h.Key), h.Value)
	}

	_, _ = fmt.Fprintln(&out)
	_, _ = fmt.Fprintf(&out, "%s (%d bytes)\n", style.label("Body"), len(result.Body))

	body := formatHTTPBody(result.Body, result.Headers, style)
	if len(body) > 0 {
		_, _ = out.Write(body)
		if body[len(body)-1] != '\n' {
			_, _ = fmt.Fprintln(&out)
		}
	}

	if opts.DumpRequest && len(result.RequestDump) > 0 {
		_, _ = fmt.Fprintln(&out)
		writeRawDumpSection(&out, style, "Request", result.RequestDump)
	}

	if opts.DumpResponse && len(result.ResponseDump) > 0 {
		_, _ = fmt.Fprintln(&out)
		writeRawDumpSection(&out, style, "Response", result.ResponseDump)
	}

	return out.Bytes()
}

func writeCookiesText(out *bytes.Buffer, style styler, cookies []domain.Cookie) {
	for _, cookie := range cookies {
		line := cookie.Name + "=" + cookie.Value
		var attrs []string
		if cookie.Domain != "" {
			attrs = append(attrs, "domain="+cookie.Domain)
		}
		if cookie.Path != "" {
			attrs = append(attrs, "path="+cookie.Path)
		}
		if !cookie.Expires.IsZero() {
			attrs = append(attrs, "expires="+cookie.Expires.Format("2006-01-02"))
		}
		if cookie.Secure {
			attrs = append(attrs, "secure")
		}
		if cookie.HTTPOnly {
			attrs = append(attrs, "httpOnly")
		}
		if len(attrs) > 0 {
			line += " (" + strings.Join(attrs, ", ") + ")"
		}
		_, _ = fmt.Fprintln(out, line)
	}
}

func writeHTTPTraceText(out *bytes.Buffer, style styler, trace *domain.HTTPTrace) {
	writeSectionTitle(out, style, "Trace")
	if trace.DNSDuration > 0 {
		writeSectionLine(out, style, "DNS", trace.DNSDuration)
	}
	if trace.ConnectDuration > 0 {
		writeSectionLine(out, style, "Connect", trace.ConnectDuration)
	}
	if trace.TLSHandshakeDuration > 0 {
		writeSectionLine(out, style, "TLSHandshake", trace.TLSHandshakeDuration)
	}

	for i, hop := range trace.Hops {
		_, _ = fmt.Fprintln(out)
		writeSectionTitle(out, style, fmt.Sprintf("Hop #%d", i+1))
		if hop.Method != "" {
			writeSectionLine(out, style, "Method", hop.Method)
		}
		if hop.URL != "" {
			writeSectionLine(out, style, "URL", hop.URL)
		}
		if hop.Status != "" {
			writeSectionLine(out, style, "Status", hop.Status)
		}
		if hop.Duration > 0 {
			writeSectionLine(out, style, "Duration", hop.Duration)
		}
		if hop.FirstByteDuration > 0 {
			writeSectionLine(out, style, "FirstByte", hop.FirstByteDuration)
		}
		if hop.RemoteAddr != "" {
			writeSectionLine(out, style, "RemoteAddr", hop.RemoteAddr)
		}
		writeSectionLine(out, style, "ReusedConn", hop.ReusedConn)
		writeSectionLine(out, style, "WasIdleConn", hop.WasIdleConn)
		if hop.IdleTime > 0 {
			writeSectionLine(out, style, "IdleTime", hop.IdleTime)
		}
		if len(hop.Request) > 0 {
			_, _ = fmt.Fprintln(out)
			writeRawDumpSection(out, style, "Request", hop.Request)
		}
		if len(hop.Response) > 0 {
			_, _ = fmt.Fprintln(out)
			writeRawDumpSection(out, style, "Response", hop.Response)
		}
	}
}

func writeTLSSummary(out *bytes.Buffer, info *domain.TLSInfo, style styler) {
	if info.Version != "" {
		writeSectionLine(out, style, "Version", info.Version)
	}
	if info.CipherSuite != "" {
		writeSectionLine(out, style, "Cipher", info.CipherSuite)
	}
	if info.ServerName != "" {
		writeSectionLine(out, style, "ServerName", info.ServerName)
	}
	if info.PeerSubject != "" {
		writeSectionLine(out, style, "Subject", info.PeerSubject)
	}
	if info.PeerIssuer != "" {
		writeSectionLine(out, style, "Issuer", info.PeerIssuer)
	}
	if !info.ValidFrom.IsZero() {
		writeSectionLine(out, style, "ValidFrom", info.ValidFrom.Format("2006-01-02"))
	}
	if !info.ValidUntil.IsZero() {
		writeSectionLine(out, style, "ValidUntil", info.ValidUntil.Format("2006-01-02"))
	}
}

func formatHTTPBody(body []byte, headers []domain.Header, style styler) []byte {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return body
	}

	contentType := mediaType(headerValue(headers, "Content-Type"))

	switch {
	case isJSONContentType(contentType) || json.Valid(trimmed):
		pretty, err := prettyJSON(trimmed)
		if err == nil {
			return pretty
		}
	case isHTMLContentType(contentType) || looksLikeHTML(trimmed):
		return []byte(prettyHTML(string(trimmed), style))
	}

	return body
}

func prettyJSON(src []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, src, "", "  "); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func headerValue(headers []domain.Header, want string) string {
	for _, h := range headers {
		if strings.EqualFold(h.Key, want) {
			return h.Value
		}
	}
	return ""
}

func mediaType(raw string) string {
	if raw == "" {
		return ""
	}

	parsed, _, err := mime.ParseMediaType(raw)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(raw))
	}

	return strings.ToLower(parsed)
}

func isJSONContentType(contentType string) bool {
	return contentType == "application/json" || strings.HasSuffix(contentType, "+json")
}

func isHTMLContentType(contentType string) bool {
	return contentType == "text/html" || contentType == "application/xhtml+xml"
}

func looksLikeHTML(body []byte) bool {
	s := strings.ToLower(strings.TrimSpace(string(body)))
	return strings.HasPrefix(s, "<!doctype html") ||
		strings.HasPrefix(s, "<html") ||
		strings.Contains(s, "</html>") ||
		strings.Contains(s, "<body") ||
		strings.Contains(s, "<head")
}

func prettyHTML(src string, style styler) string {
	tokens := splitHTMLTokens(src)

	var b strings.Builder
	indent := 0

	for _, tok := range tokens {
		t := strings.TrimSpace(tok)
		if t == "" {
			continue
		}

		switch {
		case isHTMLComment(t), isHTMLDoctype(t):
			writeIndentedLine(&b, indent, style.comment(t))
		case isHTMLClosingTag(t):
			if indent > 0 {
				indent--
			}
			writeIndentedLine(&b, indent, style.htmlTag(t))
		case isHTMLTag(t):
			writeIndentedLine(&b, indent, style.htmlTag(t))
			if shouldIncreaseIndentAfterTag(t) {
				indent++
			}
		default:
			text := collapseWhitespace(t)
			if text != "" {
				writeIndentedLine(&b, indent, text)
			}
		}
	}

	return b.String()
}

func splitHTMLTokens(src string) []string {
	var tokens []string
	var current strings.Builder

	inTag := false

	for _, r := range src {
		switch {
		case r == '<' && !inTag:
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			inTag = true
			current.WriteRune(r)
		case r == '>' && inTag:
			current.WriteRune(r)
			tokens = append(tokens, current.String())
			current.Reset()
			inTag = false
		default:
			current.WriteRune(r)
		}
	}

	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}

func writeIndentedLine(b *strings.Builder, indent int, line string) {
	b.WriteString(strings.Repeat("  ", indent))
	b.WriteString(line)
	b.WriteByte('\n')
}

func collapseWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func isHTMLTag(s string) bool {
	return strings.HasPrefix(s, "<") && strings.HasSuffix(s, ">")
}

func isHTMLClosingTag(s string) bool {
	return strings.HasPrefix(s, "</")
}

func isHTMLComment(s string) bool {
	return strings.HasPrefix(s, "<!--")
}

func isHTMLDoctype(s string) bool {
	return strings.HasPrefix(strings.ToLower(s), "<!doctype")
}

func shouldIncreaseIndentAfterTag(tag string) bool {
	if !isHTMLTag(tag) {
		return false
	}
	if isHTMLClosingTag(tag) || isHTMLComment(tag) || isHTMLDoctype(tag) {
		return false
	}
	if strings.HasSuffix(tag, "/>") {
		return false
	}

	name := htmlTagName(tag)
	if name == "" {
		return false
	}

	_, isVoid := voidHTMLTags[name]
	return !isVoid
}

func htmlTagName(tag string) string {
	s := strings.TrimSpace(tag)
	s = strings.TrimPrefix(s, "<")
	s = strings.TrimPrefix(s, "/")
	s = strings.TrimPrefix(s, "!")
	s = strings.TrimPrefix(s, "?")

	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsSpace(r), r == '>', r == '/':
			return strings.ToLower(b.String())
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}

	return strings.ToLower(b.String())
}

var voidHTMLTags = map[string]struct{}{
	"area":   {},
	"base":   {},
	"br":     {},
	"col":    {},
	"embed":  {},
	"hr":     {},
	"img":    {},
	"input":  {},
	"link":   {},
	"meta":   {},
	"param":  {},
	"source": {},
	"track":  {},
	"wbr":    {},
}
