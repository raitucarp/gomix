package component

import (
	"net/http"
	"net/http/httptest"
	"time"
)

func init() {
	Register(ComponentPage{
		Name:        "DataGrid",
		Summary:     "A table of data the server sorts, filters and pages, through links and a form that work without JavaScript.",
		AlsoKnownAs: []string{"Data table", "Sortable table", "Server-side table"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicDataGrid),
			Demonstrate("Sorted and filtered", sortedDataGrid),
			Demonstrate("Read from the address", dataGridFromRequest),
			Demonstrate("A later page", pagedDataGrid),
			Demonstrate("Variants", dataGridVariants),
		},
		Parts: []AnatomyPart{
			Anatomy("DataGrid", "div", "Holds the filter form, the table and the footer; its id is the grid's name."),
			Anatomy("filters", "form", "A GET form with a field for each filterable column: text, number, date or a select of options."),
			Anatomy("table", "table", "The rows of the page, in a scroll area named by the caption."),
			Anatomy("sort link", "a", "A sortable column's heading, a link to the grid sorted by it."),
			Anatomy("footer", "div", "How many rows pass the filters, and the pagination."),
		},
		Accessibility: []string{
			"The grid is a native table with a caption, column headers and the scroll area of Table.",
			"A sorted column's header carries aria-sort, ascending or descending, and its link says which way the next click sorts.",
			"Sorting, filtering and paging are plain links and a GET form, so the grid works with the keyboard and without JavaScript; with htmx on the page each swaps the grid in place and keeps the address in step.",
			"Numbers and dates are written for the page's language, with digits of equal width so a column lines up.",
		},
	})
}

// Shipment is a row of the data grid examples.
type Shipment struct {
	Reference string
	Customer  string
	Weight    float64
	Shipped   time.Time
	Status    string
}

// Shipments are the rows the data grid examples show.
var Shipments = []Shipment{
	{"SH-1001", "Harbour Books", 12.5, time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC), "delivered"},
	{"SH-1002", "Lantern Coffee", 48, time.Date(2026, time.December, 3, 14, 0, 0, 0, time.UTC), "delivered"},
	{"SH-1003", "Northwind Cycles", 130.2, time.Date(2026, time.December, 8, 11, 0, 0, 0, time.UTC), "in transit"},
	{"SH-1004", "Harbour Books", 6.8, time.Date(2026, time.December, 12, 16, 0, 0, 0, time.UTC), "in transit"},
	{"SH-1005", "Meadow Bakery", 22, time.Date(2026, time.December, 15, 8, 0, 0, 0, time.UTC), "packed"},
	{"SH-1006", "Lantern Coffee", 51.4, time.Date(2026, time.December, 18, 10, 0, 0, 0, time.UTC), "packed"},
	{"SH-1007", "Northwind Cycles", 97, time.Date(2026, time.December, 21, 13, 0, 0, 0, time.UTC), "delivered"},
	{"SH-1008", "Meadow Bakery", 18.3, time.Date(2026, time.December, 23, 15, 0, 0, 0, time.UTC), "in transit"},
}

// ShipmentStatusPalettes colour each status of a shipment.
var ShipmentStatusPalettes = map[string]Palette{
	"packed":     PaletteOrange,
	"in transit": PaletteBlue,
	"delivered":  PaletteGreen,
}

// ShipmentGrid declares the grid of the examples under name, which is its
// id and the prefix of its query parameters.
func ShipmentGrid(name string) *DataGridGrid[Shipment] {
	return DataGrid(name,
		DataGridTextColumn("reference", "Reference", func(shipment Shipment) string { return shipment.Reference }),
		DataGridTextColumn("customer", "Customer", func(shipment Shipment) string { return shipment.Customer }).Sortable().Filterable(),
		DataGridNumberColumn("weight", "Weight (kg)", func(shipment Shipment) float64 { return shipment.Weight }).Sortable(),
		DataGridDateColumn("shipped", "Shipped", func(shipment Shipment) time.Time { return shipment.Shipped }).Sortable(),
		DataGridBadgeColumn("status", "Status", func(shipment Shipment) string { return shipment.Status }).
			Options("packed", "in transit", "delivered").
			Palette(func(status string) Palette { return ShipmentStatusPalettes[status] }).
			Filterable(),
	).Caption("Shipments").PageSize(4)
}

func basicDataGrid() IsComponent {
	grid := ShipmentGrid("shipments")
	state := DataGridState{Page: 1, PageSize: 4}
	rows, total := grid.Apply(Shipments, state)
	return grid.Render(state, rows, total)
}

func sortedDataGrid() IsComponent {
	grid := ShipmentGrid("sorted-shipments")
	state := DataGridState{
		SortColumn: "weight",
		Direction:  DataGridDescending,
		Filters:    map[string]string{"status": "in transit"},
		Page:       1,
		PageSize:   4,
	}
	rows, total := grid.Apply(Shipments, state)
	return grid.Render(state, rows, total)
}

func dataGridFromRequest() IsComponent {
	grid := ShipmentGrid("recent")
	request := httptest.NewRequest(http.MethodGet, "/shipments?recent-sort=shipped&recent-direction=descending&recent-filter-customer=lantern", nil)
	state := grid.State(request)
	rows, total := grid.Apply(Shipments, state)
	return grid.Render(state, rows, total)
}

func pagedDataGrid() IsComponent {
	grid := ShipmentGrid("paged-shipments")
	state := DataGridState{SortColumn: "customer", Direction: DataGridAscending, Page: 2, PageSize: 4}
	rows, total := grid.Apply(Shipments, state)
	return grid.Render(state, rows, total)
}

func dataGridVariants() IsComponent {
	grid := ShipmentGrid("striped-shipments")
	state := DataGridState{Page: 1, PageSize: 4}
	rows, total := grid.Apply(Shipments, state)
	return grid.Render(state, rows, total).VariantOutline().Striped().SizeSmall().PaletteTeal()
}
