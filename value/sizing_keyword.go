package value

// SizingKeyword is a keyword that sizes a box or a grid track by its
// content or by the space around it.
type SizingKeyword struct {
	keyword string
}

func (keyword *SizingKeyword) Value() string { return keyword.keyword }

func (keyword *SizingKeyword) isGridTrack()      {}
func (keyword *SizingKeyword) isGridTrackEntry() {}

// Auto lets the browser size the box or track: a grid track with Auto is
// as large as its content, and stretches into the space left.
func Auto() *SizingKeyword { return &SizingKeyword{keyword: "auto"} }

// MinContent sizes the box or track to its content's smallest size, the
// longest word of a text.
func MinContent() *SizingKeyword { return &SizingKeyword{keyword: "min-content"} }

// MaxContent sizes the box or track to its content's largest size, its
// text on one line.
func MaxContent() *SizingKeyword { return &SizingKeyword{keyword: "max-content"} }
