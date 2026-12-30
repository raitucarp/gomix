package addon

// alpinePluginTable lists the plugin functions and the directives each
// plugin brings.
func alpinePluginTable() *HtmlElement {
	return DataTable(
		[]string{"Function", "Plugin", "Brings"},
		[]string{"AlpineCollapsePlugin", "collapse", "x-collapse: Collapse"},
		[]string{"AlpineIntersectPlugin", "intersect", "x-intersect: Intersect"},
		[]string{"AlpineMaskPlugin", "mask", "x-mask: Mask"},
		[]string{"AlpineFocusPlugin", "focus", "x-trap: Trap, and the $focus helper"},
		[]string{"AlpineAnchorPlugin", "anchor", "x-anchor: Anchor"},
		[]string{"AlpineSortPlugin", "sort", "x-sort: Sort"},
		[]string{"AlpineResizePlugin", "resize", "x-resize: Resize"},
		[]string{"AlpinePersistPlugin", "persist", "the $persist helper, used in your data objects' JavaScript"},
		[]string{"AlpineMorphPlugin", "morph", "Alpine.morph, used from JavaScript"},
	)
}

// alpinePluginDirectiveTable lists the methods of each plugin directive's
// builder. Every builder ends with Attribute, which writes the directive
// and returns the Alpine builder.
func alpinePluginDirectiveTable() *HtmlElement {
	return DataTable(
		[]string{"Builder", "Methods", "Writes"},
		[]string{"Collapse()", "Duration(\"300ms\"), Min(\"50px\")", "x-collapse.duration.300ms"},
		[]string{"Intersect(method)", "Enter, Leave, Once, Half, Threshold(percentage), Margin(values...)", "x-intersect:enter.once=\"method\""},
		[]string{"Mask(pattern)", "Dynamic, for a pattern computed by an expression", "x-mask=\"99/99/9999\", x-mask:dynamic"},
		[]string{"Trap(state)", "Inert, NoScroll, NoReturn, NoAutofocus (one of them)", "x-trap.noscroll=\"open\""},
		[]string{"Anchor(reference)", "Bottom, BottomStart, BottomEnd, Top, TopStart, TopEnd, Left, LeftStart, LeftEnd, Right, RightStart, RightEnd; Offset(pixels); NoStyle; AttachToID(id)", "x-anchor.bottom-start.offset.6=\"$refs.button\""},
		[]string{"Sort()", "Handle(method), Group(name), Ghost, Config(options); Item, Position(index) for an item", "x-sort, x-sort:group, x-sort:item"},
		[]string{"Resize()", "AssignTo(variable, state), Document", "x-resize, x-resize:document"},
		[]string{"Transition()", "Enter, EnterStart, EnterEnd, Leave, LeaveStart, LeaveEnd (classes); Modifiers", "x-transition:enter=\"classes\"; core, no plugin"},
	)
}
