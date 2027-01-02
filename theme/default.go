package theme

import "github.com/raitucarp/gomix/value"

var rem = value.Rem[float64]
var em = value.Em[float64]
var px = value.Px[float64]
var calc = value.Calc
var frac = value.Fraction
var num = value.Number[float64]
var cubic_bezier = value.CubicBezier
var literal = value.Literal

var Default = defaultTheme()

func defaultTheme() *Theme {
	theme := CreateTheme("default",
		FontSans("ui-sans-serif", "system-ui", "sans-serif", `"Apple Color Emoji"`, `"Segoe UI Emoji"`, `"Segoe UI Symbol"`, `"Noto Color Emoji"`),
		FontSerif("ui-serif", "Georgia", "Cambria", `"Times New Roman"`, "Times", "serif"),
		FontMono("ui-monospace", "SFMono-Regular", "Menlo", "Monaco", "Consolas", `"Liberation Mono"`, `"Courier New"`, "monospace"),

		RadixColors(),
		TailwindColors(),

		SpacingVar(rem(0.25)),

		BreakpointSm(rem(40)),
		BreakpointMd(rem(48)),
		BreakpointLg(rem(64)),
		BreakpointXl(rem(80)),
		Breakpoint2xl(rem(96)),

		Container3xs(rem(16)),
		Container2xs(rem(18)),
		ContainerXs(rem(20)),
		ContainerSm(rem(24)),
		ContainerMd(rem(28)),
		ContainerLg(rem(32)),
		ContainerXl(rem(36)),
		Container2xl(rem(42)),
		Container3xl(rem(48)),
		Container4xl(rem(56)),
		Container5xl(rem(64)),
		Container6xl(rem(72)),
		Container7xl(rem(80)),

		TextXs(rem(0.75)),
		LineHeightXs(
			calc(
				frac(num(1), num(0.75)),
			),
		),
		TextSm(rem(0.875)),
		LineHeightSm(
			calc(
				frac(num(1.25), num(0.875)),
			),
		),
		TextBase(rem(1)),
		LineHeightBase(
			calc(
				frac(num(1.5), num(1)),
			),
		),
		TextLg(rem(1.125)),
		LineHeightLg(
			calc(
				frac(num(1.75), num(1.125)),
			),
		),
		TextXl(rem(1.25)),
		LineHeightXl(
			calc(
				frac(num(1.75), num(1.25)),
			),
		),
		Text2xl(rem(1.5)),
		LineHeight2xl(
			calc(
				frac(num(2), num(1.5)),
			),
		),
		Text3xl(rem(1.875)),
		LineHeight3xl(
			calc(
				frac(num(2.25), num(1.875)),
			),
		),
		Text4xl(rem(2.25)),
		LineHeight4xl(
			calc(
				frac(num(2.5), num(2.25)),
			),
		),
		Text5xl(rem(3)),
		LineHeight5xl(num(1)),
		Text6xl(rem(3.75)),
		LineHeight6xl(num(1)),
		Text7xl(rem(4.5)),
		LineHeight7xl(num(1)),
		Text8xl(rem(6)),
		LineHeight8xl(num(1)),
		Text9xl(rem(8)),
		LineHeight9xl(num(1)),

		FontThin(100),
		FontExtraLight(200),
		FontLight(300),
		FontNormal(400),
		FontMedium(500),
		FontSemibold(600),
		FontBold(700),
		FontExtraBold(800),
		FontBlack(900),

		TrackingTighter(em(-0.05)),
		TrackingTight(em(-0.025)),
		TrackingNormal(em(0)),
		TrackingWide(em(0.025)),
		TrackingWider(em(0.05)),
		TrackingWidest(em(0.1)),

		LeadingTight(num(1.25)),
		LeadingSnug(num(1.375)),
		LeadingNormal(num(1.5)),
		LeadingRelaxed(num(1.625)),
		LeadingLoose(num(2)),

		RadiusXs(rem(0.125)),
		RadiusSm(rem(0.25)),
		RadiusMd(rem(0.375)),
		RadiusLg(rem(0.5)),
		RadiusXl(rem(0.75)),
		Radius2xl(rem(1)),
		Radius3xl(rem(1.5)),
		Radius4xl(rem(2)),

		Shadow2xs("0 1px rgb(0 0 0 / 0.05)"),
		ShadowXs("0 1px 2px 0 rgb(0 0 0 / 0.05)"),
		ShadowSm("0 1px 3px 0 rgb(0 0 0 / 0.1), 0 1px 2px -1px rgb(0 0 0 / 0.1)"),
		ShadowMd("0 4px 6px -1px rgb(0 0 0 / 0.1), 0 2px 4px -2px rgb(0 0 0 / 0.1)"),
		ShadowLg("0 10px 15px -3px rgb(0 0 0 / 0.1), 0 4px 6px -4px rgb(0 0 0 / 0.1)"),
		ShadowXl("0 20px 25px -5px rgb(0 0 0 / 0.1), 0 8px 10px -6px rgb(0 0 0 / 0.1)"),
		Shadow2xl("0 25px 50px -12px rgb(0 0 0 / 0.25)"),

		InsetShadow2xs("inset 0 1px rgb(0 0 0 / 0.05)"),
		InsetShadowXs("inset 0 1px 1px rgb(0 0 0 / 0.05)"),
		InsetShadowSm("inset 0 2px 4px rgb(0 0 0 / 0.05)"),

		DropShadowXs("0 1px 1px rgb(0 0 0 / 0.05)"),
		DropShadowSm("0 1px 2px rgb(0 0 0 / 0.15)"),
		DropShadowMd("0 3px 3px rgb(0 0 0 / 0.12)"),
		DropShadowLg("0 4px 4px rgb(0 0 0 / 0.15)"),
		DropShadowXl("0 9px 7px rgb(0 0 0 / 0.1)"),
		DropShadow2xl("0 25px 25px rgb(0 0 0 / 0.15)"),

		TextShadow2xs("0px 1px 0px rgb(0 0 0 / 0.15)"),
		TextShadowXs("0px 1px 1px rgb(0 0 0 / 0.2)"),
		TextShadowSm("0px 1px 0px rgb(0 0 0 / 0.075), 0px 1px 1px rgb(0 0 0 / 0.075), 0px 2px 2px rgb(0 0 0 / 0.075)"),
		TextShadowMd("0px 1px 1px rgb(0 0 0 / 0.1), 0px 1px 2px rgb(0 0 0 / 0.1), 0px 2px 4px rgb(0 0 0 / 0.1)"),
		TextShadowLg("0px 1px 2px rgb(0 0 0 / 0.1), 0px 3px 2px rgb(0 0 0 / 0.1), 0px 4px 8px rgb(0 0 0 / 0.1)"),

		BlurXs(px(4)),
		BlurSm(px(8)),
		BlurMd(px(12)),
		BlurLg(px(16)),
		BlurXl(px(24)),
		Blur2xl(px(40)),
		Blur3xl(px(64)),

		PerspectiveDramatic(px(100)),
		PerspectiveNear(px(300)),
		PerspectiveNormal(px(500)),
		PerspectiveMidrange(px(800)),
		PerspectiveDistant(px(1200)),

		AspectVideo(frac(num(16), num(9))),

		EaseIn(
			cubic_bezier(num(0.4), num(0), num(1), num(1)),
		),
		EaseOut(
			cubic_bezier(num(0), num(0), num(0.2), num(1)),
		),
		EaseInOut(
			cubic_bezier(num(0.4), num(0), num(0.2), num(1)),
		),

		DefaultTransitionDuration(literal("150ms")),
		DefaultTransitionTimingFunction(
			cubic_bezier(num(0.4), num(0), num(0.2), num(1)),
		),

		AnimateSpin(literal("spin 1s linear infinite")),
		AnimatePing(literal("ping 1s cubic-bezier(0, 0, 0.2, 1) infinite")),
		AnimatePulse(literal("pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite")),
		AnimateBounce(literal("bounce 1s infinite")),

		KeyframeSpin(`
			to {
		      transform: rotate(360deg);
		  }
		`),

		KeyframePing(`
			75%,
			100% {
				transform: scale(2);
				opacity: 0;
			}
		`),
		KeyframePulse(`
			50% {
				opacity: 0.5;
			}
		`),
		KeyframeBounce(`
			0%,
			100% {
				transform: translateY(-25%);
				animation-timing-function: cubic-bezier(0.8, 0, 1, 1);
			}
			50% {
				transform: none;
				animation-timing-function: cubic-bezier(0, 0, 0.2, 1);
			}
		`),
	)

	return theme
}
