package styles

func PointerEventsAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(pointerEventsProp): "auto",
		}
	}
}

func PointerEventsNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(pointerEventsProp): "none",
		}
	}
}
