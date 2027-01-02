package styles

import (
	"strings"

	"github.com/raitucarp/gomix/value"
)

// GridColumnTracks sets a grid's columns, one entry per track or repeat
// of tracks: GridColumnTracks(value.Rem(12), value.FreeSpace(1)) is a
// 12rem column beside one taking the rest of the width.
func GridColumnTracks(track value.GridTrackEntry, more ...value.GridTrackEntry) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(gridTemplateColumnsProp): trackList(track, more)}
	}
}

// GridRowTracks sets a grid's rows, one entry per track or repeat of
// tracks: GridRowTracks(value.Auto(), value.FreeSpace(1), value.Auto())
// is a header and a footer as tall as their content around a body that
// takes the rest of the height.
func GridRowTracks(track value.GridTrackEntry, more ...value.GridTrackEntry) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(gridTemplateRowsProp): trackList(track, more)}
	}
}

// trackList writes a grid's track list, its entries separated by spaces.
func trackList(track value.GridTrackEntry, more []value.GridTrackEntry) string {
	entries := []string{track.Value()}
	for _, entry := range more {
		entries = append(entries, entry.Value())
	}
	return strings.Join(entries, " ")
}
