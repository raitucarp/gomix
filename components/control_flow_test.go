package components

import (
	"strconv"
	"testing"

	"github.com/raitucarp/gomix/element"
)

func word(text string) IsComponent { return Component(element.Span(element.Text(text))) }

func TestControlFlowWritesOnlyTheChosenComponents(t *testing.T) {
	type status int
	const (
		pending status = iota
		shipped
		delivered
	)
	stalls := []string{"Bakery", "Fishmonger"}
	cases := []struct {
		name string
		tree IsComponent
		want string
	}{
		{"if true", If(true, word("shown")), "<span>shown</span>"},
		{"if false", If(false, word("hidden")), ""},
		{"if else", IfElse(false, word("yes"), word("no")), "<span>no</span>"},
		{"when skips the build", When(false, func() IsComponent { panic("built") }), ""},
		{"when builds", When(true, func() IsComponent { return word("built") }), "<span>built</span>"},
		{"each", Each(stalls, func(stall string, index int) IsComponent {
			return word(strconv.Itoa(index) + " " + stall)
		}), "<span>0 Bakery</span><span>1 Fishmonger</span>"},
		{"each empty", Each([]string{}, func(stall string, index int) IsComponent { return word(stall) }).Empty(word("none")), "<span>none</span>"},
		{"each empty without Empty", Each([]string{}, func(stall string, index int) IsComponent { return word(stall) }), ""},
		{"match", Match(shipped, Case(shipped, word("on its way")), Case(delivered, word("here"))).Otherwise(word("soon")), "<span>on its way</span>"},
		{"match otherwise", Match(pending, Case(shipped, word("on its way"))).Otherwise(word("soon")), "<span>soon</span>"},
		{"match nothing", Match(pending, Case(shipped, word("on its way"))), ""},
		{"repeat", Repeat(3, func(index int) IsComponent { return word(strconv.Itoa(index)) }), "<span>0</span><span>1</span><span>2</span>"},
		{"repeat none", Repeat(-1, func(index int) IsComponent { return word("never") }), ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := Render(Component(element.Div(testCase.tree)))
			if want := "<div>" + testCase.want + "</div>"; got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}

func TestEachBuildsOnce(t *testing.T) {
	built := 0
	each := Each([]int{1, 2}, func(item int, index int) IsComponent { built++; return word("x") })
	each.Element()
	each.Element()
	if built != 2 {
		t.Errorf("built %d times, want 2", built)
	}
}
