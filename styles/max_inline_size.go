package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// maxInlineSizeProp is the max-inline-size property: the largest the inline size may be.
const maxInlineSizeProp Prop = "max-inline-size"

// MaxInlineSize sets the maximum inline size to a step of the spacing scale: MaxInlineSize(4) is
// calc(var(--spacing) * 4).
func MaxInlineSize[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): spacing(step)}
	}
}

// MaxInlineSizeFraction sets the maximum inline size to a fraction of the containing
// block: MaxInlineSizeFraction(0.5) is half of it.
func MaxInlineSizeFraction(fraction float32) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): fmt.Sprintf("calc(%#v * 100%%)", fraction)}
	}
}

// MaxInlineSize3xs sets the maximum inline size to the 3xs container size.
func MaxInlineSize3xs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "3xs")}
	}
}

// MaxInlineSize2xs sets the maximum inline size to the 2xs container size.
func MaxInlineSize2xs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "2xs")}
	}
}

// MaxInlineSizeXs sets the maximum inline size to the xs container size.
func MaxInlineSizeXs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "xs")}
	}
}

// MaxInlineSizeSm sets the maximum inline size to the sm container size.
func MaxInlineSizeSm() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "sm")}
	}
}

// MaxInlineSizeMd sets the maximum inline size to the md container size.
func MaxInlineSizeMd() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "md")}
	}
}

// MaxInlineSizeLg sets the maximum inline size to the lg container size.
func MaxInlineSizeLg() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "lg")}
	}
}

// MaxInlineSizeXl sets the maximum inline size to the xl container size.
func MaxInlineSizeXl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "xl")}
	}
}

// MaxInlineSize2xl sets the maximum inline size to the 2xl container size.
func MaxInlineSize2xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "2xl")}
	}
}

// MaxInlineSize3xl sets the maximum inline size to the 3xl container size.
func MaxInlineSize3xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "3xl")}
	}
}

// MaxInlineSize4xl sets the maximum inline size to the 4xl container size.
func MaxInlineSize4xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "4xl")}
	}
}

// MaxInlineSize5xl sets the maximum inline size to the 5xl container size.
func MaxInlineSize5xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "5xl")}
	}
}

// MaxInlineSize6xl sets the maximum inline size to the 6xl container size.
func MaxInlineSize6xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "6xl")}
	}
}

// MaxInlineSize7xl sets the maximum inline size to the 7xl container size.
func MaxInlineSize7xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): s.theme.UseVarKey(themeContainer, "7xl")}
	}
}

// MaxInlineSizeNone removes the limit on the maximum inline size.
func MaxInlineSizeNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "none"}
	}
}

// MaxInlineSizePx sets the maximum inline size to one pixel.
func MaxInlineSizePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "1px"}
	}
}

// MaxInlineSizeFull sets the maximum inline size to the whole containing block.
func MaxInlineSizeFull() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "100%"}
	}
}

// MaxInlineSizeScreen sets the maximum inline size to the whole viewport.
func MaxInlineSizeScreen() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "100vw"}
	}
}

// MaxInlineSizeDvw sets the maximum inline size to the dynamic viewport's width.
func MaxInlineSizeDvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "100dvw"}
	}
}

// MaxInlineSizeDvh sets the maximum inline size to the dynamic viewport's height.
func MaxInlineSizeDvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "100dvh"}
	}
}

// MaxInlineSizeLvw sets the maximum inline size to the large viewport's width.
func MaxInlineSizeLvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "100lvw"}
	}
}

// MaxInlineSizeLvh sets the maximum inline size to the large viewport's height.
func MaxInlineSizeLvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "100lvh"}
	}
}

// MaxInlineSizeSvw sets the maximum inline size to the small viewport's width.
func MaxInlineSizeSvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "100svw"}
	}
}

// MaxInlineSizeSvh sets the maximum inline size to the small viewport's height.
func MaxInlineSizeSvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "100svh"}
	}
}

// MaxInlineSizeMin sets the maximum inline size to the content's smallest size.
func MaxInlineSizeMin() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "min-content"}
	}
}

// MaxInlineSizeMax sets the maximum inline size to the content's largest size.
func MaxInlineSizeMax() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "max-content"}
	}
}

// MaxInlineSizeFit fits the maximum inline size to the content, within the space available.
func MaxInlineSizeFit() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): "fit-content"}
	}
}

// MaxInlineSizeBy sets the maximum inline size to any length, as in MaxInlineSizeBy(value.Rem(20)).
func MaxInlineSizeBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxInlineSizeProp): val.Value()}
	}
}
