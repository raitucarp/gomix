package gomix

// HeaderName names a header of a request or a response, written the way
// Go's net/http keeps it.
type HeaderName string

// The headers most APIs read and write.
const (
	HeaderAccept             HeaderName = "Accept"
	HeaderAcceptEncoding     HeaderName = "Accept-Encoding"
	HeaderAcceptLanguage     HeaderName = "Accept-Language"
	HeaderAllow              HeaderName = "Allow"
	HeaderAuthorization      HeaderName = "Authorization"
	HeaderCacheControl       HeaderName = "Cache-Control"
	HeaderContentDisposition HeaderName = "Content-Disposition"
	HeaderContentEncoding    HeaderName = "Content-Encoding"
	HeaderContentLanguage    HeaderName = "Content-Language"
	HeaderContentLength      HeaderName = "Content-Length"
	HeaderContentType        HeaderName = "Content-Type"
	HeaderCookie             HeaderName = "Cookie"
	HeaderETag               HeaderName = "Etag"
	HeaderExpires            HeaderName = "Expires"
	HeaderIfMatch            HeaderName = "If-Match"
	HeaderIfModifiedSince    HeaderName = "If-Modified-Since"
	HeaderIfNoneMatch        HeaderName = "If-None-Match"
	HeaderLastEventID        HeaderName = "Last-Event-Id"
	HeaderLastModified       HeaderName = "Last-Modified"
	HeaderLink               HeaderName = "Link"
	HeaderLocation           HeaderName = "Location"
	HeaderOrigin             HeaderName = "Origin"
	HeaderReferer            HeaderName = "Referer"
	HeaderRetryAfter         HeaderName = "Retry-After"
	HeaderSetCookie          HeaderName = "Set-Cookie"
	HeaderUserAgent          HeaderName = "User-Agent"
	HeaderVary               HeaderName = "Vary"
	HeaderWWWAuthenticate    HeaderName = "Www-Authenticate"
)
