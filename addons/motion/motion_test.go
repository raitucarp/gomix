package motion

import (
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/minify/v2"
	minifyjs "github.com/tdewolff/minify/v2/js"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestShortcutsSetTheAttributes(t *testing.T) {
	effects := Motion(element.Div()).
		EntranceRise().Delay(100).Duration(500).Stagger(80).Repeat().
		HoverLift().AmbientFloat().BackdropAurora().TextShimmer().BlendOcean()
	page := effects.Element().Render()

	for _, want := range []string{
		`data-motion-entrance="rise"`,
		`data-motion-delay="100"`,
		`data-motion-duration="500"`,
		`data-motion-stagger="80"`,
		`data-motion-repeat`,
		`data-motion-hover="lift"`,
		`data-motion-ambient="float"`,
		`data-motion-backdrop="aurora"`,
		`data-motion-text="shimmer"`,
		`data-motion-blend="ocean"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %s in %s", want, page)
		}
	}
}

func TestStylesheetOnlyOnPagesThatMove(t *testing.T) {
	still := element.Div(element.P(element.Text("still"))).Element()
	if got := motionStyles(nil, still.GetNode()); got != "" {
		t.Error("stylesheet on a page without effects")
	}
	moving := element.Div(Motion(element.P(element.Text("moving"))).HoverGrow()).Element()
	if got := motionStyles(nil, moving.GetNode()); got != stylesheet {
		t.Error("no stylesheet on a page with an effect")
	}
}

func TestStylesheetParses(t *testing.T) {
	parser := css.NewParser(parse.NewInputString(stylesheet), false)
	for {
		grammar, _, _ := parser.Next()
		if grammar == css.ErrorGrammar {
			if err := parser.Err(); err != nil && err.Error() != "EOF" {
				t.Fatalf("invalid CSS: %v", err)
			}
			return
		}
	}
}

func TestScriptParses(t *testing.T) {
	m := minify.New()
	m.AddFunc("text/javascript", minifyjs.Minify)
	if _, err := m.String("text/javascript", script); err != nil {
		t.Fatalf("invalid script: %v", err)
	}
}

func TestEveryColourIsInTheDefaultTheme(t *testing.T) {
	themeCSS := theme.Default.RawCSS()
	for _, match := range regexp.MustCompile(`var\((--color-[a-z0-9-]+)\)`).FindAllStringSubmatch(stylesheet, -1) {
		if !strings.Contains(themeCSS, match[1]+":") {
			t.Errorf("the default theme has no %s", match[1])
		}
	}
}

func TestEveryValueHasARule(t *testing.T) {
	values := map[string][]string{
		entranceAttribute: {string(EntranceFade), string(EntranceRise), string(EntranceDrop), string(EntranceSlideFromStart), string(EntranceSlideFromEnd), string(EntranceZoom), string(EntranceBlur), string(EntranceFlip), string(EntrancePop)},
		hoverAttribute:    {string(HoverLift), string(HoverGrow), string(HoverGlow), string(HoverTilt), string(HoverShine)},
		ambientAttribute:  {string(AmbientFloat), string(AmbientPulse), string(AmbientSpin), string(AmbientBreathe), string(AmbientSway)},
		backdropAttribute: {string(BackdropAurora), string(BackdropMesh), string(BackdropSpotlight), string(BackdropDots), string(BackdropGrid)},
		textAttribute:     {string(TextShimmer)},
		blendAttribute:    {string(BlendOcean), string(BlendLagoon), string(BlendSunset), string(BlendForest), string(BlendBerry)},
	}
	for attribute, list := range values {
		for _, value := range list {
			if selector := "[" + attribute + `="` + value + `"]`; !strings.Contains(stylesheet, selector) {
				t.Errorf("no rule for %s", selector)
			}
		}
	}
}

// TestBlendReachesInside checks that only the root and an element that
// picks a blend set the hues, so an effect inside takes its ancestor's
// blend instead of resetting it to the default.
func TestBlendReachesInside(t *testing.T) {
	for _, rule := range strings.Split(stylesheet, "}") {
		open := strings.LastIndex(rule, "{")
		if open < 0 || !strings.Contains(rule[open:], "--gomix-motion-hue-1:") {
			continue
		}
		selector := strings.TrimSpace(rule[:open])
		if comment := strings.LastIndex(selector, "*/"); comment >= 0 {
			selector = strings.TrimSpace(selector[comment+2:])
		}
		if selector != ":root" && !strings.HasPrefix(selector, "[data-motion-blend=") {
			t.Errorf("%s sets the blend's hues, hiding its ancestor's blend", selector)
		}
	}
}
