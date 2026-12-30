package styles

func ScrollAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollBehaviorProp): "auto",
		}
	}
}

func ScrollSmooth() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollBehaviorProp): "smooth",
		}
	}
}
