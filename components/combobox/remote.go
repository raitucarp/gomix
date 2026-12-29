package combobox

import "time"

// RemoteOptions configure a combobox whose options come from the server.
// They only set htmx attributes: the page must load htmx.
type RemoteOptions struct {
	// Address is requested with GET as the user types. It answers with the
	// matching options, rendered with Item and ItemGroup, which replace
	// the listed ones.
	Address string
	// Parameter names the typed text in the request; "q" when empty.
	Parameter string
	// Delay waits for the user to pause typing before requesting;
	// 300 milliseconds when zero.
	Delay time.Duration
}

// trigger is the htmx trigger of the request.
func (remote RemoteOptions) trigger() string {
	delay := remote.Delay
	if delay == 0 {
		delay = 300 * time.Millisecond
	}
	return "input changed delay:" + delay.String()
}

// parameter is the name the typed text is sent under.
func (remote RemoteOptions) parameter() string {
	if remote.Parameter == "" {
		return "q"
	}
	return remote.Parameter
}
