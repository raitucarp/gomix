package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// blockSizeProp is the block-size property: the size of a box across the lines of text (its height in horizontal writing).
const blockSizeProp Prop = "block-size"

// BlockSize sets the block size to a step of the spacing scale: BlockSize(4) is
// calc(var(--spacing) * 4).
func BlockSize[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): spacing(step)}
	}
}

// BlockSizeFraction sets the block size to a fraction of the containing
// block: BlockSizeFraction(0.5) is half of it.
func BlockSizeFraction(fraction float32) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): fmt.Sprintf("calc(%#v * 100%%)", fraction)}
	}
}

// BlockSizeAuto lets the browser work out the block size.
func BlockSizeAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "auto"}
	}
}

// BlockSizePx sets the block size to one pixel.
func BlockSizePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "1px"}
	}
}

// BlockSizeFull sets the block size to the whole containing block.
func BlockSizeFull() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "100%"}
	}
}

// BlockSizeScreen sets the block size to the whole viewport.
func BlockSizeScreen() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "100vh"}
	}
}

// BlockSizeDvw sets the block size to the dynamic viewport's width.
func BlockSizeDvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "100dvw"}
	}
}

// BlockSizeDvh sets the block size to the dynamic viewport's height.
func BlockSizeDvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "100dvh"}
	}
}

// BlockSizeLvw sets the block size to the large viewport's width.
func BlockSizeLvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "100lvw"}
	}
}

// BlockSizeLvh sets the block size to the large viewport's height.
func BlockSizeLvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "100lvh"}
	}
}

// BlockSizeSvw sets the block size to the small viewport's width.
func BlockSizeSvw() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "100svw"}
	}
}

// BlockSizeSvh sets the block size to the small viewport's height.
func BlockSizeSvh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "100svh"}
	}
}

// BlockSizeMin sets the block size to the content's smallest size.
func BlockSizeMin() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "min-content"}
	}
}

// BlockSizeMax sets the block size to the content's largest size.
func BlockSizeMax() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "max-content"}
	}
}

// BlockSizeFit fits the block size to the content, within the space available.
func BlockSizeFit() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "fit-content"}
	}
}

// BlockSizeLh sets the block size to one line of text.
func BlockSizeLh() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): "1lh"}
	}
}

// BlockSizeBy sets the block size to any length, as in BlockSizeBy(value.Rem(20)).
func BlockSizeBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(blockSizeProp): val.Value()}
	}
}
