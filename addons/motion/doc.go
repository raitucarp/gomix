// Package motion brings pages to life with CSS animation: entrances as
// elements scroll into view, hover effects, gentle ambient movement,
// colourful animated backdrops and gradient text.
//
// Install the addon once, then mark the components that move:
//
//	Web(
//		MotionAddon(),
//		PageAt("/", Page(
//			Motion(hero).BackdropAurora(),
//			Motion(title).TextShimmer(),
//			Motion(features).EntranceRise().Stagger(80),
//			Motion(card).HoverLift(),
//			Motion(logo).AmbientFloat(),
//		)),
//	)
//
// Everything is CSS, written only on the pages that use it, plus a small
// script that starts entrances when they scroll into view and follows the
// pointer for the spotlight backdrop. Without the script, or when the
// reader asks for reduced motion, every element simply shows, still.
//
// Backdrops and gradient text are painted with a blend of three hues,
// BlendGo unless Blend picks another, in light and dark mode.
package motion

//gomix:alias Motion

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
