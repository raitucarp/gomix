package gomix

type Scope string

const (
	AppScope      Scope = "app"
	WebScope      Scope = "web"
	PageScope     Scope = "page"
	FragmentScope Scope = "fragment"
	RestScope     Scope = "rest"
	SocketScope   Scope = "ws"
	// GroupScope is what RestAPI and WebSocket both take: a group of
	// routes, and the middleware and tags it gives them.
	GroupScope  Scope = "group"
	SSEScope    Scope = "sse"
	AssetsScope Scope = "assets"
)
