package value

import "testing"

func TestGridTracks(t *testing.T) {
	cases := []struct {
		track GridTrackEntry
		want  string
	}{
		{FreeSpace(1), "1fr"},
		{FreeSpace(1.5), "1.5fr"},
		{Rem(12), "12rem"},
		{Percent(25), "25%"},
		{Auto(), "auto"},
		{MinContent(), "min-content"},
		{MaxContent(), "max-content"},
		{Between(Px(0), FreeSpace(1)), "minmax(0px, 1fr)"},
		{Between(Rem(4), Auto()), "minmax(4rem, auto)"},
		{RepeatTracks(3, FreeSpace(1)), "repeat(3, 1fr)"},
		{RepeatTracks(2, Rem(8), FreeSpace(1)), "repeat(2, 8rem 1fr)"},
		{AutoFitTracks(Between(Rem(12), FreeSpace(1))), "repeat(auto-fit, minmax(12rem, 1fr))"},
		{AutoFillTracks(Px(200)), "repeat(auto-fill, 200px)"},
	}
	for _, c := range cases {
		if got := c.track.Value(); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}
