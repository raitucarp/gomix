package styles

func FieldSizingFixed() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(fieldSizingProp): "fixed",
		}
	}
}

func FieldSizingContent() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(fieldSizingProp): "content",
		}
	}
}
