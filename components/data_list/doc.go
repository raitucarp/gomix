// Package data_list renders a list of labelled values, such as the
// details of an order or a profile: Chakra UI's DataList, a description
// list.
//
// It is a native dl: each item is a div holding a dt label and its dd
// value. Items stack their label above their value, or put it beside the
// value with OrientationHorizontal.
//
//	DataList(
//		DataListItem(DataListItemLabel(Text("Status")), DataListItemValue(Text("Shipped"))),
//		DataListItem(DataListItemLabel(Text("Total")), DataListItemValue(Text("$42.00"))),
//	).OrientationHorizontal().SizeSmall()
package data_list

//gomix:alias DataList
//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
