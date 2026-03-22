package trace

import "net/http"

// Middleware extracts X-Trace-ID from the incoming request header and stores it
// in the request context. If the header is absent, a new trace ID is generated.
// The trace ID is also set on the response header.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(Header)
		if id == "" {
			id = generateID()
		}
		ctx := With(r.Context(), id)
		w.Header().Set(Header, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
