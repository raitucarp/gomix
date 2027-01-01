// Package router moves between the pages of a gomix app without reloading
// them. Each page is still a whole page, served or generated as before;
// the router fetches the next one and swaps only its outlets, the parts
// that differ, so the frame around them keeps its scroll and state.
//
// Install the addon once, then mark what changes from page to page:
//
//	Web(
//		RouterAddon(),
//		PageAt("/components/button/", PageComponent(buttonPage)),
//	)
//
//	func buttonPage(*Page) IsComponent {
//		return Div(
//			header(),
//			Router(Div(
//				sidebar(),
//				Router(article()).Outlet("components"),
//			)).Outlet("page"),
//		)
//	}
//
// Going from one component to another swaps the inner outlet alone; going
// to another section, whose inner outlet has another name, swaps the outer
// one. A page with no outlet in common, a failed request, a page in
// another language or a page that runs other scripts loads the ordinary
// way.
//
// Links are fetched as the reader shows the intent to follow them, so the
// page is often there before the click; Preload changes when, for a link
// or a region. Links marked CurrentPage or CurrentSection follow the page
// on show, and ViewTransitions animates each swap.
//
// Deferred leaves part of a page out and loads it after, from a fragment,
// with content to show while it loads and if it cannot:
//
//	Deferred(reviewsAddress).
//		Pending(Skeleton()).
//		Failed(Alert(AlertTitle(Text("The reviews could not load.")))).
//		OnSight()
package router

//gomix:alias Router

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
