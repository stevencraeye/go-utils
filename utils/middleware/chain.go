package middleware

import "net/http"

// Middleware defines a function to process middleware logic.
// It takes and returns an http.Handler.
type Middleware func(http.Handler) http.Handler

// Chain applies a list of middlewares to a handler in reverse order.
// The last middleware wraps the handler first, then the previous, etc.
func Chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

// WithRoute adds the route string to the request context for downstream usage.
// Useful for metrics, tracing, or logging middlewares.
func WithRoute(route string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			ctx = WithRouteInContext(ctx, route)
			next.ServeHTTP(rw, r.WithContext(ctx))
		})
	}
}
