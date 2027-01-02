package gomix

import (
	"net"
	"net/http"
	"strings"
)

// RateLimitKey names the client a request counts against: requests with
// the same key share a bucket.
type RateLimitKey func(request *http.Request) string

// ClientAddress keys requests by the address they came from: the client's
// own, or its proxy's when the app runs behind one. It is what RateLimit
// uses unless told otherwise.
func ClientAddress() RateLimitKey {
	return func(request *http.Request) string {
		host, _, err := net.SplitHostPort(request.RemoteAddr)
		if err != nil {
			return request.RemoteAddr
		}
		return host
	}
}

// ForwardedClientAddress keys requests by the client address the last of
// trustedProxies proxies wrote in X-Forwarded-For, for an app behind that
// many proxies of its own, such as one load balancer. A client can write
// the header too, so count only the proxies the app trusts: the addresses
// they add are the last ones.
func ForwardedClientAddress(trustedProxies int) RateLimitKey {
	direct := ClientAddress()
	return func(request *http.Request) string {
		var hops []string
		for _, header := range request.Header.Values("X-Forwarded-For") {
			for hop := range strings.SplitSeq(header, ",") {
				hops = append(hops, strings.TrimSpace(hop))
			}
		}
		if trustedProxies < 1 || len(hops) < trustedProxies {
			return direct(request)
		}
		return hops[len(hops)-trustedProxies]
	}
}

// SignedInUserKey keys requests by the user signed in, and the requests of
// visitors not signed in by their address, so a user's limit follows them
// from device to device. Needs Sessions.
func SignedInUserKey() RateLimitKey {
	address := ClientAddress()
	return func(request *http.Request) string {
		if user, signedIn := SignedInUser(heldRequest{request}); signedIn {
			return "user:" + string(user)
		}
		return "address:" + address(request)
	}
}
