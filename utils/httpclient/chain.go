package httpclient

import "net/http"

type RT func(next http.RoundTripper) http.RoundTripper

func Chain(base http.RoundTripper, roundTrippers ...RT) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	for i := len(roundTrippers) - 1; i >= 0; i-- {
		base = roundTrippers[i](base)
	}
	return base
}
