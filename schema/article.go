package schema

import "time"

// TechArticle is a technical page, such as a guide or the page of an API:
// its headline, what it says, where it lives and when it last changed.
type TechArticle struct {
	Headline    string `json:"headline,omitempty"`
	Description string `json:"description,omitempty"`
	Address     string `json:"url,omitempty"`
	// Image is the address of the picture that stands for the article.
	Image     string        `json:"image,omitempty"`
	Modified  time.Time     `json:"dateModified,omitzero"`
	Language  string        `json:"inLanguage,omitempty"`
	Author    *Organization `json:"author,omitempty"`
	Publisher *Organization `json:"publisher,omitempty"`
	PartOf    *WebSite      `json:"isPartOf,omitempty"`
}

func (TechArticle) SchemaType() string { return "TechArticle" }

func (article TechArticle) MarshalJSON() ([]byte, error) {
	type plain TechArticle
	return typed(article, plain(article))
}
