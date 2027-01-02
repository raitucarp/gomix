package styles

import (
	"testing"

	"github.com/raitucarp/gomix/value"
)

// TestScrollbarPartsAreColouredApart checks that the thumb and the track
// take their colours apart, each writing the pair with a fallback for the
// other part, and that both together write both colours.
func TestScrollbarPartsAreColouredApart(t *testing.T) {
	const pair = "scrollbar-color:var(--scrollbar-thumb, currentColor) var(--scrollbar-track, transparent)"
	cases := []struct {
		name  string
		props []ApplyProp
		want  string
	}{
		{"ScrollbarThumbBlue(700)", []ApplyProp{ScrollbarThumbBlue(700)},
			".c{--scrollbar-thumb:var(--color-blue-700);" + pair + "}"},
		{"ScrollbarTrackGray(100)", []ApplyProp{ScrollbarTrackGray(100)},
			".c{--scrollbar-track:var(--color-gray-100);" + pair + "}"},
		{"ScrollbarThumbEmerald(500)", []ApplyProp{ScrollbarThumbEmerald(500)},
			".c{--scrollbar-thumb:var(--color-emerald-500);" + pair + "}"},
		{"ScrollbarTrackSlateDarkAlpha(300)", []ApplyProp{ScrollbarTrackSlateDarkAlpha(300)},
			".c{--scrollbar-track:var(--color-slate-dark-alpha-300);" + pair + "}"},
		{"ScrollbarThumbBlackAlpha(600)", []ApplyProp{ScrollbarThumbBlackAlpha(600)},
			".c{--scrollbar-thumb:var(--color-black-alpha-600);" + pair + "}"},
		{"ScrollbarThumbCurrent()", []ApplyProp{ScrollbarThumbCurrent()},
			".c{--scrollbar-thumb:currentColor;" + pair + "}"},
		{"ScrollbarTrackTransparent()", []ApplyProp{ScrollbarTrackTransparent()},
			".c{--scrollbar-track:transparent;" + pair + "}"},
		{"ScrollbarThumbInherit()", []ApplyProp{ScrollbarThumbInherit()},
			".c{--scrollbar-thumb:inherit;" + pair + "}"},
		{"ScrollbarTrackWhite()", []ApplyProp{ScrollbarTrackWhite()},
			".c{--scrollbar-track:var(--color-white);" + pair + "}"},
		{"ScrollbarThumbColor(Hex)", []ApplyProp{ScrollbarThumbColor(value.Hex("#333"))},
			".c{--scrollbar-thumb:#333;" + pair + "}"},
		{"ScrollbarTrackColor(Property)", []ApplyProp{ScrollbarTrackColor(value.Property("rail"))},
			".c{--scrollbar-track:var(--rail);" + pair + "}"},
		{"thumb and track", []ApplyProp{ScrollbarThumbBlue(700), ScrollbarTrackBlue(100)},
			".c{--scrollbar-thumb:var(--color-blue-700);--scrollbar-track:var(--color-blue-100);" + pair + "}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.props...); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}
