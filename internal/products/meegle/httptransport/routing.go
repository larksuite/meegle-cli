// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package httptransport

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// Routing holds resolved headers and the HTTPS origins allowed to receive them.
// It is safe to reuse across clients and goroutines.
type Routing struct {
	headers map[string]string
	origins map[string]struct{}
}

// NewRouting validates and snapshots the configuration. Targets are matched by
// scheme, hostname and port. Credential header names are blocked regardless of case.
func NewRouting(headers map[string]string, targets []string, credentialHeaders ...string) (Routing, error) {
	if len(headers) == 0 {
		return Routing{}, nil
	}
	routing := Routing{
		headers: make(map[string]string, len(headers)),
		origins: make(map[string]struct{}, len(targets)),
	}
	for name, value := range headers {
		if !ValidHeaderName(name) {
			return Routing{}, fmt.Errorf("invalid routing header name %q", name)
		}
		key := http.CanonicalHeaderKey(name)
		switch key {
		case "Authorization", "Proxy-Authorization", "Cookie", "Host":
			return Routing{}, fmt.Errorf("routing header %q is reserved", key)
		}
		if _, duplicate := routing.headers[key]; duplicate {
			return Routing{}, fmt.Errorf("duplicate routing header %q", key)
		}
		for i := 0; i < len(value); i++ {
			if (value[i] < ' ' && value[i] != '\t') || value[i] == 0x7f {
				return Routing{}, fmt.Errorf("invalid value for routing header %q", key)
			}
		}
		routing.headers[key] = strings.Trim(value, " \t")
	}
	for _, credential := range credentialHeaders {
		if err := routing.ValidateCredentialHeader(credential); err != nil {
			return Routing{}, err
		}
	}
	for _, target := range targets {
		u, err := url.Parse(target)
		if err != nil || httpsAuthority(u) == "" {
			return Routing{}, fmt.Errorf("routing targets must be valid HTTPS URLs without user information")
		}
		routing.origins[httpsAuthority(u)] = struct{}{}
	}
	if len(routing.origins) == 0 {
		return Routing{}, fmt.Errorf("routing headers require at least one HTTPS target")
	}
	return routing, nil
}

// ValidateCredentialHeader checks for a credential name selected after configuration.
func (r Routing) ValidateCredentialHeader(name string) error {
	key := http.CanonicalHeaderKey(strings.TrimSpace(name))
	if _, exists := r.headers[key]; exists {
		return fmt.Errorf("routing header %q is a credential header", key)
	}
	return nil
}

func ValidHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || strings.ContainsRune("!#$%&'*+-.^_`|~", rune(c)) {
			continue
		}
		return false
	}
	return true
}

func httpsAuthority(u *url.URL) string {
	if u == nil || u.Opaque != "" || u.User != nil || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" {
		return ""
	}
	port := u.Port()
	if port == "" {
		port = "443"
	}
	return net.JoinHostPort(strings.ToLower(u.Hostname()), port)
}

// Allows reports whether a target's HTTPS origin belongs to this policy.
func (r Routing) Allows(target string) bool {
	u, err := url.Parse(target)
	return err == nil && r.allowsAuthority(httpsAuthority(u))
}

func (r Routing) allowsAuthority(authority string) bool {
	_, allowed := r.origins[authority]
	return allowed
}

// Fingerprint identifies the effective routing of a target without exposing
// header values. Explicit request headers take precedence over routing defaults.
func (r Routing) Fingerprint(target string, explicit http.Header) string {
	if len(r.headers) == 0 {
		return ""
	}
	u, err := url.Parse(target)
	if err != nil {
		return ""
	}
	authority := httpsAuthority(u)
	if !r.allowsAuthority(authority) {
		return ""
	}
	keys := make([]string, 0, len(r.headers))
	for name := range r.headers {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	hash := sha256.New()
	fmt.Fprintf(hash, "%q\n", authority)
	for _, name := range keys {
		values, exists := explicit[name]
		if !exists {
			values = []string{r.headers[name]}
		}
		fmt.Fprintf(hash, "%q %q\n", name, values)
	}
	return hex.EncodeToString(hash.Sum(nil))
}

// WrapClient reuses the supplied client's transport, cookies, timeout and
// redirect policy. Defaults are added only to the outbound request copy.
func (r Routing) WrapClient(base *http.Client) *http.Client {
	if base == nil {
		base = http.DefaultClient
	}
	if len(r.headers) == 0 {
		return base
	}
	client := *base
	transport := base.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	client.Transport = &routingTransport{routing: r, next: transport}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if base.CheckRedirect != nil {
			if err := base.CheckRedirect(req, via); err != nil {
				return err
			}
		} else if len(via) >= 10 {
			return fmt.Errorf("stopped after 10 redirects")
		}
		authority := requestAuthority(req)
		for _, hop := range via {
			if requestAuthority(hop) != authority {
				*req = *req.WithContext(context.WithValue(req.Context(), routingRedirectKey{}, true))
				break
			}
		}
		return nil
	}
	return &client
}

type routingRedirectKey struct{}

type routingTransport struct {
	routing Routing
	next    http.RoundTripper
}

func requestAuthority(req *http.Request) string {
	authority := httpsAuthority(req.URL)
	if req.Host != "" && req.Host != req.URL.Host {
		override, err := url.Parse("https://" + req.Host)
		if err != nil || override.Host != req.Host || httpsAuthority(override) != authority {
			return ""
		}
	}
	return authority
}

func (t *routingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if !t.routing.allowsAuthority(requestAuthority(req)) || req.Context().Value(routingRedirectKey{}) != nil {
		return t.next.RoundTrip(req)
	}
	outbound := req.Clone(req.Context())
	if outbound.Header == nil {
		outbound.Header = make(http.Header)
	}
	for name, value := range t.routing.headers {
		if _, set := outbound.Header[name]; !set {
			outbound.Header.Set(name, value)
		}
	}
	return t.next.RoundTrip(outbound)
}

func (t *routingTransport) CloseIdleConnections() {
	if transport, ok := t.next.(interface{ CloseIdleConnections() }); ok {
		transport.CloseIdleConnections()
	}
}
