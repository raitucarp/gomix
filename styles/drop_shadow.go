package styles

import (
	"fmt"
	"strings"

	"github.com/raitucarp/gomix/constants"
	"github.com/raitucarp/gomix/value"
)

// dropShadowOfTheme sets the filter to a drop shadow of a size of the
// theme, with each of its colours replaced by the drop shadow colour when
// one is set, as Tailwind CSS writes drop-shadow-md.
func dropShadowOfTheme(namespace constants.ThemeNamespace, size string) ApplyProp {
	return func(s *Style) StyleProp {
		shadows := s.theme.UseVarKey(namespace, size)
		if shadow, found := s.theme.FixedValue(namespace, size); found {
			shadows = shadow
		}
		return &Properties{string(filterProp): dropShadowsOf(shadows)}
	}
}

// dropShadowsOf writes a list of shadows as drop-shadow() filters, one for
// each, since a drop-shadow() draws only one, with the colour of each
// replaced by the drop shadow colour when one is set.
func dropShadowsOf(shadows string) string {
	list := splitOutsideParentheses(shadows, func(character rune) bool { return character == ',' })
	filters := make([]string, len(list))
	for index, shadow := range list {
		filters[index] = "drop-shadow(" + shadowsColoredBy(shadow, dropShadowColor) + ")"
	}
	return strings.Join(filters, " ")
}

func DropShadow2xs() ApplyProp {
	return dropShadowOfTheme(themeShadow, "2xs")
}

func DropShadowXs() ApplyProp {
	return dropShadowOfTheme(themeDropShadow, "xs")
}

func DropShadowSm() ApplyProp {
	return dropShadowOfTheme(themeDropShadow, "sm")
}

func DropShadowMd() ApplyProp {
	return dropShadowOfTheme(themeDropShadow, "md")
}

func DropShadowLg() ApplyProp {
	return dropShadowOfTheme(themeDropShadow, "lg")
}

func DropShadowXl() ApplyProp {
	return dropShadowOfTheme(themeDropShadow, "xl")
}

func DropShadow2xl() ApplyProp {
	return dropShadowOfTheme(themeDropShadow, "2xl")
}

func DropShadowNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): "drop-shadow(0 0 #0000)",
		}
	}
}

// DropShadow sets the filter to a drop shadow of val, one shadow or a list
// of them, each drawn by its own drop-shadow(). The drop shadow colour,
// when set, replaces the colour of each, as in Tailwind CSS.
func DropShadow(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): dropShadowsOf(val.Value()),
		}
	}
}

func DropShadowInherit() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): "inherit",
		}
	}
}

func DropShadowCurrent() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): "currentColor",
		}
	}
}

func DropShadowTransparent() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): "transparent",
		}
	}
}

func DropShadowBlack() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, "black"),
		}
	}
}

func DropShadowWhite() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, "white"),
		}
	}
}

func DropShadowAmber(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-%d", scale)),
		}
	}
}
func DropShadowAmberAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-alpha-%d", scale)),
		}
	}
}
func DropShadowAmberDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-dark-%d", scale)),
		}
	}
}
func DropShadowAmberDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("amber-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowBlackAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("black-alpha-%d", scale)),
		}
	}
}
func DropShadowBlue(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-%d", scale)),
		}
	}
}
func DropShadowBlueAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-alpha-%d", scale)),
		}
	}
}
func DropShadowBlueDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-dark-%d", scale)),
		}
	}
}
func DropShadowBlueDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("blue-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowBronze(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-%d", scale)),
		}
	}
}
func DropShadowBronzeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-alpha-%d", scale)),
		}
	}
}
func DropShadowBronzeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-dark-%d", scale)),
		}
	}
}
func DropShadowBronzeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("bronze-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowBrown(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-%d", scale)),
		}
	}
}
func DropShadowBrownAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-alpha-%d", scale)),
		}
	}
}
func DropShadowBrownDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-dark-%d", scale)),
		}
	}
}
func DropShadowBrownDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("brown-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowCrimson(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-%d", scale)),
		}
	}
}
func DropShadowCrimsonAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-alpha-%d", scale)),
		}
	}
}
func DropShadowCrimsonDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-dark-%d", scale)),
		}
	}
}
func DropShadowCrimsonDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("crimson-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowCyan(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-%d", scale)),
		}
	}
}
func DropShadowCyanAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-alpha-%d", scale)),
		}
	}
}
func DropShadowCyanDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-dark-%d", scale)),
		}
	}
}
func DropShadowCyanDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("cyan-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowGold(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-%d", scale)),
		}
	}
}
func DropShadowGoldAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-alpha-%d", scale)),
		}
	}
}
func DropShadowGoldDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-dark-%d", scale)),
		}
	}
}
func DropShadowGoldDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("gold-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowGrass(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-%d", scale)),
		}
	}
}
func DropShadowGrassAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-alpha-%d", scale)),
		}
	}
}
func DropShadowGrassDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-dark-%d", scale)),
		}
	}
}
func DropShadowGrassDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("grass-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowGray(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-%d", scale)),
		}
	}
}
func DropShadowGrayAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-alpha-%d", scale)),
		}
	}
}
func DropShadowGrayDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-dark-%d", scale)),
		}
	}
}
func DropShadowGrayDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("gray-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowGreen(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-%d", scale)),
		}
	}
}
func DropShadowGreenAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-alpha-%d", scale)),
		}
	}
}
func DropShadowGreenDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-dark-%d", scale)),
		}
	}
}
func DropShadowGreenDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("green-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowIndigo(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-%d", scale)),
		}
	}
}
func DropShadowIndigoAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-alpha-%d", scale)),
		}
	}
}
func DropShadowIndigoDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-dark-%d", scale)),
		}
	}
}
func DropShadowIndigoDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("indigo-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowIris(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-%d", scale)),
		}
	}
}
func DropShadowIrisAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-alpha-%d", scale)),
		}
	}
}
func DropShadowIrisDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-dark-%d", scale)),
		}
	}
}
func DropShadowIrisDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("iris-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowJade(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-%d", scale)),
		}
	}
}
func DropShadowJadeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-alpha-%d", scale)),
		}
	}
}
func DropShadowJadeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-dark-%d", scale)),
		}
	}
}
func DropShadowJadeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("jade-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowLime(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-%d", scale)),
		}
	}
}
func DropShadowLimeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-alpha-%d", scale)),
		}
	}
}
func DropShadowLimeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-dark-%d", scale)),
		}
	}
}
func DropShadowLimeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("lime-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowMauve(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-%d", scale)),
		}
	}
}
func DropShadowMauveAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-alpha-%d", scale)),
		}
	}
}
func DropShadowMauveDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-dark-%d", scale)),
		}
	}
}
func DropShadowMauveDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("mauve-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowMint(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-%d", scale)),
		}
	}
}
func DropShadowMintAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-alpha-%d", scale)),
		}
	}
}
func DropShadowMintDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-dark-%d", scale)),
		}
	}
}
func DropShadowMintDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("mint-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowOlive(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-%d", scale)),
		}
	}
}
func DropShadowOliveAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-alpha-%d", scale)),
		}
	}
}
func DropShadowOliveDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-dark-%d", scale)),
		}
	}
}
func DropShadowOliveDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("olive-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowOrange(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-%d", scale)),
		}
	}
}
func DropShadowOrangeAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-alpha-%d", scale)),
		}
	}
}
func DropShadowOrangeDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-dark-%d", scale)),
		}
	}
}
func DropShadowOrangeDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("orange-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowPink(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-%d", scale)),
		}
	}
}
func DropShadowPinkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-alpha-%d", scale)),
		}
	}
}
func DropShadowPinkDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-dark-%d", scale)),
		}
	}
}
func DropShadowPinkDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("pink-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowPlum(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-%d", scale)),
		}
	}
}
func DropShadowPlumAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-alpha-%d", scale)),
		}
	}
}
func DropShadowPlumDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-dark-%d", scale)),
		}
	}
}
func DropShadowPlumDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("plum-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowPurple(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-%d", scale)),
		}
	}
}
func DropShadowPurpleAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-alpha-%d", scale)),
		}
	}
}
func DropShadowPurpleDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-dark-%d", scale)),
		}
	}
}
func DropShadowPurpleDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("purple-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowRed(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-%d", scale)),
		}
	}
}
func DropShadowRedAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-alpha-%d", scale)),
		}
	}
}
func DropShadowRedDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-dark-%d", scale)),
		}
	}
}
func DropShadowRedDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("red-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowRuby(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-%d", scale)),
		}
	}
}
func DropShadowRubyAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-alpha-%d", scale)),
		}
	}
}
func DropShadowRubyDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-dark-%d", scale)),
		}
	}
}
func DropShadowRubyDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("ruby-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowSage(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-%d", scale)),
		}
	}
}
func DropShadowSageAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-alpha-%d", scale)),
		}
	}
}
func DropShadowSageDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-dark-%d", scale)),
		}
	}
}
func DropShadowSageDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sage-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowSand(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-%d", scale)),
		}
	}
}
func DropShadowSandAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-alpha-%d", scale)),
		}
	}
}
func DropShadowSandDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-dark-%d", scale)),
		}
	}
}
func DropShadowSandDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sand-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowSky(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-%d", scale)),
		}
	}
}
func DropShadowSkyAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-alpha-%d", scale)),
		}
	}
}
func DropShadowSkyDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-dark-%d", scale)),
		}
	}
}
func DropShadowSkyDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("sky-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowSlate(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-%d", scale)),
		}
	}
}
func DropShadowSlateAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-alpha-%d", scale)),
		}
	}
}
func DropShadowSlateDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-dark-%d", scale)),
		}
	}
}
func DropShadowSlateDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("slate-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowTeal(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-%d", scale)),
		}
	}
}
func DropShadowTealAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-alpha-%d", scale)),
		}
	}
}
func DropShadowTealDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-dark-%d", scale)),
		}
	}
}
func DropShadowTealDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("teal-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowTomato(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-%d", scale)),
		}
	}
}
func DropShadowTomatoAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-alpha-%d", scale)),
		}
	}
}
func DropShadowTomatoDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-dark-%d", scale)),
		}
	}
}
func DropShadowTomatoDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("tomato-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowViolet(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-%d", scale)),
		}
	}
}
func DropShadowVioletAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-alpha-%d", scale)),
		}
	}
}
func DropShadowVioletDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-dark-%d", scale)),
		}
	}
}
func DropShadowVioletDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("violet-dark-alpha-%d", scale)),
		}
	}
}
func DropShadowWhiteAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("white-alpha-%d", scale)),
		}
	}
}
func DropShadowYellow(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-%d", scale)),
		}
	}
}
func DropShadowYellowAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-alpha-%d", scale)),
		}
	}
}
func DropShadowYellowDark(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-dark-%d", scale)),
		}
	}
}

func DropShadowYellowDarkAlpha(scale int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): s.theme.UseVarKey(themeColor, fmt.Sprintf("yellow-dark-alpha-%d", scale)),
		}
	}
}

func DropShadowColor(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(dropShadowColor): val.Value(),
		}
	}
}

// DropShadow with the Tailwind CSS palettes, steps 50 to 950.
func DropShadowEmerald(scale int) ApplyProp {
	return paletteStep(string(dropShadowColor), "emerald", scale)
}
func DropShadowFuchsia(scale int) ApplyProp {
	return paletteStep(string(dropShadowColor), "fuchsia", scale)
}
func DropShadowRose(scale int) ApplyProp { return paletteStep(string(dropShadowColor), "rose", scale) }
func DropShadowZinc(scale int) ApplyProp { return paletteStep(string(dropShadowColor), "zinc", scale) }
func DropShadowNeutral(scale int) ApplyProp {
	return paletteStep(string(dropShadowColor), "neutral", scale)
}
func DropShadowStone(scale int) ApplyProp {
	return paletteStep(string(dropShadowColor), "stone", scale)
}
func DropShadowMist(scale int) ApplyProp { return paletteStep(string(dropShadowColor), "mist", scale) }
func DropShadowTaupe(scale int) ApplyProp {
	return paletteStep(string(dropShadowColor), "taupe", scale)
}
