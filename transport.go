package trace

import "net/http"

type transport struct {
	base http.RoundTripper
}

// Transport wraps a base RoundTripper to propagate the trace ID from context
// into outgoing request headers. If base is nil, http.DefaultTransport is used.
func Transport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &transport{base: base}
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if id := Get(req.Context()); id != "" {
		req = req.Clone(req.Context())
		req.Header.Set(Header, id)
	}
	return t.base.RoundTrip(req)
}
