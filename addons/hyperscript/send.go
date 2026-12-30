package hyperscript

// Send sends event to the element the script belongs to, or To's target,
// for an On handler there to answer.
func Send(event Trigger) *SendCommand { return &SendCommand{event: event} }

// SendCommand sends an event.
type SendCommand struct {
	event  Trigger
	detail []Field
	target Expression
}

// Detail sends fields with the event, which the handler reads with
// Listener.Taking or EventDetail.
func (send *SendCommand) Detail(fields ...Field) *SendCommand {
	send.detail = fields
	return send
}

// To sends the event to target instead.
func (send *SendCommand) To(target Expression) *SendCommand {
	send.target = target
	return send
}

// HyperscriptCommand is the hyperscript that sends.
func (send *SendCommand) HyperscriptCommand() string {
	written := "send " + send.event.Name()
	if len(send.detail) > 0 {
		written += "(" + namedArguments(send.detail) + ")"
	}
	if send.target != nil {
		written += " to " + operand(send.target)
	}
	return written
}
