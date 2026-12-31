package router

// Outlet makes the element a part of the page that changes from page to
// page. name says which frame holds it: two pages whose outlets share a
// name share what is around them, so going between them swaps the outlet
// alone. Outlets nest, and the router swaps the deepest outlet both pages
// share.
func (navigation *Navigation) Outlet(name string) *Navigation {
	return navigation.set("data-router-outlet", name)
}
