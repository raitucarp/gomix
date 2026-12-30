package styles

func Isolate() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(isolationProp): "isolate",
		}
	}
}

func IsolationAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(isolationProp): "auto",
		}
	}
}
