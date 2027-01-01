package chat

// The page's styles: a window-high column with the chat at its centre.
var (
	pageStyle = []ApplyProp{HDvh(), FontSans(), CssFlex(), FlexCol(), ItemsCenter(), Px(4), Py(6), BgColor(TokenSurfaceSoft)}
	chatStyle = []ApplyProp{WFull(), MaxW2xl(), Grow(), MinH(0)}
)
