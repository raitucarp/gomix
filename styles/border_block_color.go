package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// The logical border colour properties of the block axis. Their utilities
// take the same colours as BorderTop: a keyword, a step of a colour scale,
// or any colour.
const (
	borderBlockStartColorProp Prop = "border-block-start-color"
	borderBlockEndColorProp   Prop = "border-block-end-color"
)

func BorderBlockStartInherit() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): "inherit",
		}
	}
}

func BorderBlockStartCurrent() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): "currentColor",
		}
	}
}

func BorderBlockStartTransparent() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): "transparent",
		}
	}
}

func BorderBlockStartBlack() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, "black"),
		}
	}
}

func BorderBlockStartWhite() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, "white"),
		}
	}
}

func BorderBlockStartAmber(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-%d", scale)),
		}
	}
}

func BorderBlockStartAmberAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartAmberDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-dark-%d", scale)),
		}
	}
}

func BorderBlockStartAmberDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartBlackAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("black-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartBlue(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-%d", scale)),
		}
	}
}

func BorderBlockStartBlueAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartBlueDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-dark-%d", scale)),
		}
	}
}

func BorderBlockStartBlueDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartBronze(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-%d", scale)),
		}
	}
}

func BorderBlockStartBronzeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartBronzeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-dark-%d", scale)),
		}
	}
}

func BorderBlockStartBronzeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartBrown(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-%d", scale)),
		}
	}
}

func BorderBlockStartBrownAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartBrownDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-dark-%d", scale)),
		}
	}
}

func BorderBlockStartBrownDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartCrimson(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-%d", scale)),
		}
	}
}

func BorderBlockStartCrimsonAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartCrimsonDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-dark-%d", scale)),
		}
	}
}

func BorderBlockStartCrimsonDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartCyan(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-%d", scale)),
		}
	}
}

func BorderBlockStartCyanAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartCyanDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-dark-%d", scale)),
		}
	}
}

func BorderBlockStartCyanDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartGold(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-%d", scale)),
		}
	}
}

func BorderBlockStartGoldAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartGoldDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-dark-%d", scale)),
		}
	}
}

func BorderBlockStartGoldDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartGrass(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-%d", scale)),
		}
	}
}

func BorderBlockStartGrassAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartGrassDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-dark-%d", scale)),
		}
	}
}

func BorderBlockStartGrassDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartGray(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-%d", scale)),
		}
	}
}

func BorderBlockStartGrayAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartGrayDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-dark-%d", scale)),
		}
	}
}

func BorderBlockStartGrayDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartGreen(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-%d", scale)),
		}
	}
}

func BorderBlockStartGreenAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartGreenDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-dark-%d", scale)),
		}
	}
}

func BorderBlockStartGreenDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartIndigo(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-%d", scale)),
		}
	}
}

func BorderBlockStartIndigoAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartIndigoDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-dark-%d", scale)),
		}
	}
}

func BorderBlockStartIndigoDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartIris(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-%d", scale)),
		}
	}
}

func BorderBlockStartIrisAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartIrisDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-dark-%d", scale)),
		}
	}
}

func BorderBlockStartIrisDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartJade(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-%d", scale)),
		}
	}
}

func BorderBlockStartJadeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartJadeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-dark-%d", scale)),
		}
	}
}

func BorderBlockStartJadeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartLime(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-%d", scale)),
		}
	}
}

func BorderBlockStartLimeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartLimeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-dark-%d", scale)),
		}
	}
}

func BorderBlockStartLimeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartMauve(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-%d", scale)),
		}
	}
}

func BorderBlockStartMauveAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartMauveDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-dark-%d", scale)),
		}
	}
}

func BorderBlockStartMauveDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartMint(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-%d", scale)),
		}
	}
}

func BorderBlockStartMintAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartMintDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-dark-%d", scale)),
		}
	}
}

func BorderBlockStartMintDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartOlive(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-%d", scale)),
		}
	}
}

func BorderBlockStartOliveAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartOliveDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-dark-%d", scale)),
		}
	}
}

func BorderBlockStartOliveDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartOrange(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-%d", scale)),
		}
	}
}

func BorderBlockStartOrangeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartOrangeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-dark-%d", scale)),
		}
	}
}

func BorderBlockStartOrangeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartPink(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-%d", scale)),
		}
	}
}

func BorderBlockStartPinkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartPinkDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-dark-%d", scale)),
		}
	}
}

func BorderBlockStartPinkDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartPlum(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-%d", scale)),
		}
	}
}

func BorderBlockStartPlumAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartPlumDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-dark-%d", scale)),
		}
	}
}

func BorderBlockStartPlumDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartPurple(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-%d", scale)),
		}
	}
}

func BorderBlockStartPurpleAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartPurpleDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-dark-%d", scale)),
		}
	}
}

func BorderBlockStartPurpleDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartRed(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-%d", scale)),
		}
	}
}

func BorderBlockStartRedAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartRedDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-dark-%d", scale)),
		}
	}
}

func BorderBlockStartRedDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartRuby(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-%d", scale)),
		}
	}
}

func BorderBlockStartRubyAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartRubyDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-dark-%d", scale)),
		}
	}
}

func BorderBlockStartRubyDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartSage(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-%d", scale)),
		}
	}
}

func BorderBlockStartSageAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartSageDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-dark-%d", scale)),
		}
	}
}

func BorderBlockStartSageDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartSand(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-%d", scale)),
		}
	}
}

func BorderBlockStartSandAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartSandDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-dark-%d", scale)),
		}
	}
}

func BorderBlockStartSandDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartSky(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-%d", scale)),
		}
	}
}

func BorderBlockStartSkyAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartSkyDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-dark-%d", scale)),
		}
	}
}

func BorderBlockStartSkyDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartSlate(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-%d", scale)),
		}
	}
}

func BorderBlockStartSlateAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartSlateDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-dark-%d", scale)),
		}
	}
}

func BorderBlockStartSlateDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartTeal(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-%d", scale)),
		}
	}
}

func BorderBlockStartTealAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartTealDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-dark-%d", scale)),
		}
	}
}

func BorderBlockStartTealDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartTomato(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-%d", scale)),
		}
	}
}

func BorderBlockStartTomatoAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartTomatoDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-dark-%d", scale)),
		}
	}
}

func BorderBlockStartTomatoDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartViolet(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-%d", scale)),
		}
	}
}

func BorderBlockStartVioletAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartVioletDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-dark-%d", scale)),
		}
	}
}

func BorderBlockStartVioletDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartWhiteAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("white-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartYellow(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-%d", scale)),
		}
	}
}

func BorderBlockStartYellowAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartYellowDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-dark-%d", scale)),
		}
	}
}

func BorderBlockStartYellowDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockStartColor(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockStartColorProp): val.Value(),
		}
	}
}

func BorderBlockEndInherit() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): "inherit",
		}
	}
}

func BorderBlockEndCurrent() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): "currentColor",
		}
	}
}

func BorderBlockEndTransparent() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): "transparent",
		}
	}
}

func BorderBlockEndBlack() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, "black"),
		}
	}
}

func BorderBlockEndWhite() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, "white"),
		}
	}
}

func BorderBlockEndAmber(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-%d", scale)),
		}
	}
}

func BorderBlockEndAmberAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndAmberDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-dark-%d", scale)),
		}
	}
}

func BorderBlockEndAmberDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndBlackAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("black-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndBlue(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-%d", scale)),
		}
	}
}

func BorderBlockEndBlueAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndBlueDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-dark-%d", scale)),
		}
	}
}

func BorderBlockEndBlueDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndBronze(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-%d", scale)),
		}
	}
}

func BorderBlockEndBronzeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndBronzeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-dark-%d", scale)),
		}
	}
}

func BorderBlockEndBronzeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndBrown(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-%d", scale)),
		}
	}
}

func BorderBlockEndBrownAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndBrownDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-dark-%d", scale)),
		}
	}
}

func BorderBlockEndBrownDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndCrimson(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-%d", scale)),
		}
	}
}

func BorderBlockEndCrimsonAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndCrimsonDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-dark-%d", scale)),
		}
	}
}

func BorderBlockEndCrimsonDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndCyan(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-%d", scale)),
		}
	}
}

func BorderBlockEndCyanAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndCyanDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-dark-%d", scale)),
		}
	}
}

func BorderBlockEndCyanDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndGold(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-%d", scale)),
		}
	}
}

func BorderBlockEndGoldAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndGoldDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-dark-%d", scale)),
		}
	}
}

func BorderBlockEndGoldDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndGrass(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-%d", scale)),
		}
	}
}

func BorderBlockEndGrassAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndGrassDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-dark-%d", scale)),
		}
	}
}

func BorderBlockEndGrassDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndGray(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-%d", scale)),
		}
	}
}

func BorderBlockEndGrayAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndGrayDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-dark-%d", scale)),
		}
	}
}

func BorderBlockEndGrayDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndGreen(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-%d", scale)),
		}
	}
}

func BorderBlockEndGreenAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndGreenDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-dark-%d", scale)),
		}
	}
}

func BorderBlockEndGreenDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndIndigo(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-%d", scale)),
		}
	}
}

func BorderBlockEndIndigoAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndIndigoDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-dark-%d", scale)),
		}
	}
}

func BorderBlockEndIndigoDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndIris(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-%d", scale)),
		}
	}
}

func BorderBlockEndIrisAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndIrisDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-dark-%d", scale)),
		}
	}
}

func BorderBlockEndIrisDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndJade(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-%d", scale)),
		}
	}
}

func BorderBlockEndJadeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndJadeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-dark-%d", scale)),
		}
	}
}

func BorderBlockEndJadeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndLime(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-%d", scale)),
		}
	}
}

func BorderBlockEndLimeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndLimeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-dark-%d", scale)),
		}
	}
}

func BorderBlockEndLimeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndMauve(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-%d", scale)),
		}
	}
}

func BorderBlockEndMauveAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndMauveDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-dark-%d", scale)),
		}
	}
}

func BorderBlockEndMauveDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndMint(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-%d", scale)),
		}
	}
}

func BorderBlockEndMintAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndMintDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-dark-%d", scale)),
		}
	}
}

func BorderBlockEndMintDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndOlive(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-%d", scale)),
		}
	}
}

func BorderBlockEndOliveAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndOliveDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-dark-%d", scale)),
		}
	}
}

func BorderBlockEndOliveDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndOrange(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-%d", scale)),
		}
	}
}

func BorderBlockEndOrangeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndOrangeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-dark-%d", scale)),
		}
	}
}

func BorderBlockEndOrangeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndPink(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-%d", scale)),
		}
	}
}

func BorderBlockEndPinkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndPinkDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-dark-%d", scale)),
		}
	}
}

func BorderBlockEndPinkDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndPlum(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-%d", scale)),
		}
	}
}

func BorderBlockEndPlumAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndPlumDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-dark-%d", scale)),
		}
	}
}

func BorderBlockEndPlumDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndPurple(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-%d", scale)),
		}
	}
}

func BorderBlockEndPurpleAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndPurpleDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-dark-%d", scale)),
		}
	}
}

func BorderBlockEndPurpleDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndRed(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-%d", scale)),
		}
	}
}

func BorderBlockEndRedAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndRedDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-dark-%d", scale)),
		}
	}
}

func BorderBlockEndRedDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndRuby(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-%d", scale)),
		}
	}
}

func BorderBlockEndRubyAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndRubyDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-dark-%d", scale)),
		}
	}
}

func BorderBlockEndRubyDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndSage(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-%d", scale)),
		}
	}
}

func BorderBlockEndSageAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndSageDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-dark-%d", scale)),
		}
	}
}

func BorderBlockEndSageDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndSand(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-%d", scale)),
		}
	}
}

func BorderBlockEndSandAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndSandDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-dark-%d", scale)),
		}
	}
}

func BorderBlockEndSandDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndSky(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-%d", scale)),
		}
	}
}

func BorderBlockEndSkyAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndSkyDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-dark-%d", scale)),
		}
	}
}

func BorderBlockEndSkyDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndSlate(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-%d", scale)),
		}
	}
}

func BorderBlockEndSlateAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndSlateDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-dark-%d", scale)),
		}
	}
}

func BorderBlockEndSlateDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndTeal(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-%d", scale)),
		}
	}
}

func BorderBlockEndTealAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndTealDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-dark-%d", scale)),
		}
	}
}

func BorderBlockEndTealDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndTomato(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-%d", scale)),
		}
	}
}

func BorderBlockEndTomatoAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndTomatoDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-dark-%d", scale)),
		}
	}
}

func BorderBlockEndTomatoDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndViolet(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-%d", scale)),
		}
	}
}

func BorderBlockEndVioletAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndVioletDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-dark-%d", scale)),
		}
	}
}

func BorderBlockEndVioletDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndWhiteAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("white-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndYellow(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-%d", scale)),
		}
	}
}

func BorderBlockEndYellowAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndYellowDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-dark-%d", scale)),
		}
	}
}

func BorderBlockEndYellowDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-dark-alpha-%d", scale)),
		}
	}
}

func BorderBlockEndColor(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(borderBlockEndColorProp): val.Value(),
		}
	}
}

// BorderBlockStart with the Tailwind CSS palettes, steps 50 to 950.
func BorderBlockStartEmerald(scale int) ApplyProp {
	return paletteStep(string(borderBlockStartColorProp), "emerald", scale)
}
func BorderBlockStartFuchsia(scale int) ApplyProp {
	return paletteStep(string(borderBlockStartColorProp), "fuchsia", scale)
}
func BorderBlockStartRose(scale int) ApplyProp {
	return paletteStep(string(borderBlockStartColorProp), "rose", scale)
}
func BorderBlockStartZinc(scale int) ApplyProp {
	return paletteStep(string(borderBlockStartColorProp), "zinc", scale)
}
func BorderBlockStartNeutral(scale int) ApplyProp {
	return paletteStep(string(borderBlockStartColorProp), "neutral", scale)
}
func BorderBlockStartStone(scale int) ApplyProp {
	return paletteStep(string(borderBlockStartColorProp), "stone", scale)
}
func BorderBlockStartMist(scale int) ApplyProp {
	return paletteStep(string(borderBlockStartColorProp), "mist", scale)
}
func BorderBlockStartTaupe(scale int) ApplyProp {
	return paletteStep(string(borderBlockStartColorProp), "taupe", scale)
}

// BorderBlockEnd with the Tailwind CSS palettes, steps 50 to 950.
func BorderBlockEndEmerald(scale int) ApplyProp {
	return paletteStep(string(borderBlockEndColorProp), "emerald", scale)
}
func BorderBlockEndFuchsia(scale int) ApplyProp {
	return paletteStep(string(borderBlockEndColorProp), "fuchsia", scale)
}
func BorderBlockEndRose(scale int) ApplyProp {
	return paletteStep(string(borderBlockEndColorProp), "rose", scale)
}
func BorderBlockEndZinc(scale int) ApplyProp {
	return paletteStep(string(borderBlockEndColorProp), "zinc", scale)
}
func BorderBlockEndNeutral(scale int) ApplyProp {
	return paletteStep(string(borderBlockEndColorProp), "neutral", scale)
}
func BorderBlockEndStone(scale int) ApplyProp {
	return paletteStep(string(borderBlockEndColorProp), "stone", scale)
}
func BorderBlockEndMist(scale int) ApplyProp {
	return paletteStep(string(borderBlockEndColorProp), "mist", scale)
}
func BorderBlockEndTaupe(scale int) ApplyProp {
	return paletteStep(string(borderBlockEndColorProp), "taupe", scale)
}
