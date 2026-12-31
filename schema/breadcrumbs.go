package schema

// BreadcrumbList is the way down from the home page to a page, which
// search results show in place of its address.
type BreadcrumbList struct {
	Items []ListItem `json:"itemListElement"`
}

func (BreadcrumbList) SchemaType() string { return "BreadcrumbList" }

func (list BreadcrumbList) MarshalJSON() ([]byte, error) {
	type plain BreadcrumbList
	return typed(list, plain(list))
}

// ListItem is one step of a BreadcrumbList: its place, counted from 1, its
// name and its address. The last step, the page itself, may leave the
// address out.
type ListItem struct {
	Position int    `json:"position"`
	Name     string `json:"name"`
	Address  string `json:"item,omitempty"`
}

func (ListItem) SchemaType() string { return "ListItem" }

func (item ListItem) MarshalJSON() ([]byte, error) {
	type plain ListItem
	return typed(item, plain(item))
}

// Breadcrumbs makes the list from steps given in order, numbering them.
func Breadcrumbs(steps ...ListItem) BreadcrumbList {
	for index := range steps {
		steps[index].Position = index + 1
	}
	return BreadcrumbList{Items: steps}
}

// Step is one step of Breadcrumbs, numbered when the list is made.
func Step(name string, address string) ListItem {
	return ListItem{Name: name, Address: address}
}
