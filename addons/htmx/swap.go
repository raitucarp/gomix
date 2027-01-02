package htmx

import (
	"strings"
	"time"
)

// swapSpecification is the value of hx-swap: a style and its modifiers.
type swapSpecification struct {
	style        SwapStyle
	transition   bool
	swapDelay    string
	settleDelay  string
	ignoreTitle  bool
	scroll       string
	scrollTarget Selector
	show         string
	showTarget   Selector
	focusScroll  string
}

// String writes the specification as hx-swap reads it.
func (swap swapSpecification) String() string {
	var words []string
	if swap.style != "" {
		words = append(words, string(swap.style))
	}
	if swap.transition {
		words = append(words, "transition:true")
	}
	if swap.swapDelay != "" {
		words = append(words, "swap:"+swap.swapDelay)
	}
	if swap.settleDelay != "" {
		words = append(words, "settle:"+swap.settleDelay)
	}
	if swap.ignoreTitle {
		words = append(words, "ignoreTitle:true")
	}
	if swap.scroll != "" {
		words = append(words, "scroll:"+swap.scroll)
	}
	if swap.scrollTarget != "" {
		words = append(words, "scrollTarget:"+quoted(swap.scrollTarget))
	}
	if swap.show != "" {
		words = append(words, "show:"+swap.show)
	}
	if swap.showTarget != "" {
		words = append(words, "showTarget:"+quoted(swap.showTarget))
	}
	if swap.focusScroll != "" {
		words = append(words, "focusScroll:"+swap.focusScroll)
	}
	return strings.Join(words, " ")
}

// writeSwap rewrites hx-swap from the specification.
func (builder *htmx) writeSwap() *htmx {
	return builder.attribute("hx-swap", builder.swap.String())
}

// Swap sets how the response goes into the target: hx-swap.
func (builder *htmx) Swap(style SwapStyle) *htmx {
	builder.swap.style = style
	return builder.writeSwap()
}

// Transition runs the swap inside a view transition, where the browser
// supports them.
func (builder *htmx) Transition() *htmx {
	builder.swap.transition = true
	return builder.writeSwap()
}

// SwapDelay waits before swapping the response in.
func (builder *htmx) SwapDelay(delay time.Duration) *htmx {
	builder.swap.swapDelay = formatDuration(delay)
	return builder.writeSwap()
}

// SettleDelay waits between the swap and the settle step, when htmx
// copies the old attributes back so CSS transitions can run.
func (builder *htmx) SettleDelay(delay time.Duration) *htmx {
	builder.swap.settleDelay = formatDuration(delay)
	return builder.writeSwap()
}

// IgnoreTitle keeps a title element in the response from changing the
// page's title.
func (builder *htmx) IgnoreTitle() *htmx {
	builder.swap.ignoreTitle = true
	return builder.writeSwap()
}

// Scroll scrolls the target to an edge after the swap.
func (builder *htmx) Scroll(position ScrollPosition) *htmx {
	builder.swap.scroll, builder.swap.scrollTarget = string(position), ""
	return builder.writeSwap()
}

// ScrollOf scrolls another element, or "window", to an edge after the
// swap.
func (builder *htmx) ScrollOf(selector Selector, position ScrollPosition) *htmx {
	builder.swap.scroll, builder.swap.scrollTarget = string(position), selector
	return builder.writeSwap()
}

// Show scrolls the page so the target's edge is in view after the swap.
func (builder *htmx) Show(position ScrollPosition) *htmx {
	builder.swap.show, builder.swap.showTarget = string(position), ""
	return builder.writeSwap()
}

// ShowOf scrolls the page so another element's edge, or the window's, is
// in view after the swap.
func (builder *htmx) ShowOf(selector Selector, position ScrollPosition) *htmx {
	builder.swap.show, builder.swap.showTarget = string(position), selector
	return builder.writeSwap()
}

// ShowNone keeps the page where it is after the swap, where htmx would
// otherwise scroll, as boosted links do.
func (builder *htmx) ShowNone() *htmx {
	builder.swap.show, builder.swap.showTarget = "none", ""
	return builder.writeSwap()
}

// FocusScroll scrolls to a focused input in the swapped content.
func (builder *htmx) FocusScroll() *htmx {
	builder.swap.focusScroll = "true"
	return builder.writeSwap()
}

// NoFocusScroll keeps the page still when the swapped content has a
// focused input.
func (builder *htmx) NoFocusScroll() *htmx {
	builder.swap.focusScroll = "false"
	return builder.writeSwap()
}
