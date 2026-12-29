package ui

import "github.com/raitucarp/gomix/styles"

// State conditions apply props when a part is in a state, whether the state
// comes from a native attribute, an ARIA attribute or a data attribute set
// by a behaviour, e.g. PartStyle("indicator", StateOpen(Rotate(180))).
func when(selector string, props []styles.ApplyProp) styles.ApplyProp {
	return styles.Is(append([]styles.ApplyProp{styles.SelectorParam(selector)}, props...)...)
}

func StateDisabled(props ...styles.ApplyProp) styles.ApplyProp {
	return when(":disabled, [disabled], [data-disabled], [aria-disabled=true]", props)
}

func StateReadOnly(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[readonly], [data-readonly], [aria-readonly=true]", props)
}

func StateInvalid(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[data-invalid], [aria-invalid=true], [data-state=invalid]", props)
}

func StateRequired(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[required], [data-required], [aria-required=true]", props)
}

func StateChecked(props ...styles.ApplyProp) styles.ApplyProp {
	return when(":checked, [data-checked], [aria-checked=true], [data-state=checked]", props)
}

func StateIndeterminate(props ...styles.ApplyProp) styles.ApplyProp {
	return when(":indeterminate, [data-indeterminate], [aria-checked=mixed], [data-state=indeterminate]", props)
}

func StateOpen(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[open], [data-open], [data-state=open]", props)
}

func StateClosed(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[data-closed], [data-state=closed]", props)
}

func StateExpanded(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[aria-expanded=true], [data-expanded], [data-state=expanded]", props)
}

func StateSelected(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[aria-selected=true], [data-selected]", props)
}

func StatePressed(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[aria-pressed=true], [data-pressed]", props)
}

func StateHighlighted(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[data-highlighted]", props)
}

func StateCurrent(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[aria-current]:not([aria-current=false]), [data-current]", props)
}

func StateLoading(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[data-loading], [aria-busy=true]", props)
}

func StateHorizontal(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[data-orientation=horizontal]", props)
}

func StateVertical(props ...styles.ApplyProp) styles.ApplyProp {
	return when("[data-orientation=vertical]", props)
}
