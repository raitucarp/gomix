package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// minInlineSizeProp is the min-inline-size property: the smallest the inline size may be.
const minInlineSizeProp Prop = "min-inline-size"

// MinInlineSize sets the minimum inline size to a step of the spacing scale: MinInlineSize(4) is
// calc(var(--spacing) * 4).
func MinInlineSize[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): spacing(step)}
	}
}

// MinInlineSizeFraction sets the minimum inline size to a fraction of the containing
// block: MinInlineSizeFraction(0.5) is half of it.
func MinInlineSizeFraction(fraction float32) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): fmt.Sprintf("calc(%#v * 100%%)", fraction)}
	}
}

// MinInlineSize3xs sets the minimum inline size to the 3xs container size.
func MinInlineSize3xs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "3xs")}
	}
}

// MinInlineSize2xs sets the minimum inline size to the 2xs container size.
func MinInlineSize2xs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "2xs")}
	}
}

// MinInlineSizeXs sets the minimum inline size to the xs container size.
func MinInlineSizeXs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "xs")}
	}
}

// MinInlineSizeSm sets the minimum inline size to the sm container size.
func MinInlineSizeSm() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "sm")}
	}
}

// MinInlineSizeMd sets the minimum inline size to the md container size.
func MinInlineSizeMd() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "md")}
	}
}

// MinInlineSizeLg sets the minimum inline size to the lg container size.
func MinInlineSizeLg() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "lg")}
	}
}

// MinInlineSizeXl sets the minimum inline size to the xl container size.
func MinInlineSizeXl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "xl")}
	}
}

// MinInlineSize2xl sets the minimum inline size to the 2xl container size.
func MinInlineSize2xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "2xl")}
	}
}

// MinInlineSize3xl sets the minimum inline size to the 3xl container size.
func MinInlineSize3xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "3xl")}
	}
}

// MinInlineSize4xl sets the minimum inline size to the 4xl container size.
func MinInlineSize4xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "4xl")}
	}
}

// MinInlineSize5xl sets the minimum inline size to the 5xl container size.
func MinInlineSize5xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "5xl")}
	}
}

// MinInlineSize6xl sets the minimum inline size to the 6xl container size.
func MinInlineSize6xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "6xl")}
	}
}

// MinInlineSize7xl sets the minimum inline size to the 7xl container size.
func MinInlineSize7xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): s.theme.UseVarKey(themeContainer, "7xl")}
	}
}

// MinInlineSizeAuto lets the browser work out the minimum inline size.
func MinInlineSizeAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "auto"}
	}
}

// MinInlineSizePx sets the minimum inline size to one pixel.
func MinInlineSizePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "1px"}
	}
}

// MinInlineSizeFull sets the minimum inline size to the whole containing block.
func MinInlineSizeFull() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "100%"}
	}
}

// MinInlineSizeScreen sets the minimum inline size to the whole viewport.
func MinInlineSizeScreen() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "100vw"}
	}
}

// MinInlineSizeDvw sets the minimum inline size to the dynamic viewport's width.
func MinInlineSizeDvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "100dvw"}
	}
}

// MinInlineSizeDvh sets the minimum inline size to the dynamic viewport's height.
func MinInlineSizeDvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "100dvh"}
	}
}

// MinInlineSizeLvw sets the minimum inline size to the large viewport's width.
func MinInlineSizeLvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "100lvw"}
	}
}

// MinInlineSizeLvh sets the minimum inline size to the large viewport's height.
func MinInlineSizeLvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "100lvh"}
	}
}

// MinInlineSizeSvw sets the minimum inline size to the small viewport's width.
func MinInlineSizeSvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "100svw"}
	}
}

// MinInlineSizeSvh sets the minimum inline size to the small viewport's height.
func MinInlineSizeSvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "100svh"}
	}
}

// MinInlineSizeMin sets the minimum inline size to the content's smallest size.
func MinInlineSizeMin() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "min-content"}
	}
}

// MinInlineSizeMax sets the minimum inline size to the content's largest size.
func MinInlineSizeMax() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "max-content"}
	}
}

// MinInlineSizeFit fits the minimum inline size to the content, within the space available.
func MinInlineSizeFit() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): "fit-content"}
	}
}

// MinInlineSizeBy sets the minimum inline size to any length, as in MinInlineSizeBy(value.Rem(20)).
func MinInlineSizeBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minInlineSizeProp): val.Value()}
	}
}
