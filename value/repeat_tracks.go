package value

import (
	"strconv"
	"strings"
)

// TrackRepeat is a run of grid tracks written once and repeated.
type TrackRepeat struct {
	count  string
	tracks []GridTrack
}

// RepeatTracks repeats the tracks count times: RepeatTracks(3,
// FreeSpace(1)) is three equal columns.
func RepeatTracks(count int, track GridTrack, more ...GridTrack) *TrackRepeat {
	return &TrackRepeat{count: strconv.Itoa(count), tracks: append([]GridTrack{track}, more...)}
}

// AutoFitTracks repeats the tracks as many times as fit, and stretches
// them over the space of repeats that are left empty:
// AutoFitTracks(Between(Rem(12), FreeSpace(1))) makes as many columns at
// least 12rem wide as the grid has room for.
func AutoFitTracks(track GridTrack, more ...GridTrack) *TrackRepeat {
	return &TrackRepeat{count: "auto-fit", tracks: append([]GridTrack{track}, more...)}
}

// AutoFillTracks repeats the tracks as many times as fit, and keeps the
// space of repeats that are left empty, so a short row keeps the width of
// a full one.
func AutoFillTracks(track GridTrack, more ...GridTrack) *TrackRepeat {
	return &TrackRepeat{count: "auto-fill", tracks: append([]GridTrack{track}, more...)}
}

func (repeat *TrackRepeat) Value() string {
	sizes := make([]string, len(repeat.tracks))
	for index, track := range repeat.tracks {
		sizes[index] = track.Value()
	}
	return "repeat(" + repeat.count + ", " + strings.Join(sizes, " ") + ")"
}

func (repeat *TrackRepeat) isGridTrackEntry() {}
