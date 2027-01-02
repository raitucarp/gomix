package styles

import (
	"strconv"

	"github.com/raitucarp/gomix/value"
)

// tabSizeProp is the tab-size property: how wide a tab character shows.
const tabSizeProp Prop = "tab-size"

// TabSize shows a tab character as wide as spaces spaces, as in
// TabSize(2) for code indented with tabs.
func TabSize(spaces int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(tabSizeProp): strconv.Itoa(spaces)}
	}
}

// TabSizeBy sets how wide a tab character shows to any width, as in
// TabSizeBy(value.Px(12)).
func TabSizeBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(tabSizeProp): val.Value()}
	}
}
