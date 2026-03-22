package trace

import "context"

// InjectHeaders reads the trace ID from ctx and sets it in the headers map.
// If headers is nil, a new map is created. The (possibly new) map is returned.
func InjectHeaders(ctx context.Context, headers map[string]string) map[string]string {
	id := Get(ctx)
	if id == "" {
		return headers
	}
	if headers == nil {
		headers = make(map[string]string)
	}
	headers[QueueHeader] = id
	return headers
}

// ExtractContext reads the trace ID from message headers and stores it in the
// context. If the header is absent, the original context is returned unchanged.
func ExtractContext(ctx context.Context, headers map[string]string) context.Context {
	if headers == nil {
		return ctx
	}
	id := headers[QueueHeader]
	if id == "" {
		return ctx
	}
	return With(ctx, id)
}
