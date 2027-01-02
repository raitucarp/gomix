package styles

import "fmt"

// The colour forms of From, Via and To, as the other colour utilities
// have them: a keyword, or a step of a colour scale of the theme, so
// FromSky(500) is from-sky-500.

func FromInherit() ApplyProp {
	return fromColorStop.setColor("inherit")
}

func FromCurrent() ApplyProp {
	return fromColorStop.setColor("currentColor")
}

func FromTransparent() ApplyProp {
	return fromColorStop.setColor("transparent")
}

func FromBlack() ApplyProp {
	return fromColorStop.setThemeColor("black")
}

func FromWhite() ApplyProp {
	return fromColorStop.setThemeColor("white")
}

func FromAmber(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("amber-%d", scale))
}

func FromAmberAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("amber-alpha-%d", scale))
}

func FromAmberDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("amber-dark-%d", scale))
}

func FromAmberDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("amber-dark-alpha-%d", scale))
}

func FromBlackAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("black-alpha-%d", scale))
}

func FromBlue(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("blue-%d", scale))
}

func FromBlueAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("blue-alpha-%d", scale))
}

func FromBlueDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("blue-dark-%d", scale))
}

func FromBlueDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("blue-dark-alpha-%d", scale))
}

func FromBronze(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("bronze-%d", scale))
}

func FromBronzeAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("bronze-alpha-%d", scale))
}

func FromBronzeDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("bronze-dark-%d", scale))
}

func FromBronzeDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("bronze-dark-alpha-%d", scale))
}

func FromBrown(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("brown-%d", scale))
}

func FromBrownAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("brown-alpha-%d", scale))
}

func FromBrownDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("brown-dark-%d", scale))
}

func FromBrownDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("brown-dark-alpha-%d", scale))
}

func FromCrimson(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("crimson-%d", scale))
}

func FromCrimsonAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("crimson-alpha-%d", scale))
}

func FromCrimsonDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("crimson-dark-%d", scale))
}

func FromCrimsonDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("crimson-dark-alpha-%d", scale))
}

func FromCyan(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("cyan-%d", scale))
}

func FromCyanAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("cyan-alpha-%d", scale))
}

func FromCyanDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("cyan-dark-%d", scale))
}

func FromCyanDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("cyan-dark-alpha-%d", scale))
}

func FromGold(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("gold-%d", scale))
}

func FromGoldAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("gold-alpha-%d", scale))
}

func FromGoldDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("gold-dark-%d", scale))
}

func FromGoldDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("gold-dark-alpha-%d", scale))
}

func FromGrass(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("grass-%d", scale))
}

func FromGrassAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("grass-alpha-%d", scale))
}

func FromGrassDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("grass-dark-%d", scale))
}

func FromGrassDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("grass-dark-alpha-%d", scale))
}

func FromGray(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("gray-%d", scale))
}

func FromGrayAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("gray-alpha-%d", scale))
}

func FromGrayDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("gray-dark-%d", scale))
}

func FromGrayDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("gray-dark-alpha-%d", scale))
}

func FromGreen(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("green-%d", scale))
}

func FromGreenAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("green-alpha-%d", scale))
}

func FromGreenDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("green-dark-%d", scale))
}

func FromGreenDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("green-dark-alpha-%d", scale))
}

func FromIndigo(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("indigo-%d", scale))
}

func FromIndigoAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("indigo-alpha-%d", scale))
}

func FromIndigoDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("indigo-dark-%d", scale))
}

func FromIndigoDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("indigo-dark-alpha-%d", scale))
}

func FromIris(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("iris-%d", scale))
}

func FromIrisAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("iris-alpha-%d", scale))
}

func FromIrisDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("iris-dark-%d", scale))
}

func FromIrisDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("iris-dark-alpha-%d", scale))
}

func FromJade(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("jade-%d", scale))
}

func FromJadeAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("jade-alpha-%d", scale))
}

func FromJadeDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("jade-dark-%d", scale))
}

func FromJadeDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("jade-dark-alpha-%d", scale))
}

func FromLime(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("lime-%d", scale))
}

func FromLimeAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("lime-alpha-%d", scale))
}

func FromLimeDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("lime-dark-%d", scale))
}

func FromLimeDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("lime-dark-alpha-%d", scale))
}

func FromMauve(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("mauve-%d", scale))
}

func FromMauveAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("mauve-alpha-%d", scale))
}

func FromMauveDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("mauve-dark-%d", scale))
}

func FromMauveDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("mauve-dark-alpha-%d", scale))
}

func FromMint(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("mint-%d", scale))
}

func FromMintAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("mint-alpha-%d", scale))
}

func FromMintDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("mint-dark-%d", scale))
}

func FromMintDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("mint-dark-alpha-%d", scale))
}

func FromOlive(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("olive-%d", scale))
}

func FromOliveAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("olive-alpha-%d", scale))
}

func FromOliveDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("olive-dark-%d", scale))
}

func FromOliveDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("olive-dark-alpha-%d", scale))
}

func FromOrange(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("orange-%d", scale))
}

func FromOrangeAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("orange-alpha-%d", scale))
}

func FromOrangeDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("orange-dark-%d", scale))
}

func FromOrangeDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("orange-dark-alpha-%d", scale))
}

func FromPink(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("pink-%d", scale))
}

func FromPinkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("pink-alpha-%d", scale))
}

func FromPinkDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("pink-dark-%d", scale))
}

func FromPinkDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("pink-dark-alpha-%d", scale))
}

func FromPlum(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("plum-%d", scale))
}

func FromPlumAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("plum-alpha-%d", scale))
}

func FromPlumDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("plum-dark-%d", scale))
}

func FromPlumDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("plum-dark-alpha-%d", scale))
}

func FromPurple(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("purple-%d", scale))
}

func FromPurpleAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("purple-alpha-%d", scale))
}

func FromPurpleDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("purple-dark-%d", scale))
}

func FromPurpleDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("purple-dark-alpha-%d", scale))
}

func FromRed(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("red-%d", scale))
}

func FromRedAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("red-alpha-%d", scale))
}

func FromRedDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("red-dark-%d", scale))
}

func FromRedDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("red-dark-alpha-%d", scale))
}

func FromRuby(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("ruby-%d", scale))
}

func FromRubyAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("ruby-alpha-%d", scale))
}

func FromRubyDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("ruby-dark-%d", scale))
}

func FromRubyDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("ruby-dark-alpha-%d", scale))
}

func FromSage(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sage-%d", scale))
}

func FromSageAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sage-alpha-%d", scale))
}

func FromSageDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sage-dark-%d", scale))
}

func FromSageDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sage-dark-alpha-%d", scale))
}

func FromSand(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sand-%d", scale))
}

func FromSandAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sand-alpha-%d", scale))
}

func FromSandDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sand-dark-%d", scale))
}

func FromSandDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sand-dark-alpha-%d", scale))
}

func FromSky(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sky-%d", scale))
}

func FromSkyAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sky-alpha-%d", scale))
}

func FromSkyDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sky-dark-%d", scale))
}

func FromSkyDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("sky-dark-alpha-%d", scale))
}

func FromSlate(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("slate-%d", scale))
}

func FromSlateAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("slate-alpha-%d", scale))
}

func FromSlateDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("slate-dark-%d", scale))
}

func FromSlateDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("slate-dark-alpha-%d", scale))
}

func FromTeal(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("teal-%d", scale))
}

func FromTealAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("teal-alpha-%d", scale))
}

func FromTealDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("teal-dark-%d", scale))
}

func FromTealDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("teal-dark-alpha-%d", scale))
}

func FromTomato(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("tomato-%d", scale))
}

func FromTomatoAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("tomato-alpha-%d", scale))
}

func FromTomatoDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("tomato-dark-%d", scale))
}

func FromTomatoDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("tomato-dark-alpha-%d", scale))
}

func FromViolet(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("violet-%d", scale))
}

func FromVioletAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("violet-alpha-%d", scale))
}

func FromVioletDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("violet-dark-%d", scale))
}

func FromVioletDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("violet-dark-alpha-%d", scale))
}

func FromWhiteAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("white-alpha-%d", scale))
}

func FromYellow(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("yellow-%d", scale))
}

func FromYellowAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("yellow-alpha-%d", scale))
}

func FromYellowDark(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("yellow-dark-%d", scale))
}

func FromYellowDarkAlpha(scale int) ApplyProp {
	return fromColorStop.setThemeColor(fmt.Sprintf("yellow-dark-alpha-%d", scale))
}

func ViaInherit() ApplyProp {
	return viaColorStop.setColor("inherit")
}

func ViaCurrent() ApplyProp {
	return viaColorStop.setColor("currentColor")
}

func ViaTransparent() ApplyProp {
	return viaColorStop.setColor("transparent")
}

func ViaBlack() ApplyProp {
	return viaColorStop.setThemeColor("black")
}

func ViaWhite() ApplyProp {
	return viaColorStop.setThemeColor("white")
}

func ViaAmber(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("amber-%d", scale))
}

func ViaAmberAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("amber-alpha-%d", scale))
}

func ViaAmberDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("amber-dark-%d", scale))
}

func ViaAmberDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("amber-dark-alpha-%d", scale))
}

func ViaBlackAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("black-alpha-%d", scale))
}

func ViaBlue(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("blue-%d", scale))
}

func ViaBlueAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("blue-alpha-%d", scale))
}

func ViaBlueDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("blue-dark-%d", scale))
}

func ViaBlueDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("blue-dark-alpha-%d", scale))
}

func ViaBronze(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("bronze-%d", scale))
}

func ViaBronzeAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("bronze-alpha-%d", scale))
}

func ViaBronzeDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("bronze-dark-%d", scale))
}

func ViaBronzeDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("bronze-dark-alpha-%d", scale))
}

func ViaBrown(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("brown-%d", scale))
}

func ViaBrownAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("brown-alpha-%d", scale))
}

func ViaBrownDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("brown-dark-%d", scale))
}

func ViaBrownDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("brown-dark-alpha-%d", scale))
}

func ViaCrimson(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("crimson-%d", scale))
}

func ViaCrimsonAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("crimson-alpha-%d", scale))
}

func ViaCrimsonDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("crimson-dark-%d", scale))
}

func ViaCrimsonDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("crimson-dark-alpha-%d", scale))
}

func ViaCyan(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("cyan-%d", scale))
}

func ViaCyanAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("cyan-alpha-%d", scale))
}

func ViaCyanDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("cyan-dark-%d", scale))
}

func ViaCyanDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("cyan-dark-alpha-%d", scale))
}

func ViaGold(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("gold-%d", scale))
}

func ViaGoldAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("gold-alpha-%d", scale))
}

func ViaGoldDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("gold-dark-%d", scale))
}

func ViaGoldDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("gold-dark-alpha-%d", scale))
}

func ViaGrass(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("grass-%d", scale))
}

func ViaGrassAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("grass-alpha-%d", scale))
}

func ViaGrassDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("grass-dark-%d", scale))
}

func ViaGrassDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("grass-dark-alpha-%d", scale))
}

func ViaGray(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("gray-%d", scale))
}

func ViaGrayAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("gray-alpha-%d", scale))
}

func ViaGrayDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("gray-dark-%d", scale))
}

func ViaGrayDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("gray-dark-alpha-%d", scale))
}

func ViaGreen(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("green-%d", scale))
}

func ViaGreenAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("green-alpha-%d", scale))
}

func ViaGreenDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("green-dark-%d", scale))
}

func ViaGreenDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("green-dark-alpha-%d", scale))
}

func ViaIndigo(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("indigo-%d", scale))
}

func ViaIndigoAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("indigo-alpha-%d", scale))
}

func ViaIndigoDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("indigo-dark-%d", scale))
}

func ViaIndigoDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("indigo-dark-alpha-%d", scale))
}

func ViaIris(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("iris-%d", scale))
}

func ViaIrisAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("iris-alpha-%d", scale))
}

func ViaIrisDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("iris-dark-%d", scale))
}

func ViaIrisDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("iris-dark-alpha-%d", scale))
}

func ViaJade(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("jade-%d", scale))
}

func ViaJadeAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("jade-alpha-%d", scale))
}

func ViaJadeDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("jade-dark-%d", scale))
}

func ViaJadeDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("jade-dark-alpha-%d", scale))
}

func ViaLime(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("lime-%d", scale))
}

func ViaLimeAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("lime-alpha-%d", scale))
}

func ViaLimeDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("lime-dark-%d", scale))
}

func ViaLimeDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("lime-dark-alpha-%d", scale))
}

func ViaMauve(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("mauve-%d", scale))
}

func ViaMauveAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("mauve-alpha-%d", scale))
}

func ViaMauveDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("mauve-dark-%d", scale))
}

func ViaMauveDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("mauve-dark-alpha-%d", scale))
}

func ViaMint(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("mint-%d", scale))
}

func ViaMintAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("mint-alpha-%d", scale))
}

func ViaMintDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("mint-dark-%d", scale))
}

func ViaMintDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("mint-dark-alpha-%d", scale))
}

func ViaOlive(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("olive-%d", scale))
}

func ViaOliveAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("olive-alpha-%d", scale))
}

func ViaOliveDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("olive-dark-%d", scale))
}

func ViaOliveDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("olive-dark-alpha-%d", scale))
}

func ViaOrange(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("orange-%d", scale))
}

func ViaOrangeAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("orange-alpha-%d", scale))
}

func ViaOrangeDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("orange-dark-%d", scale))
}

func ViaOrangeDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("orange-dark-alpha-%d", scale))
}

func ViaPink(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("pink-%d", scale))
}

func ViaPinkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("pink-alpha-%d", scale))
}

func ViaPinkDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("pink-dark-%d", scale))
}

func ViaPinkDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("pink-dark-alpha-%d", scale))
}

func ViaPlum(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("plum-%d", scale))
}

func ViaPlumAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("plum-alpha-%d", scale))
}

func ViaPlumDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("plum-dark-%d", scale))
}

func ViaPlumDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("plum-dark-alpha-%d", scale))
}

func ViaPurple(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("purple-%d", scale))
}

func ViaPurpleAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("purple-alpha-%d", scale))
}

func ViaPurpleDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("purple-dark-%d", scale))
}

func ViaPurpleDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("purple-dark-alpha-%d", scale))
}

func ViaRed(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("red-%d", scale))
}

func ViaRedAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("red-alpha-%d", scale))
}

func ViaRedDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("red-dark-%d", scale))
}

func ViaRedDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("red-dark-alpha-%d", scale))
}

func ViaRuby(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("ruby-%d", scale))
}

func ViaRubyAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("ruby-alpha-%d", scale))
}

func ViaRubyDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("ruby-dark-%d", scale))
}

func ViaRubyDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("ruby-dark-alpha-%d", scale))
}

func ViaSage(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sage-%d", scale))
}

func ViaSageAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sage-alpha-%d", scale))
}

func ViaSageDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sage-dark-%d", scale))
}

func ViaSageDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sage-dark-alpha-%d", scale))
}

func ViaSand(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sand-%d", scale))
}

func ViaSandAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sand-alpha-%d", scale))
}

func ViaSandDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sand-dark-%d", scale))
}

func ViaSandDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sand-dark-alpha-%d", scale))
}

func ViaSky(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sky-%d", scale))
}

func ViaSkyAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sky-alpha-%d", scale))
}

func ViaSkyDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sky-dark-%d", scale))
}

func ViaSkyDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("sky-dark-alpha-%d", scale))
}

func ViaSlate(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("slate-%d", scale))
}

func ViaSlateAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("slate-alpha-%d", scale))
}

func ViaSlateDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("slate-dark-%d", scale))
}

func ViaSlateDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("slate-dark-alpha-%d", scale))
}

func ViaTeal(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("teal-%d", scale))
}

func ViaTealAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("teal-alpha-%d", scale))
}

func ViaTealDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("teal-dark-%d", scale))
}

func ViaTealDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("teal-dark-alpha-%d", scale))
}

func ViaTomato(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("tomato-%d", scale))
}

func ViaTomatoAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("tomato-alpha-%d", scale))
}

func ViaTomatoDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("tomato-dark-%d", scale))
}

func ViaTomatoDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("tomato-dark-alpha-%d", scale))
}

func ViaViolet(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("violet-%d", scale))
}

func ViaVioletAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("violet-alpha-%d", scale))
}

func ViaVioletDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("violet-dark-%d", scale))
}

func ViaVioletDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("violet-dark-alpha-%d", scale))
}

func ViaWhiteAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("white-alpha-%d", scale))
}

func ViaYellow(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("yellow-%d", scale))
}

func ViaYellowAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("yellow-alpha-%d", scale))
}

func ViaYellowDark(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("yellow-dark-%d", scale))
}

func ViaYellowDarkAlpha(scale int) ApplyProp {
	return viaColorStop.setThemeColor(fmt.Sprintf("yellow-dark-alpha-%d", scale))
}

func ToInherit() ApplyProp {
	return toColorStop.setColor("inherit")
}

func ToCurrent() ApplyProp {
	return toColorStop.setColor("currentColor")
}

func ToTransparent() ApplyProp {
	return toColorStop.setColor("transparent")
}

func ToBlack() ApplyProp {
	return toColorStop.setThemeColor("black")
}

func ToWhite() ApplyProp {
	return toColorStop.setThemeColor("white")
}

func ToAmber(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("amber-%d", scale))
}

func ToAmberAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("amber-alpha-%d", scale))
}

func ToAmberDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("amber-dark-%d", scale))
}

func ToAmberDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("amber-dark-alpha-%d", scale))
}

func ToBlackAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("black-alpha-%d", scale))
}

func ToBlue(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("blue-%d", scale))
}

func ToBlueAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("blue-alpha-%d", scale))
}

func ToBlueDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("blue-dark-%d", scale))
}

func ToBlueDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("blue-dark-alpha-%d", scale))
}

func ToBronze(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("bronze-%d", scale))
}

func ToBronzeAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("bronze-alpha-%d", scale))
}

func ToBronzeDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("bronze-dark-%d", scale))
}

func ToBronzeDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("bronze-dark-alpha-%d", scale))
}

func ToBrown(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("brown-%d", scale))
}

func ToBrownAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("brown-alpha-%d", scale))
}

func ToBrownDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("brown-dark-%d", scale))
}

func ToBrownDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("brown-dark-alpha-%d", scale))
}

func ToCrimson(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("crimson-%d", scale))
}

func ToCrimsonAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("crimson-alpha-%d", scale))
}

func ToCrimsonDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("crimson-dark-%d", scale))
}

func ToCrimsonDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("crimson-dark-alpha-%d", scale))
}

func ToCyan(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("cyan-%d", scale))
}

func ToCyanAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("cyan-alpha-%d", scale))
}

func ToCyanDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("cyan-dark-%d", scale))
}

func ToCyanDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("cyan-dark-alpha-%d", scale))
}

func ToGold(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("gold-%d", scale))
}

func ToGoldAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("gold-alpha-%d", scale))
}

func ToGoldDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("gold-dark-%d", scale))
}

func ToGoldDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("gold-dark-alpha-%d", scale))
}

func ToGrass(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("grass-%d", scale))
}

func ToGrassAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("grass-alpha-%d", scale))
}

func ToGrassDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("grass-dark-%d", scale))
}

func ToGrassDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("grass-dark-alpha-%d", scale))
}

func ToGray(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("gray-%d", scale))
}

func ToGrayAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("gray-alpha-%d", scale))
}

func ToGrayDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("gray-dark-%d", scale))
}

func ToGrayDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("gray-dark-alpha-%d", scale))
}

func ToGreen(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("green-%d", scale))
}

func ToGreenAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("green-alpha-%d", scale))
}

func ToGreenDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("green-dark-%d", scale))
}

func ToGreenDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("green-dark-alpha-%d", scale))
}

func ToIndigo(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("indigo-%d", scale))
}

func ToIndigoAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("indigo-alpha-%d", scale))
}

func ToIndigoDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("indigo-dark-%d", scale))
}

func ToIndigoDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("indigo-dark-alpha-%d", scale))
}

func ToIris(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("iris-%d", scale))
}

func ToIrisAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("iris-alpha-%d", scale))
}

func ToIrisDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("iris-dark-%d", scale))
}

func ToIrisDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("iris-dark-alpha-%d", scale))
}

func ToJade(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("jade-%d", scale))
}

func ToJadeAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("jade-alpha-%d", scale))
}

func ToJadeDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("jade-dark-%d", scale))
}

func ToJadeDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("jade-dark-alpha-%d", scale))
}

func ToLime(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("lime-%d", scale))
}

func ToLimeAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("lime-alpha-%d", scale))
}

func ToLimeDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("lime-dark-%d", scale))
}

func ToLimeDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("lime-dark-alpha-%d", scale))
}

func ToMauve(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("mauve-%d", scale))
}

func ToMauveAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("mauve-alpha-%d", scale))
}

func ToMauveDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("mauve-dark-%d", scale))
}

func ToMauveDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("mauve-dark-alpha-%d", scale))
}

func ToMint(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("mint-%d", scale))
}

func ToMintAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("mint-alpha-%d", scale))
}

func ToMintDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("mint-dark-%d", scale))
}

func ToMintDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("mint-dark-alpha-%d", scale))
}

func ToOlive(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("olive-%d", scale))
}

func ToOliveAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("olive-alpha-%d", scale))
}

func ToOliveDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("olive-dark-%d", scale))
}

func ToOliveDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("olive-dark-alpha-%d", scale))
}

func ToOrange(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("orange-%d", scale))
}

func ToOrangeAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("orange-alpha-%d", scale))
}

func ToOrangeDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("orange-dark-%d", scale))
}

func ToOrangeDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("orange-dark-alpha-%d", scale))
}

func ToPink(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("pink-%d", scale))
}

func ToPinkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("pink-alpha-%d", scale))
}

func ToPinkDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("pink-dark-%d", scale))
}

func ToPinkDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("pink-dark-alpha-%d", scale))
}

func ToPlum(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("plum-%d", scale))
}

func ToPlumAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("plum-alpha-%d", scale))
}

func ToPlumDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("plum-dark-%d", scale))
}

func ToPlumDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("plum-dark-alpha-%d", scale))
}

func ToPurple(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("purple-%d", scale))
}

func ToPurpleAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("purple-alpha-%d", scale))
}

func ToPurpleDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("purple-dark-%d", scale))
}

func ToPurpleDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("purple-dark-alpha-%d", scale))
}

func ToRed(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("red-%d", scale))
}

func ToRedAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("red-alpha-%d", scale))
}

func ToRedDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("red-dark-%d", scale))
}

func ToRedDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("red-dark-alpha-%d", scale))
}

func ToRuby(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("ruby-%d", scale))
}

func ToRubyAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("ruby-alpha-%d", scale))
}

func ToRubyDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("ruby-dark-%d", scale))
}

func ToRubyDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("ruby-dark-alpha-%d", scale))
}

func ToSage(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sage-%d", scale))
}

func ToSageAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sage-alpha-%d", scale))
}

func ToSageDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sage-dark-%d", scale))
}

func ToSageDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sage-dark-alpha-%d", scale))
}

func ToSand(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sand-%d", scale))
}

func ToSandAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sand-alpha-%d", scale))
}

func ToSandDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sand-dark-%d", scale))
}

func ToSandDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sand-dark-alpha-%d", scale))
}

func ToSky(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sky-%d", scale))
}

func ToSkyAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sky-alpha-%d", scale))
}

func ToSkyDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sky-dark-%d", scale))
}

func ToSkyDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("sky-dark-alpha-%d", scale))
}

func ToSlate(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("slate-%d", scale))
}

func ToSlateAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("slate-alpha-%d", scale))
}

func ToSlateDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("slate-dark-%d", scale))
}

func ToSlateDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("slate-dark-alpha-%d", scale))
}

func ToTeal(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("teal-%d", scale))
}

func ToTealAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("teal-alpha-%d", scale))
}

func ToTealDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("teal-dark-%d", scale))
}

func ToTealDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("teal-dark-alpha-%d", scale))
}

func ToTomato(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("tomato-%d", scale))
}

func ToTomatoAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("tomato-alpha-%d", scale))
}

func ToTomatoDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("tomato-dark-%d", scale))
}

func ToTomatoDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("tomato-dark-alpha-%d", scale))
}

func ToViolet(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("violet-%d", scale))
}

func ToVioletAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("violet-alpha-%d", scale))
}

func ToVioletDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("violet-dark-%d", scale))
}

func ToVioletDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("violet-dark-alpha-%d", scale))
}

func ToWhiteAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("white-alpha-%d", scale))
}

func ToYellow(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("yellow-%d", scale))
}

func ToYellowAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("yellow-alpha-%d", scale))
}

func ToYellowDark(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("yellow-dark-%d", scale))
}

func ToYellowDarkAlpha(scale int) ApplyProp {
	return toColorStop.setThemeColor(fmt.Sprintf("yellow-dark-alpha-%d", scale))
}
