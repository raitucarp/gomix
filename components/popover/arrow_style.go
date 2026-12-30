package popover

// arrowStyle points the arrow at the trigger from whichever side of it
// the content is placed on, read from the positioner's data-placement.
// The arrow takes its colours from the panel it sits in, so the arrows of
// other overlays built on it (tooltips, toggle tips, hover cards) match
// their own panels.
func arrowStyle() []ApplyProp {
	side := func(placement string, props ...ApplyProp) ApplyProp {
		return In(append([]ApplyProp{SelectorParam("[data-placement^=" + placement + "]")}, props...)...)
	}
	aligned := func(placements string, props ...ApplyProp) ApplyProp {
		return In(append([]ApplyProp{SelectorParam(placements)}, props...)...)
	}
	return []ApplyProp{
		Absolute(), W(2), H(2), Rotate(45), BgInherit(), BorderInherit(), PointerEventsNone(),
		side("top", TopFull(), NegMt(1), InsetX(0), MxAuto(), BorderR(), BorderB()),
		side("bottom", CssTop(0), NegMt(1), InsetX(0), MxAuto(), BorderL(), BorderT()),
		side("left", LeftFull(), NegMl(1), InsetY(0), MyAuto(), BorderT(), BorderR()),
		side("right", CssLeft(0), NegMl(1), InsetY(0), MyAuto(), BorderB(), BorderL()),
		aligned("[data-placement=top-start], [data-placement=bottom-start]", CssLeft(4), RightAuto(), Mx(0)),
		aligned("[data-placement=top-end], [data-placement=bottom-end]", CssRight(4), LeftAuto(), Mx(0)),
		aligned("[data-placement=left-start], [data-placement=right-start]", CssTop(3), BottomAuto(), My(0)),
		aligned("[data-placement=left-end], [data-placement=right-end]", CssBottom(3), TopAuto(), My(0)),
	}
}
