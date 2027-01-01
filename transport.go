package oteldisgo

import (
	"net/http"
	"net/url"

	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

// Transport redacts Discord interaction and webhook tokens from url.full on the
// active span. Wrap it inside otelhttp.NewTransport:
//
//	otelhttp.NewTransport(oteldisgo.NewTransport(nil))
//
// In the reverse order, without otelhttp, or when otelhttp.WithFilter skips a
// request, it writes url.full onto the parent span instead.
type Transport struct {
	base http.RoundTripper
}

var _ http.RoundTripper = (*Transport)(nil)

// NewTransport wraps base (or [http.DefaultTransport] if nil) in a [Transport].
func NewTransport(base http.RoundTripper) *Transport {
	if base == nil {
		base = http.DefaultTransport
	}
	return &Transport{base: base}
}

func (t *Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL != nil {
		if span := oteltrace.SpanFromContext(r.Context()); span.IsRecording() {
			if redacted, ok := redactDiscordURL(r.URL); ok {
				span.SetAttributes(semconv.URLFull(redacted))
			}
		}
	}
	return t.base.RoundTrip(r)
}

func (t *Transport) CloseIdleConnections() {
	type closeIdler interface {
		CloseIdleConnections()
	}
	if tr, ok := t.base.(closeIdler); ok {
		tr.CloseIdleConnections()
	}
}

func redactDiscordURL(u *url.URL) (string, bool) {
	redactedRawPath, ok := redactDiscordPath(u.EscapedPath())
	if !ok {
		return "", false
	}
	unescaped, err := url.PathUnescape(redactedRawPath)
	uCopy := *u
	uCopy.User = nil
	if err != nil {
		uCopy.Path = redactedRawPath
		uCopy.RawPath = ""
	} else {
		uCopy.Path = unescaped
		uCopy.RawPath = redactedRawPath
	}
	return uCopy.String(), true
}

func redactDiscordPath(escapedPath string) (string, bool) {
	var prev2, prev1 string
	for pos := 0; ; {
		start, end, ok := nextSegment(escapedPath, pos)
		if !ok {
			return escapedPath, false
		}
		if (prev2 == "interactions" || prev2 == "webhooks") && isASCIIDigits(prev1) {
			return escapedPath[:start] + "REDACTED" + escapedPath[end:], true
		}
		prev2, prev1 = prev1, escapedPath[start:end]
		pos = end
	}
}

func nextSegment(s string, pos int) (start, end int, ok bool) {
	for pos < len(s) && s[pos] == '/' {
		pos++
	}
	if pos >= len(s) {
		return 0, 0, false
	}
	start = pos
	for pos < len(s) && s[pos] != '/' {
		pos++
	}
	return start, pos, true
}

func isASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
