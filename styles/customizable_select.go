package styles

// The parts of a customizable select (appearance: base-select), styled as
// pseudo-elements of the select and its options.
const (
	selectPicker     StyleVariant = "&::picker(select) { %s }"
	selectPickerIcon StyleVariant = "&::picker-icon { %s }"
	optionCheckmark  StyleVariant = "&::checkmark { %s }"
)

func init() {
	for variant, name := range map[StyleVariant]string{
		selectPicker:     "select-picker",
		selectPickerIcon: "select-picker-icon",
		optionCheckmark:  "option-checkmark",
	} {
		styleVariantMap[variant] = name
		variantByName[name] = variant
		variantRank[variant] = variantRank[placeholder]
	}
}

// AppearanceBaseSelect opts a select, and its picker through SelectPicker,
// into the customizable rendering, so both can be styled like any element.
// Browsers without it keep their native select.
func AppearanceBaseSelect() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(appearanceProp): "base-select",
		}
	}
}

// SelectPicker styles the drop-down of a customizable select
// (::picker(select)).
func SelectPicker(props ...ApplyProp) ApplyProp { return selectPicker.makeStyleProp(props...) }

// SelectPickerIcon styles the arrow of a customizable select
// (::picker-icon).
func SelectPickerIcon(props ...ApplyProp) ApplyProp {
	return selectPickerIcon.makeStyleProp(props...)
}

// OptionCheckmark styles the mark a customizable select's option shows when
// selected (::checkmark).
func OptionCheckmark(props ...ApplyProp) ApplyProp { return optionCheckmark.makeStyleProp(props...) }
