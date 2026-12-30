// Package router moves between the pages of a gomix app without reloading
// them, on htmx. Each page is still a whole page, served or generated as
// before; the router fetches the next one and swaps only its outlets, the
// parts that differ, so the frame around them keeps its scroll and state.
//
//	Web(
//		WebAddons(Addon()),
//		PageAt("/components/button/", PageComponent(buttonPage)),
//	)
//
//	func buttonPage(*Page) IsComponent {
//		return Div(
//			header(),
//			Outlet("page",
//				sidebar(),
//				Outlet("components", article()),
//			),
//		)
//	}
//
// Going from one component to another swaps the inner outlet alone; going
// to another section, whose inner outlet has another name, swaps the outer
// one. A page with no outlet in common, a failed request or a page that
// runs other scripts loads the ordinary way.
package router
