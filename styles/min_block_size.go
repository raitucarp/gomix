package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// minBlockSizeProp is the min-block-size property: the smallest the block size may be.
const minBlockSizeProp Prop = "min-block-size"

// MinBlockSize sets the minimum block size to a step of the spacing scale: MinBlockSize(4) is
// calc(var(--spacing) * 4).
func MinBlockSize[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): spacing(step)}
	}
}

// MinBlockSizeFraction sets the minimum block size to a fraction of the containing
// block: MinBlockSizeFraction(0.5) is half of it.
func MinBlockSizeFraction(fraction float32) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): fmt.Sprintf("calc(%#v * 100%%)", fraction)}
	}
}

// MinBlockSizeAuto lets the browser work out the minimum block size.
func MinBlockSizeAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "auto"}
	}
}

// MinBlockSizePx sets the minimum block size to one pixel.
func MinBlockSizePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "1px"}
	}
}

// MinBlockSizeFull sets the minimum block size to the whole containing block.
func MinBlockSizeFull() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "100%"}
	}
}

// MinBlockSizeScreen sets the minimum block size to the whole viewport.
func MinBlockSizeScreen() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "100vh"}
	}
}

// MinBlockSizeDvw sets the minimum block size to the dynamic viewport's width.
func MinBlockSizeDvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "100dvw"}
	}
}

// MinBlockSizeDvh sets the minimum block size to the dynamic viewport's height.
func MinBlockSizeDvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "100dvh"}
	}
}

// MinBlockSizeLvw sets the minimum block size to the large viewport's width.
func MinBlockSizeLvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "100lvw"}
	}
}

// MinBlockSizeLvh sets the minimum block size to the large viewport's height.
func MinBlockSizeLvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "100lvh"}
	}
}

// MinBlockSizeSvw sets the minimum block size to the small viewport's width.
func MinBlockSizeSvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "100svw"}
	}
}

// MinBlockSizeSvh sets the minimum block size to the small viewport's height.
func MinBlockSizeSvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "100svh"}
	}
}

// MinBlockSizeMin sets the minimum block size to the content's smallest size.
func MinBlockSizeMin() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "min-content"}
	}
}

// MinBlockSizeMax sets the minimum block size to the content's largest size.
func MinBlockSizeMax() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "max-content"}
	}
}

// MinBlockSizeFit fits the minimum block size to the content, within the space available.
func MinBlockSizeFit() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "fit-content"}
	}
}

// MinBlockSizeLh sets the minimum block size to one line of text.
func MinBlockSizeLh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): "1lh"}
	}
}

// MinBlockSizeBy sets the minimum block size to any length, as in MinBlockSizeBy(value.Rem(20)).
func MinBlockSizeBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(minBlockSizeProp): val.Value()}
	}
}
