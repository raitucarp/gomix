package heading

// Level is the rank of a heading in the document outline, from 1 (the
// page title) to 6.
type Level string

const (
	Level1 Level = "h1"
	Level2 Level = "h2"
	Level3 Level = "h3"
	Level4 Level = "h4"
	Level5 Level = "h5"
	Level6 Level = "h6"
)
