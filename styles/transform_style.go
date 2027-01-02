package styles

func Transform3d() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(transformStyleProp): "preserve-3d",
		}
	}
}

// TransformFlat draws the element's 3D-transformed children flat in its
// own plane.
func TransformFlat() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(transformStyleProp): "flat",
		}
	}
}

// TransformFkat draws 3D-transformed children flat.
//
// Deprecated: misspelt; use TransformFlat.
func TransformFkat() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(transformStyleProp): "flat",
		}
	}
}
