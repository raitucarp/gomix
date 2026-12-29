// Package skeleton renders placeholders that stand in for content while it
// loads: Chakra UI's Skeleton, SkeletonCircle and SkeletonText, and Open
// UI's skeleton.
//
// A skeleton around real content takes that content's size and hides it
// until it is loaded; Loading(false) reveals it. Circle and Text draw
// placeholders of their own shape.
//
//	Skeleton(Text("Ada Lovelace")).Loading(stillLoading)
//	SkeletonCircle().SizeLarge()
//	SkeletonText(3).VariantShine()
package skeleton

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
