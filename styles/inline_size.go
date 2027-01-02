package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// inlineSizeProp is the inline-size property: the size of a box along the line of text (its width in horizontal writing).
const inlineSizeProp Prop = "inline-size"

// InlineSize sets the inline size to a step of the spacing scale: InlineSize(4) is
// calc(var(--spacing) * 4).
func InlineSize[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): spacing(step)}
	}
}

// InlineSizeFraction sets the inline size to a fraction of the containing
// block: InlineSizeFraction(0.5) is half of it.
func InlineSizeFraction(fraction float32) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): fmt.Sprintf("calc(%#v * 100%%)", fraction)}
	}
}

// InlineSize3xs sets the inline size to the 3xs container size.
func InlineSize3xs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "3xs")}
	}
}

// InlineSize2xs sets the inline size to the 2xs container size.
func InlineSize2xs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "2xs")}
	}
}

// InlineSizeXs sets the inline size to the xs container size.
func InlineSizeXs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "xs")}
	}
}

// InlineSizeSm sets the inline size to the sm container size.
func InlineSizeSm() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "sm")}
	}
}

// InlineSizeMd sets the inline size to the md container size.
func InlineSizeMd() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "md")}
	}
}

// InlineSizeLg sets the inline size to the lg container size.
func InlineSizeLg() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "lg")}
	}
}

// InlineSizeXl sets the inline size to the xl container size.
func InlineSizeXl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "xl")}
	}
}

// InlineSize2xl sets the inline size to the 2xl container size.
func InlineSize2xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "2xl")}
	}
}

// InlineSize3xl sets the inline size to the 3xl container size.
func InlineSize3xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "3xl")}
	}
}

// InlineSize4xl sets the inline size to the 4xl container size.
func InlineSize4xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "4xl")}
	}
}

// InlineSize5xl sets the inline size to the 5xl container size.
func InlineSize5xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "5xl")}
	}
}

// InlineSize6xl sets the inline size to the 6xl container size.
func InlineSize6xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "6xl")}
	}
}

// InlineSize7xl sets the inline size to the 7xl container size.
func InlineSize7xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): s.theme.UseVarKey(themeContainer, "7xl")}
	}
}

// InlineSizeAuto lets the browser work out the inline size.
func InlineSizeAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "auto"}
	}
}

// InlineSizePx sets the inline size to one pixel.
func InlineSizePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "1px"}
	}
}

// InlineSizeFull sets the inline size to the whole containing block.
func InlineSizeFull() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "100%"}
	}
}

// InlineSizeScreen sets the inline size to the whole viewport.
func InlineSizeScreen() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "100vw"}
	}
}

// InlineSizeDvw sets the inline size to the dynamic viewport's width.
func InlineSizeDvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "100dvw"}
	}
}

// InlineSizeDvh sets the inline size to the dynamic viewport's height.
func InlineSizeDvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "100dvh"}
	}
}

// InlineSizeLvw sets the inline size to the large viewport's width.
func InlineSizeLvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "100lvw"}
	}
}

// InlineSizeLvh sets the inline size to the large viewport's height.
func InlineSizeLvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "100lvh"}
	}
}

// InlineSizeSvw sets the inline size to the small viewport's width.
func InlineSizeSvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "100svw"}
	}
}

// InlineSizeSvh sets the inline size to the small viewport's height.
func InlineSizeSvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "100svh"}
	}
}

// InlineSizeMin sets the inline size to the content's smallest size.
func InlineSizeMin() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "min-content"}
	}
}

// InlineSizeMax sets the inline size to the content's largest size.
func InlineSizeMax() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "max-content"}
	}
}

// InlineSizeFit fits the inline size to the content, within the space available.
func InlineSizeFit() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): "fit-content"}
	}
}

// InlineSizeBy sets the inline size to any length, as in InlineSizeBy(value.Rem(20)).
func InlineSizeBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(inlineSizeProp): val.Value()}
	}
}
