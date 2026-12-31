package schema

// WebSite is a whole site. On its home page it gives the name search
// results show for the site, and a shorter one to fall back on.
type WebSite struct {
	Name          string        `json:"name,omitempty"`
	AlternateName string        `json:"alternateName,omitempty"`
	Address       string        `json:"url,omitempty"`
	Description   string        `json:"description,omitempty"`
	Language      string        `json:"inLanguage,omitempty"`
	Publisher     *Organization `json:"publisher,omitempty"`
}

func (WebSite) SchemaType() string { return "WebSite" }

func (site WebSite) MarshalJSON() ([]byte, error) {
	type plain WebSite
	return typed(site, plain(site))
}
