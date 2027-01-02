package value

// GridTrack is the size of one track of a grid, a column or a row: a
// length such as Rem(12) or Px(200), a Percent, a share of the free space
// (FreeSpace), a range (Between) or a keyword (Auto, MinContent,
// MaxContent). Only these types are tracks, so a value that cannot size a
// track fails to compile.
type GridTrack interface {
	GridTrackEntry
	isGridTrack()
}

// GridTrackEntry is an entry of a grid's track list: a GridTrack, or a
// repeat of tracks (RepeatTracks, AutoFitTracks, AutoFillTracks).
type GridTrackEntry interface {
	Value
	isGridTrackEntry()
}

func (u *Unit[T]) isGridTrack()              {}
func (u *Unit[T]) isGridTrackEntry()         {}
func (p *PercentageValue) isGridTrack()      {}
func (p *PercentageValue) isGridTrackEntry() {}
