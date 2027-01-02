package styles

func HyphensNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(hyphensProp): "none",
		}
	}
}

func HyphensManual() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(hyphensProp): "manual",
		}
	}
}

func HyphensAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(hyphensProp): "auto",
		}
	}
}
