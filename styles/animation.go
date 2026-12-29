package styles

import (
	"github.com/raitucarp/gomix/value"
)

func AnimateSpin() ApplyProp {
	return func(s *Style) StyleProp {

		return &Properties{
			string(animationProp): s.theme.UseVarKey(themeAnimate, "spin"),
		}
	}
}

func AnimatePing() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(animationProp): s.theme.UseVarKey(themeAnimate, "ping"),
		}
	}
}

func AnimatePulse() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(animationProp): s.theme.UseVarKey(themeAnimate, "pulse"),
		}
	}
}

func AnimateBounce() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(animationProp): s.theme.UseVarKey(themeAnimate, "bounce"),
		}
	}
}

func AnimateNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(animationProp): "none",
		}
	}
}

func Animate(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(animationProp): val.Value(),
		}
	}
}
