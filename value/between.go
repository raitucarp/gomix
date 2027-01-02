package value

// TrackRange is a grid track that is never smaller than one size nor
// larger than another.
type TrackRange struct {
	minimum GridTrack
	maximum GridTrack
}

// Between sizes a grid track between minimum and maximum, as the CSS
// minmax() function does: Between(Rem(12), FreeSpace(1)) is at least
// 12rem and otherwise takes a share of the free space.
func Between(minimum GridTrack, maximum GridTrack) *TrackRange {
	return &TrackRange{minimum: minimum, maximum: maximum}
}

func (track *TrackRange) Value() string {
	return "minmax(" + track.minimum.Value() + ", " + track.maximum.Value() + ")"
}

func (track *TrackRange) isGridTrack()      {}
func (track *TrackRange) isGridTrackEntry() {}
