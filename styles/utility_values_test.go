package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

// TestUtilityValues checks the declarations of utilities against the CSS
// Tailwind CSS v4 writes for the same utility.
func TestUtilityValues(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want []string
	}{
		{"OutlineOffset(Px(2))", OutlineOffset(value.Px(2)), []string{"outline-offset:2px"}},
		{"OutlineOffset(Px(-2))", OutlineOffset(value.Px(-2)), []string{"outline-offset:-2px"}},
		{"OutlineOffset(Number(2))", OutlineOffset(value.Number(2)), []string{"outline-offset:2px"}},
		{"OutlineOffset()", OutlineOffset(), []string{"outline-offset:1px"}},

		{"SrOnly()", SrOnly(), []string{"overflow:hidden", "margin:-1px"}},
		{"Isolate()", Isolate(), []string{"isolation:isolate"}},
		{"IsolationAuto()", IsolationAuto(), []string{"isolation:auto"}},
		{"FieldSizingContent()", FieldSizingContent(), []string{"field-sizing:content"}},
		{"FieldSizingFixed()", FieldSizingFixed(), []string{"field-sizing:fixed"}},
		{"PointerEventsAuto()", PointerEventsAuto(), []string{"pointer-events:auto"}},
		{"TextNoWrap()", TextNoWrap(), []string{"text-wrap:nowrap"}},

		{"Duration(150)", Duration(150), []string{"transition-duration:150ms"}},
		{"Duration(1.5)", Duration(1.5), []string{"transition-duration:1.5ms"}},
		{"TransitionColors()", TransitionColors(), []string{
			"transition-property:color, background-color, border-color, outline-color, text-decoration-color, fill, stroke, --gradient-from, --gradient-via, --gradient-to",
			"transition-timing-function:var(--default-transition-timing-function)",
			"transition-duration:var(--default-transition-duration)",
		}},
		{"Transition()", Transition(), []string{"stroke, --gradient-from, --gradient-via, --gradient-to, opacity"}},
		{"EaseInitial()", EaseInitial(), []string{"transition-timing-function:initial"}},
		{"EaseOut()", EaseOut(), []string{"transition-timing-function:var(--ease-out)"}},

		{"InlineSize(4)", InlineSize(4), []string{"inline-size:calc(var(--spacing) * 4)"}},
		{"InlineSizeFraction(0.5)", InlineSizeFraction(0.5), []string{"inline-size:calc(0.5 * 100%)"}},
		{"InlineSizeMd()", InlineSizeMd(), []string{"inline-size:var(--container-md)"}},
		{"InlineSizeScreen()", InlineSizeScreen(), []string{"inline-size:100vw"}},
		{"InlineSizeBy(Rem(20))", InlineSizeBy(value.Rem(20)), []string{"inline-size:20rem"}},
		{"MinInlineSize(2.5)", MinInlineSize(2.5), []string{"min-inline-size:calc(var(--spacing) * 2.5)"}},
		{"MinInlineSizeAuto()", MinInlineSizeAuto(), []string{"min-inline-size:auto"}},
		{"MaxInlineSize7xl()", MaxInlineSize7xl(), []string{"max-inline-size:var(--container-7xl)"}},
		{"MaxInlineSizeNone()", MaxInlineSizeNone(), []string{"max-inline-size:none"}},
		{"BlockSize(4)", BlockSize(4), []string{"block-size:calc(var(--spacing) * 4)"}},
		{"BlockSizeScreen()", BlockSizeScreen(), []string{"block-size:100vh"}},
		{"BlockSizeLh()", BlockSizeLh(), []string{"block-size:1lh"}},
		{"MinBlockSizeDvh()", MinBlockSizeDvh(), []string{"min-block-size:100dvh"}},
		{"MaxBlockSizeFit()", MaxBlockSizeFit(), []string{"max-block-size:fit-content"}},
		{"MaxBlockSizeNone()", MaxBlockSizeNone(), []string{"max-block-size:none"}},

		{"TabSize(2)", TabSize(2), []string{"tab-size:2"}},
		{"TabSizeBy(Px(12))", TabSizeBy(value.Px(12)), []string{"tab-size:12px"}},

		{"Zoom(125)", Zoom(125), []string{"zoom:125%"}},
		{"ZoomBy(Number(1.1))", ZoomBy(value.Number(1.1)), []string{"zoom:1.1"}},

		{"ForcedColorAdjustAuto()", ForcedColorAdjustAuto(), []string{"forced-color-adjust:auto"}},
		{"ForcedColorAdjustNone()", ForcedColorAdjustNone(), []string{"forced-color-adjust:none"}},

		{"BackdropOpacity(60)", BackdropOpacity(60), []string{"--backdrop-opacity:opacity(60%)", wantBackdropFilters}},
		{"BackdropOpacityBy(Property)", BackdropOpacityBy(value.Property("fade")), []string{"--backdrop-opacity:opacity(var(--fade))", wantBackdropFilters}},
		{"GridColumnTracks(Rem(12), FreeSpace(1))", GridColumnTracks(value.Rem(12), value.FreeSpace(1)), []string{"grid-template-columns:12rem 1fr"}},
		{"GridColumnTracks(AutoFitTracks(Between))", GridColumnTracks(value.AutoFitTracks(value.Between(value.Rem(12), value.FreeSpace(1)))), []string{"grid-template-columns:repeat(auto-fit, minmax(12rem, 1fr))"}},
		{"GridColumnTracks(RepeatTracks(3, Between))", GridColumnTracks(value.RepeatTracks(3, value.Between(value.Px(0), value.FreeSpace(1)))), []string{"grid-template-columns:repeat(3, minmax(0px, 1fr))"}},
		{"GridRowTracks(Auto(), FreeSpace(1), Auto())", GridRowTracks(value.Auto(), value.FreeSpace(1), value.Auto()), []string{"grid-template-rows:auto 1fr auto"}},
		{"InsetFull()", InsetFull(), []string{"inset:100%}"}},
		{"NegTopFull()", NegTopFull(), []string{"top:-100%}"}},
		{"EndFull()", EndFull(), []string{"inset-inline-end:100%}"}},
		{"AutoColsFr()", AutoColsFr(), []string{"grid-auto-columns:minmax(0, 1fr)"}},
		{"AutoRowsFr()", AutoRowsFr(), []string{"grid-auto-rows:minmax(0, 1fr)"}},

		{"InsetBlockStart(4)", InsetBlockStart(4), []string{"inset-block-start:calc(var(--spacing) * 4)"}},
		{"NegInsetBlockEndFraction(0.5)", NegInsetBlockEndFraction(0.5), []string{"inset-block-end:calc(0.5 * -100%)"}},
		{"InsetBlockEndFull()", InsetBlockEndFull(), []string{"inset-block-end:100%}"}},
		{"PaddingBlockStart(2)", PaddingBlockStart(2), []string{"padding-block-start:calc(var(--spacing) * 2)"}},
		{"PaddingBlockEndPx()", PaddingBlockEndPx(), []string{"padding-block-end:1px"}},
		{"MarginBlockStartAuto()", MarginBlockStartAuto(), []string{"margin-block-start:auto"}},
		{"NegMarginBlockEnd(3)", NegMarginBlockEnd(3), []string{"margin-block-end:calc(var(--spacing) * -3)"}},

		{"ScrollMarginBlockStart(4)", ScrollMarginBlockStart(4), []string{"scroll-margin-block-start:calc(var(--spacing) * 4)"}},
		{"ScrollPaddingBlockEndBy(Rem(2))", ScrollPaddingBlockEndBy(value.Rem(2)), []string{"scroll-padding-block-end:2rem"}},

		{"BorderBlockStart()", BorderBlockStart(), []string{"border-block-start-width:1px"}},
		{"BorderBlockEnd(Px(2))", BorderBlockEnd(value.Px(2)), []string{"border-block-end-width:2px"}},
		{"BorderBlockStartBlue(500)", BorderBlockStartBlue(500), []string{"border-block-start-color:var(--color-blue-500)"}},
		{"BorderBlockEndCurrent()", BorderBlockEndCurrent(), []string{"border-block-end-color:currentColor"}},

		{"FontFeatureSettingsBy(Literal)", FontFeatureSettingsBy(value.Literal(`"liga" 0`)), []string{`font-feature-settings:"liga" 0`}},
	}
	for _, c := range cases {
		css := renderCSS(t, ".c", c.prop)
		for _, want := range c.want {
			if !strings.Contains(css, want) {
				t.Errorf("%s: want %q in:\n%s", c.name, want, css)
			}
		}
	}
}
