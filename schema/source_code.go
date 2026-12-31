package schema

// SoftwareSourceCode is a body of code, such as a library: its name, what
// it does, its repository, the language it is written in and its licence.
type SoftwareSourceCode struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Address     string `json:"url,omitempty"`
	Repository  string `json:"codeRepository,omitempty"`
	Language    string `json:"programmingLanguage,omitempty"`
	// License is the address of the licence's text.
	License string        `json:"license,omitempty"`
	Author  *Organization `json:"author,omitempty"`
}

func (SoftwareSourceCode) SchemaType() string { return "SoftwareSourceCode" }

func (code SoftwareSourceCode) MarshalJSON() ([]byte, error) {
	type plain SoftwareSourceCode
	return typed(code, plain(code))
}
