package httpstate

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

const (
	cookieJarSchemaName = "hgx-http-cookie-jar"
	sessionSchemaName   = "hgx-http-session"
	schemaVersion       = "v1"
)

type Session struct {
	BasicAuth   string
	BearerToken string
	Cookies     []domain.Cookie
}

type Jar struct {
	mu      sync.Mutex
	entries map[cookieKey]storedCookie
}

type cookieKey struct {
	name     string
	domain   string
	path     string
	hostOnly bool
}

type storedCookie struct {
	cookie     domain.Cookie
	hostOnly   bool
	persistent bool
	createdAt  time.Time
}

type persistedCookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain,omitempty"`
	Path     string `json:"path,omitempty"`
	Expires  string `json:"expires,omitempty"`
	Secure   bool   `json:"secure,omitempty"`
	HTTPOnly bool   `json:"http_only,omitempty"`
	HostOnly bool   `json:"host_only,omitempty"`
}

type schemaInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type cookieJarFile struct {
	Schema  schemaInfo        `json:"schema"`
	Cookies []persistedCookie `json:"cookies,omitempty"`
}

type sessionFile struct {
	Schema      schemaInfo        `json:"schema"`
	BasicAuth   string            `json:"basic_auth,omitempty"`
	BearerToken string            `json:"bearer_token,omitempty"`
	Cookies     []persistedCookie `json:"cookies,omitempty"`
}

func NewJar() *Jar {
	return &Jar{
		entries: make(map[cookieKey]storedCookie),
	}
}

func LoadCookieJar(path string) (*Jar, error) {
	jar := NewJar()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return jar, nil
		}
		return nil, problem.Input(fmt.Sprintf("could not read cookie jar %q: %v", path, err))
	}

	var file cookieJarFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, problem.Input(fmt.Sprintf("could not parse cookie jar %q: %v", path, err))
	}
	if file.Schema.Name != cookieJarSchemaName || file.Schema.Version != schemaVersion {
		return nil, problem.Input(fmt.Sprintf("cookie jar %q has unsupported schema", path))
	}

	jar.ImportPersistentCookies(fromPersistedCookies(file.Cookies))
	return jar, nil
}

func SaveCookieJar(path string, jar *Jar) error {
	file := cookieJarFile{
		Schema: schemaInfo{
			Name:    cookieJarSchemaName,
			Version: schemaVersion,
		},
		Cookies: toPersistedCookies(jar.Snapshot()),
	}

	return writeJSONFile(path, file, "cookie jar")
}

func LoadSession(path string) (Session, *Jar, error) {
	jar := NewJar()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Session{}, jar, nil
		}
		return Session{}, nil, problem.Input(fmt.Sprintf("could not read session file %q: %v", path, err))
	}

	var file sessionFile
	if err := json.Unmarshal(data, &file); err != nil {
		return Session{}, nil, problem.Input(fmt.Sprintf("could not parse session file %q: %v", path, err))
	}
	if file.Schema.Name != sessionSchemaName || file.Schema.Version != schemaVersion {
		return Session{}, nil, problem.Input(fmt.Sprintf("session file %q has unsupported schema", path))
	}

	cookies := fromPersistedCookies(file.Cookies)
	jar.ImportPersistentCookies(cookies)

	return Session{
		BasicAuth:   file.BasicAuth,
		BearerToken: file.BearerToken,
		Cookies:     cookies,
	}, jar, nil
}

func SaveSession(path string, session Session, jar *Jar) error {
	file := sessionFile{
		Schema: schemaInfo{
			Name:    sessionSchemaName,
			Version: schemaVersion,
		},
		BasicAuth:   session.BasicAuth,
		BearerToken: session.BearerToken,
		Cookies:     toPersistedCookies(jar.Snapshot()),
	}

	return writeJSONFile(path, file, "session file")
}

func ApplySession(cmd domain.HTTPCommand, session Session) domain.HTTPCommand {
	if cmd.BasicAuth == "" {
		cmd.BasicAuth = session.BasicAuth
	}
	if cmd.BearerToken == "" {
		cmd.BearerToken = session.BearerToken
	}
	return cmd
}

func (j *Jar) ImportPersistentCookies(cookies []domain.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()

	for _, cookie := range cookies {
		stored := normalizeStoredCookie(cookie, true, time.Now())
		if stored.cookie.Name == "" {
			continue
		}
		j.entries[stored.key()] = stored
	}
}

func (j *Jar) AddRequestCookies(u *url.URL, cookies []domain.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()

	for _, cookie := range cookies {
		if cookie.Name == "" {
			continue
		}
		normalized := cookie
		if normalized.Domain == "" {
			normalized.Domain = canonicalHost(u.Hostname())
			normalized.HostOnly = true
		}
		if normalized.Path == "" {
			normalized.Path = "/"
		}
		stored := normalizeStoredCookie(normalized, false, time.Now())
		j.entries[stored.key()] = stored
	}
}

func (j *Jar) Cookies(u *url.URL) []*http.Cookie {
	j.mu.Lock()
	defer j.mu.Unlock()

	now := time.Now()
	host := canonicalHost(u.Hostname())
	path := requestPath(u)

	var matched []storedCookie
	for key, entry := range j.entries {
		if isExpired(entry.cookie, now) {
			delete(j.entries, key)
			continue
		}
		if !matchesDomain(entry, host) || !matchesPath(entry.cookie.Path, path) || (entry.cookie.Secure && u.Scheme != "https") {
			continue
		}
		matched = append(matched, entry)
	}

	sort.Slice(matched, func(i, k int) bool {
		if len(matched[i].cookie.Path) != len(matched[k].cookie.Path) {
			return len(matched[i].cookie.Path) > len(matched[k].cookie.Path)
		}
		if matched[i].createdAt != matched[k].createdAt {
			return matched[i].createdAt.Before(matched[k].createdAt)
		}
		return matched[i].cookie.Name < matched[k].cookie.Name
	})

	result := make([]*http.Cookie, 0, len(matched))
	for _, entry := range matched {
		result = append(result, toHTTPCookie(entry.cookie))
	}
	return result
}

func (j *Jar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()

	now := time.Now()
	host := canonicalHost(u.Hostname())

	for _, cookie := range cookies {
		if cookie == nil || cookie.Name == "" {
			continue
		}

		entry, ok := cookieFromHTTP(u, cookie, host, now)
		if !ok {
			continue
		}
		key := entry.key()
		if shouldDeleteCookie(entry.cookie, now) {
			delete(j.entries, key)
			continue
		}
		j.entries[key] = entry
	}
}

func (j *Jar) Snapshot() []domain.Cookie {
	j.mu.Lock()
	defer j.mu.Unlock()

	now := time.Now()
	var cookies []domain.Cookie
	for key, entry := range j.entries {
		if isExpired(entry.cookie, now) {
			delete(j.entries, key)
			continue
		}
		if !entry.persistent {
			continue
		}
		cookies = append(cookies, entry.cookie)
	}

	sort.Slice(cookies, func(i, k int) bool {
		if cookies[i].Domain != cookies[k].Domain {
			return cookies[i].Domain < cookies[k].Domain
		}
		if cookies[i].Path != cookies[k].Path {
			return cookies[i].Path < cookies[k].Path
		}
		return cookies[i].Name < cookies[k].Name
	})

	return cookies
}

func EffectiveCookies(jar *Jar, u *url.URL) []domain.Cookie {
	if jar == nil || u == nil {
		return nil
	}

	httpCookies := jar.Cookies(u)
	result := make([]domain.Cookie, 0, len(httpCookies))
	for _, cookie := range httpCookies {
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

func writeJSONFile(path string, value any, label string) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return problem.OutputWrite("could not encode "+label, err)
	}
	data = append(data, '\n')

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return problem.OutputWrite(fmt.Sprintf("could not write %s %q", label, path), err)
	}
	return nil
}

func toPersistedCookies(cookies []domain.Cookie) []persistedCookie {
	result := make([]persistedCookie, 0, len(cookies))
	for _, cookie := range cookies {
		item := persistedCookie{
			Name:     cookie.Name,
			Value:    cookie.Value,
			Domain:   cookie.Domain,
			Path:     cookie.Path,
			Secure:   cookie.Secure,
			HTTPOnly: cookie.HTTPOnly,
			HostOnly: cookie.HostOnly,
		}
		if !cookie.Expires.IsZero() {
			item.Expires = cookie.Expires.UTC().Format(time.RFC3339)
		}
		result = append(result, item)
	}
	return result
}

func fromPersistedCookies(values []persistedCookie) []domain.Cookie {
	result := make([]domain.Cookie, 0, len(values))
	for _, value := range values {
		cookie := domain.Cookie{
			Name:     value.Name,
			Value:    value.Value,
			Domain:   value.Domain,
			Path:     value.Path,
			Secure:   value.Secure,
			HTTPOnly: value.HTTPOnly,
			HostOnly: value.HostOnly,
		}
		if value.Expires != "" {
			expires, err := time.Parse(time.RFC3339, value.Expires)
			if err == nil {
				cookie.Expires = expires
			}
		}
		result = append(result, cookie)
	}
	return result
}

func cookieFromHTTP(u *url.URL, cookie *http.Cookie, host string, now time.Time) (storedCookie, bool) {
	cookieDomain := canonicalHost(strings.TrimPrefix(cookie.Domain, "."))
	hostOnly := cookieDomain == ""
	if hostOnly {
		cookieDomain = host
	} else if !domainMatches(host, cookieDomain) {
		return storedCookie{}, false
	}

	path := cookie.Path
	if path == "" {
		path = defaultCookiePath(u.Path)
	}

	return storedCookie{
		cookie: domain.Cookie{
			Name:     cookie.Name,
			Value:    cookie.Value,
			Domain:   cookieDomain,
			Path:     path,
			Expires:  cookie.Expires,
			Secure:   cookie.Secure,
			HTTPOnly: cookie.HttpOnly,
			HostOnly: hostOnly,
		},
		hostOnly:   hostOnly,
		persistent: true,
		createdAt:  now,
	}, true
}

func normalizeStoredCookie(cookie domain.Cookie, persistent bool, createdAt time.Time) storedCookie {
	cookie.Domain = canonicalHost(cookie.Domain)
	if cookie.Path == "" {
		cookie.Path = "/"
	}
	return storedCookie{
		cookie:     cookie,
		hostOnly:   cookie.HostOnly,
		persistent: persistent,
		createdAt:  createdAt,
	}
}

func (c storedCookie) key() cookieKey {
	return cookieKey{
		name:     c.cookie.Name,
		domain:   c.cookie.Domain,
		path:     c.cookie.Path,
		hostOnly: c.hostOnly,
	}
}

func canonicalHost(host string) string {
	return strings.ToLower(strings.TrimSpace(host))
}

func requestPath(u *url.URL) string {
	if u == nil || u.Path == "" {
		return "/"
	}
	return u.Path
}

func defaultCookiePath(path string) string {
	if path == "" || path[0] != '/' {
		return "/"
	}
	if path == "/" {
		return "/"
	}
	idx := strings.LastIndex(path, "/")
	if idx <= 0 {
		return "/"
	}
	return path[:idx]
}

func matchesDomain(cookie storedCookie, host string) bool {
	return domainMatchesWithMode(host, cookie.cookie.Domain, cookie.hostOnly)
}

func domainMatches(host string, domain string) bool {
	return domainMatchesWithMode(host, domain, false)
}

func domainMatchesWithMode(host string, domain string, hostOnly bool) bool {
	if hostOnly {
		return host == domain
	}
	return host == domain || strings.HasSuffix(host, "."+domain)
}

func matchesPath(cookiePath string, requestPath string) bool {
	if cookiePath == "" {
		cookiePath = "/"
	}
	if requestPath == "" {
		requestPath = "/"
	}
	if requestPath == cookiePath {
		return true
	}
	if strings.HasPrefix(requestPath, cookiePath) {
		return strings.HasSuffix(cookiePath, "/") || requestPath[len(cookiePath)] == '/'
	}
	return false
}

func shouldDeleteCookie(cookie domain.Cookie, now time.Time) bool {
	return cookie.Value == "" || isExpired(cookie, now)
}

func isExpired(cookie domain.Cookie, now time.Time) bool {
	return !cookie.Expires.IsZero() && !cookie.Expires.After(now)
}

func toHTTPCookie(cookie domain.Cookie) *http.Cookie {
	httpCookie := &http.Cookie{
		Name:     cookie.Name,
		Value:    cookie.Value,
		Path:     cookie.Path,
		Expires:  cookie.Expires,
		Secure:   cookie.Secure,
		HttpOnly: cookie.HTTPOnly,
	}
	if !cookie.HostOnly {
		httpCookie.Domain = cookie.Domain
	}
	return httpCookie
}
