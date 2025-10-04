package middleware

import "context"

// ctxKeyRoute is a private type used as the key for storing route info in context.
type ctxKeyRoute struct{}

// WithRouteInContext returns a new context with the route string attached.
// Used to pass route information between middlewares.
func WithRouteInContext(ctx context.Context, route string) context.Context {
	return context.WithValue(ctx, ctxKeyRoute{}, route)
}

// routeFromContext extracts the route string from the context, if present.
// Returns the route and a boolean indicating presence.
func routeFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(ctxKeyRoute{}).(string)
	return v, ok
}
