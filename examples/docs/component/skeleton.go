package component

func init() {
	Register(ComponentPage{
		Name:        "Skeleton",
		Summary:     "Placeholders shaped like content, shown while the content loads.",
		AlsoKnownAs: []string{"Placeholder", "Loading placeholder", "Skeleton text", "Skeleton circle"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicSkeleton),
			Demonstrate("A card while it loads", skeletonCard),
			Demonstrate("Around real content", skeletonAroundContent),
			Demonstrate("Loaded", loadedSkeleton),
			Demonstrate("Variants", skeletonVariants),
			Demonstrate("Circle sizes", skeletonCircleSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("Skeleton", "div", "A placeholder box, or the content it stands in for, marked aria-busy while loading."),
			Anatomy("SkeletonCircle", "div", "A round placeholder, such as for an avatar."),
			Anatomy("SkeletonText", "div", "A placeholder of lines of text, the last one shorter."),
		},
		Accessibility: []string{
			"A skeleton around content marks it aria-busy and hides it until Loading(false); the content stays in the page, so it keeps its size.",
			"Circles and lines of text are hidden from assistive technology: they stand for nothing yet.",
		},
	})
}

func basicSkeleton() IsComponent {
	return Skeleton().Element().Style(H(24))
}

func skeletonCard() IsComponent {
	return Div(
		Div(
			SkeletonCircle().SizeLarge(),
			SkeletonText(2).Element().Style(Grow()),
		).Element().Style(CssFlex(), ItemsCenter(), Gap(4)),
		Skeleton().Element().Style(H(40)),
	).Element().Style(CssGrid(), Gap(4), MaxW(96))
}

func skeletonAroundContent() IsComponent {
	return Skeleton(H3(Text("Ada Lovelace")))
}

func loadedSkeleton() IsComponent {
	return Skeleton(H3(Text("Ada Lovelace"))).Loading(false)
}

func skeletonVariants() IsComponent {
	return Div(
		SkeletonText(2).VariantPulse(),
		SkeletonText(2).VariantShine(),
		SkeletonText(2).VariantStill(),
	).Element().Style(CssGrid(), Gap(6), MaxW(96))
}

func skeletonCircleSizes() IsComponent {
	return Div(
		SkeletonCircle().SizeExtraSmall(),
		SkeletonCircle().SizeSmall(),
		SkeletonCircle().SizeMedium(),
		SkeletonCircle().SizeLarge(),
		SkeletonCircle().SizeExtraLarge(),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
