package schema

// Organization is who publishes or writes something: its name, its site,
// its logo, and its pages elsewhere, such as a code repository.
type Organization struct {
	Name    string `json:"name,omitempty"`
	Address string `json:"url,omitempty"`
	// Logo is the address of an image of the logo.
	Logo string `json:"logo,omitempty"`
	// Elsewhere are the addresses of the organization's own pages on
	// other sites.
	Elsewhere []string `json:"sameAs,omitempty"`
}

func (Organization) SchemaType() string { return "Organization" }

func (organization Organization) MarshalJSON() ([]byte, error) {
	type plain Organization
	return typed(organization, plain(organization))
}
