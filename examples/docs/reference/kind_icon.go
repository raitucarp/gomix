package reference

// kindIcons draw each kind of declaration, in the counts of a package and
// in the badge of each declaration: a type is a shape, a function a boxed
// f, a method hangs off its type, and a constant or variable is a value.
var kindIcons = map[DeclarationKind]func() IsComponent{
	DeclarationType:     func() IsComponent { return LuShapes() },
	DeclarationFunction: func() IsComponent { return LuSquareFunction() },
	DeclarationMethod:   func() IsComponent { return LuCornerDownRight() },
	DeclarationConstant: func() IsComponent { return LuHash() },
	DeclarationVariable: func() IsComponent { return LuVariable() },
}

// packageIcon is a package's icon; a package without one has the gomix
// one.
func packageIcon(documented ReferencePackage) IsComponent {
	icon := PackageIcon(documented.Path)
	if icon == nil {
		icon = PackageIcon("")
	}
	return icon()
}

// packageTile is a package's icon on a tinted square, beside its name on
// its card.
func packageTile(documented ReferencePackage, style []ApplyProp) *HtmlElement {
	return Span(Icon(packageIcon(documented))).Element().Aria("hidden", "true").Element().Style(style...)
}

// largePackageTile is a package's icon on a larger square, beside the
// title of its page.
func largePackageTile(documented ReferencePackage, style []ApplyProp) *HtmlElement {
	return Span(Icon(packageIcon(documented)).SizeLg()).Element().Aria("hidden", "true").Element().Style(style...)
}
