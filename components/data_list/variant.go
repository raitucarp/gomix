package data_list

// Variant is the look of a data list.
type Variant string

const (
	// Subtle mutes the labels, so the values stand out.
	Subtle Variant = "subtle"
	// Bold strengthens the labels and mutes the values.
	Bold Variant = "bold"
)
