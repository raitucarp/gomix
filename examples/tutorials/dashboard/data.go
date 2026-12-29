package dashboard

// Stat is one figure of the overview, with its change since last week.
type Stat struct {
	Label  string
	Value  string
	Change string
	// Rising reports whether the change is good news.
	Rising bool
}

// Order is one row of the orders table.
type Order struct {
	Number   string
	Customer string
	Total    string
	Status   OrderStatus
}

// OrderStatus is where an order is in its life.
type OrderStatus string

const (
	StatusPaid     OrderStatus = "Paid"
	StatusShipped  OrderStatus = "Shipped"
	StatusRefunded OrderStatus = "Refunded"
)

// stats are the figures at the top of the overview.
var stats = []Stat{
	{Label: "Revenue", Value: "€18,240", Change: "+12% from last week", Rising: true},
	{Label: "Orders", Value: "326", Change: "+4% from last week", Rising: true},
	{Label: "Refunds", Value: "9", Change: "+2 from last week", Rising: false},
}

// orders are the latest orders.
var orders = []Order{
	{Number: "#1042", Customer: "Ada Lovelace", Total: "€120.00", Status: StatusPaid},
	{Number: "#1041", Customer: "Grace Hopper", Total: "€89.50", Status: StatusShipped},
	{Number: "#1040", Customer: "Alan Turing", Total: "€42.00", Status: StatusRefunded},
	{Number: "#1039", Customer: "Katherine Johnson", Total: "€310.75", Status: StatusShipped},
}
