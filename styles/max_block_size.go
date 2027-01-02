package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// maxBlockSizeProp is the max-block-size property: the largest the block size may be.
const maxBlockSizeProp Prop = "max-block-size"

// MaxBlockSize sets the maximum block size to a step of the spacing scale: MaxBlockSize(4) is
// calc(var(--spacing) * 4).
func MaxBlockSize[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): spacing(step)}
	}
}

// MaxBlockSizeFraction sets the maximum block size to a fraction of the containing
// block: MaxBlockSizeFraction(0.5) is half of it.
func MaxBlockSizeFraction(fraction float32) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): fmt.Sprintf("calc(%#v * 100%%)", fraction)}
	}
}

// MaxBlockSizeNone removes the limit on the maximum block size.
func MaxBlockSizeNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "none"}
	}
}

// MaxBlockSizePx sets the maximum block size to one pixel.
func MaxBlockSizePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "1px"}
	}
}

// MaxBlockSizeFull sets the maximum block size to the whole containing block.
func MaxBlockSizeFull() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "100%"}
	}
}

// MaxBlockSizeScreen sets the maximum block size to the whole viewport.
func MaxBlockSizeScreen() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "100vh"}
	}
}

// MaxBlockSizeDvw sets the maximum block size to the dynamic viewport's width.
func MaxBlockSizeDvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "100dvw"}
	}
}

// MaxBlockSizeDvh sets the maximum block size to the dynamic viewport's height.
func MaxBlockSizeDvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "100dvh"}
	}
}

// MaxBlockSizeLvw sets the maximum block size to the large viewport's width.
func MaxBlockSizeLvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "100lvw"}
	}
}

// MaxBlockSizeLvh sets the maximum block size to the large viewport's height.
func MaxBlockSizeLvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "100lvh"}
	}
}

// MaxBlockSizeSvw sets the maximum block size to the small viewport's width.
func MaxBlockSizeSvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "100svw"}
	}
}

// MaxBlockSizeSvh sets the maximum block size to the small viewport's height.
func MaxBlockSizeSvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "100svh"}
	}
}

// MaxBlockSizeMin sets the maximum block size to the content's smallest size.
func MaxBlockSizeMin() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "min-content"}
	}
}

// MaxBlockSizeMax sets the maximum block size to the content's largest size.
func MaxBlockSizeMax() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "max-content"}
	}
}

// MaxBlockSizeFit fits the maximum block size to the content, within the space available.
func MaxBlockSizeFit() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "fit-content"}
	}
}

// MaxBlockSizeLh sets the maximum block size to one line of text.
func MaxBlockSizeLh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): "1lh"}
	}
}

// MaxBlockSizeBy sets the maximum block size to any length, as in MaxBlockSizeBy(value.Rem(20)).
func MaxBlockSizeBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(maxBlockSizeProp): val.Value()}
	}
}
