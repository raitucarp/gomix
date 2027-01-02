package popover

import "github.com/raitucarp/gomix/styles"

// arrowStyle points the arrow at the trigger from whichever side of it
// the content is placed on, read from the positioner's data-placement.
// The arrow takes its colours from the panel it sits in, so the arrows of
// other overlays built on it (tooltips, toggle tips, hover cards) match
// their own panels. The sides are physical, as placements are, and the
// arrow's corner is drawn by physical borders of the rotated square; the
// start and end alignments follow the writing direction.
func arrowStyle() []styles.ApplyProp {
	side := func(placement string, props ...styles.ApplyProp) styles.ApplyProp {
		return styles.In(append([]styles.ApplyProp{styles.SelectorParam("[data-placement^=" + placement + "]")}, props...)...)
	}
	aligned := func(placements string, props ...styles.ApplyProp) styles.ApplyProp {
		return styles.In(append([]styles.ApplyProp{styles.SelectorParam(placements)}, props...)...)
	}
	return []styles.ApplyProp{
		styles.Absolute(), styles.W(2), styles.H(2), styles.Rotate(45), styles.BgInherit(), styles.BorderInherit(), styles.PointerEventsNone(),
		side("top", styles.TopFull(), styles.NegMt(1), styles.InsetX(0), styles.MxAuto(), styles.BorderR(), styles.BorderB()),   // physical: the rotated square's corner
		side("bottom", styles.Top(0), styles.NegMt(1), styles.InsetX(0), styles.MxAuto(), styles.BorderL(), styles.BorderT()),   // physical: the rotated square's corner
		side("left", styles.LeftFull(), styles.NegMl(1), styles.InsetY(0), styles.MyAuto(), styles.BorderT(), styles.BorderR()), // physical: a placement on the left
		side("right", styles.Left(0), styles.NegMl(1), styles.InsetY(0), styles.MyAuto(), styles.BorderB(), styles.BorderL()),   // physical: a placement on the right
		aligned("[data-placement=top-start], [data-placement=bottom-start]", styles.Start(4), styles.EndAuto(), styles.Mx(0)),
		aligned("[data-placement=top-end], [data-placement=bottom-end]", styles.End(4), styles.StartAuto(), styles.Mx(0)),
		aligned("[data-placement=left-start], [data-placement=right-start]", styles.Top(3), styles.BottomAuto(), styles.My(0)),
		aligned("[data-placement=left-end], [data-placement=right-end]", styles.Bottom(3), styles.TopAuto(), styles.My(0)),
	}
}
