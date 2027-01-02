// Package data_grid renders a table of data the server sorts, filters and
// pages: typed columns, a filter form, sortable headers and pagination,
// all plain links and a GET form that work without JavaScript. With htmx
// on the page the grid swaps itself in place and keeps the address in
// step.
//
// Declare the grid once, with a column for each field and its kind:
//
//	var orders = data_grid.New("orders",
//		data_grid.TextColumn("customer", "Customer", func(order Order) string { return order.Customer }).Sortable().Filterable(),
//		data_grid.NumberColumn("total", "Total", func(order Order) float64 { return order.Total }).Sortable(),
//		data_grid.DateColumn("placed", "Placed", func(order Order) time.Time { return order.Placed }).Sortable(),
//		data_grid.BadgeColumn("status", "Status", func(order Order) string { return order.Status }).Options("open", "paid").Filterable(),
//	).Caption("Orders")
//
// and in the route, read the typed state from the request, load that page
// of rows and render:
//
//	state := orders.State(request)
//	rows, total := orders.Apply(allOrders, state) // or a database query built from state
//	return orders.Render(state, rows, total)
package data_grid

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
