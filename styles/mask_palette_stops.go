package styles

// The mask gradient utilities with a colour stop that is a step of a colour
// scale, as Tailwind CSS writes mask-linear-from-blue-500:
// MaskLinearFromBlue(500). A mask reads only how opaque a colour is, so
// every solid step masks like black; the alpha forms, BlueAlpha and the
// others, are the ones whose steps make a different mask. The dark forms
// mask like their light ones and are left out.

// MaskLinearFrom with a step of a colour scale (mask-linear-from-<color>).
func MaskLinearFromGray(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "gray", scale) }
func MaskLinearFromMauve(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "mauve", scale) }
func MaskLinearFromSlate(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "slate", scale) }
func MaskLinearFromSage(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "sage", scale) }
func MaskLinearFromOlive(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "olive", scale) }
func MaskLinearFromSand(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "sand", scale) }
func MaskLinearFromTomato(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "tomato", scale)
}
func MaskLinearFromRed(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "red", scale) }
func MaskLinearFromRuby(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "ruby", scale) }
func MaskLinearFromCrimson(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "crimson", scale)
}
func MaskLinearFromPink(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "pink", scale) }
func MaskLinearFromPlum(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "plum", scale) }
func MaskLinearFromPurple(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "purple", scale)
}
func MaskLinearFromViolet(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "violet", scale)
}
func MaskLinearFromIris(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "iris", scale) }
func MaskLinearFromIndigo(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "indigo", scale)
}
func MaskLinearFromBlue(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "blue", scale) }
func MaskLinearFromCyan(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "cyan", scale) }
func MaskLinearFromTeal(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "teal", scale) }
func MaskLinearFromJade(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "jade", scale) }
func MaskLinearFromGreen(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "green", scale) }
func MaskLinearFromGrass(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "grass", scale) }
func MaskLinearFromBronze(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "bronze", scale)
}
func MaskLinearFromGold(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "gold", scale) }
func MaskLinearFromBrown(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "brown", scale) }
func MaskLinearFromOrange(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "orange", scale)
}
func MaskLinearFromAmber(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "amber", scale) }
func MaskLinearFromYellow(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "yellow", scale)
}
func MaskLinearFromLime(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "lime", scale) }
func MaskLinearFromMint(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "mint", scale) }
func MaskLinearFromSky(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "sky", scale) }
func MaskLinearFromEmerald(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "emerald", scale)
}
func MaskLinearFromFuchsia(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "fuchsia", scale)
}
func MaskLinearFromRose(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "rose", scale) }
func MaskLinearFromZinc(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "zinc", scale) }
func MaskLinearFromNeutral(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "neutral", scale)
}
func MaskLinearFromStone(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "stone", scale) }
func MaskLinearFromMist(scale int) ApplyProp  { return maskPaletteStop(MaskLinearFrom, "mist", scale) }
func MaskLinearFromTaupe(scale int) ApplyProp { return maskPaletteStop(MaskLinearFrom, "taupe", scale) }
func MaskLinearFromGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "gray-alpha", scale)
}
func MaskLinearFromMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "mauve-alpha", scale)
}
func MaskLinearFromSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "slate-alpha", scale)
}
func MaskLinearFromSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "sage-alpha", scale)
}
func MaskLinearFromOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "olive-alpha", scale)
}
func MaskLinearFromSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "sand-alpha", scale)
}
func MaskLinearFromTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "tomato-alpha", scale)
}
func MaskLinearFromRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "red-alpha", scale)
}
func MaskLinearFromRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "ruby-alpha", scale)
}
func MaskLinearFromCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "crimson-alpha", scale)
}
func MaskLinearFromPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "pink-alpha", scale)
}
func MaskLinearFromPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "plum-alpha", scale)
}
func MaskLinearFromPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "purple-alpha", scale)
}
func MaskLinearFromVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "violet-alpha", scale)
}
func MaskLinearFromIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "iris-alpha", scale)
}
func MaskLinearFromIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "indigo-alpha", scale)
}
func MaskLinearFromBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "blue-alpha", scale)
}
func MaskLinearFromCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "cyan-alpha", scale)
}
func MaskLinearFromTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "teal-alpha", scale)
}
func MaskLinearFromJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "jade-alpha", scale)
}
func MaskLinearFromGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "green-alpha", scale)
}
func MaskLinearFromGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "grass-alpha", scale)
}
func MaskLinearFromBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "bronze-alpha", scale)
}
func MaskLinearFromGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "gold-alpha", scale)
}
func MaskLinearFromBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "brown-alpha", scale)
}
func MaskLinearFromOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "orange-alpha", scale)
}
func MaskLinearFromAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "amber-alpha", scale)
}
func MaskLinearFromYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "yellow-alpha", scale)
}
func MaskLinearFromLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "lime-alpha", scale)
}
func MaskLinearFromMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "mint-alpha", scale)
}
func MaskLinearFromSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "sky-alpha", scale)
}
func MaskLinearFromBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "black-alpha", scale)
}
func MaskLinearFromWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearFrom, "white-alpha", scale)
}

// MaskLinearTo with a step of a colour scale (mask-linear-to-<color>).
func MaskLinearToGray(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "gray", scale) }
func MaskLinearToMauve(scale int) ApplyProp   { return maskPaletteStop(MaskLinearTo, "mauve", scale) }
func MaskLinearToSlate(scale int) ApplyProp   { return maskPaletteStop(MaskLinearTo, "slate", scale) }
func MaskLinearToSage(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "sage", scale) }
func MaskLinearToOlive(scale int) ApplyProp   { return maskPaletteStop(MaskLinearTo, "olive", scale) }
func MaskLinearToSand(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "sand", scale) }
func MaskLinearToTomato(scale int) ApplyProp  { return maskPaletteStop(MaskLinearTo, "tomato", scale) }
func MaskLinearToRed(scale int) ApplyProp     { return maskPaletteStop(MaskLinearTo, "red", scale) }
func MaskLinearToRuby(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "ruby", scale) }
func MaskLinearToCrimson(scale int) ApplyProp { return maskPaletteStop(MaskLinearTo, "crimson", scale) }
func MaskLinearToPink(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "pink", scale) }
func MaskLinearToPlum(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "plum", scale) }
func MaskLinearToPurple(scale int) ApplyProp  { return maskPaletteStop(MaskLinearTo, "purple", scale) }
func MaskLinearToViolet(scale int) ApplyProp  { return maskPaletteStop(MaskLinearTo, "violet", scale) }
func MaskLinearToIris(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "iris", scale) }
func MaskLinearToIndigo(scale int) ApplyProp  { return maskPaletteStop(MaskLinearTo, "indigo", scale) }
func MaskLinearToBlue(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "blue", scale) }
func MaskLinearToCyan(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "cyan", scale) }
func MaskLinearToTeal(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "teal", scale) }
func MaskLinearToJade(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "jade", scale) }
func MaskLinearToGreen(scale int) ApplyProp   { return maskPaletteStop(MaskLinearTo, "green", scale) }
func MaskLinearToGrass(scale int) ApplyProp   { return maskPaletteStop(MaskLinearTo, "grass", scale) }
func MaskLinearToBronze(scale int) ApplyProp  { return maskPaletteStop(MaskLinearTo, "bronze", scale) }
func MaskLinearToGold(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "gold", scale) }
func MaskLinearToBrown(scale int) ApplyProp   { return maskPaletteStop(MaskLinearTo, "brown", scale) }
func MaskLinearToOrange(scale int) ApplyProp  { return maskPaletteStop(MaskLinearTo, "orange", scale) }
func MaskLinearToAmber(scale int) ApplyProp   { return maskPaletteStop(MaskLinearTo, "amber", scale) }
func MaskLinearToYellow(scale int) ApplyProp  { return maskPaletteStop(MaskLinearTo, "yellow", scale) }
func MaskLinearToLime(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "lime", scale) }
func MaskLinearToMint(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "mint", scale) }
func MaskLinearToSky(scale int) ApplyProp     { return maskPaletteStop(MaskLinearTo, "sky", scale) }
func MaskLinearToEmerald(scale int) ApplyProp { return maskPaletteStop(MaskLinearTo, "emerald", scale) }
func MaskLinearToFuchsia(scale int) ApplyProp { return maskPaletteStop(MaskLinearTo, "fuchsia", scale) }
func MaskLinearToRose(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "rose", scale) }
func MaskLinearToZinc(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "zinc", scale) }
func MaskLinearToNeutral(scale int) ApplyProp { return maskPaletteStop(MaskLinearTo, "neutral", scale) }
func MaskLinearToStone(scale int) ApplyProp   { return maskPaletteStop(MaskLinearTo, "stone", scale) }
func MaskLinearToMist(scale int) ApplyProp    { return maskPaletteStop(MaskLinearTo, "mist", scale) }
func MaskLinearToTaupe(scale int) ApplyProp   { return maskPaletteStop(MaskLinearTo, "taupe", scale) }
func MaskLinearToGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "gray-alpha", scale)
}
func MaskLinearToMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "mauve-alpha", scale)
}
func MaskLinearToSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "slate-alpha", scale)
}
func MaskLinearToSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "sage-alpha", scale)
}
func MaskLinearToOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "olive-alpha", scale)
}
func MaskLinearToSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "sand-alpha", scale)
}
func MaskLinearToTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "tomato-alpha", scale)
}
func MaskLinearToRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "red-alpha", scale)
}
func MaskLinearToRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "ruby-alpha", scale)
}
func MaskLinearToCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "crimson-alpha", scale)
}
func MaskLinearToPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "pink-alpha", scale)
}
func MaskLinearToPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "plum-alpha", scale)
}
func MaskLinearToPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "purple-alpha", scale)
}
func MaskLinearToVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "violet-alpha", scale)
}
func MaskLinearToIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "iris-alpha", scale)
}
func MaskLinearToIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "indigo-alpha", scale)
}
func MaskLinearToBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "blue-alpha", scale)
}
func MaskLinearToCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "cyan-alpha", scale)
}
func MaskLinearToTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "teal-alpha", scale)
}
func MaskLinearToJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "jade-alpha", scale)
}
func MaskLinearToGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "green-alpha", scale)
}
func MaskLinearToGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "grass-alpha", scale)
}
func MaskLinearToBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "bronze-alpha", scale)
}
func MaskLinearToGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "gold-alpha", scale)
}
func MaskLinearToBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "brown-alpha", scale)
}
func MaskLinearToOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "orange-alpha", scale)
}
func MaskLinearToAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "amber-alpha", scale)
}
func MaskLinearToYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "yellow-alpha", scale)
}
func MaskLinearToLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "lime-alpha", scale)
}
func MaskLinearToMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "mint-alpha", scale)
}
func MaskLinearToSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "sky-alpha", scale)
}
func MaskLinearToBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "black-alpha", scale)
}
func MaskLinearToWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLinearTo, "white-alpha", scale)
}

// MaskTopFrom with a step of a colour scale (mask-t-from-<color>).
func MaskTopFromGray(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "gray", scale) }
func MaskTopFromMauve(scale int) ApplyProp   { return maskPaletteStop(MaskTopFrom, "mauve", scale) }
func MaskTopFromSlate(scale int) ApplyProp   { return maskPaletteStop(MaskTopFrom, "slate", scale) }
func MaskTopFromSage(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "sage", scale) }
func MaskTopFromOlive(scale int) ApplyProp   { return maskPaletteStop(MaskTopFrom, "olive", scale) }
func MaskTopFromSand(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "sand", scale) }
func MaskTopFromTomato(scale int) ApplyProp  { return maskPaletteStop(MaskTopFrom, "tomato", scale) }
func MaskTopFromRed(scale int) ApplyProp     { return maskPaletteStop(MaskTopFrom, "red", scale) }
func MaskTopFromRuby(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "ruby", scale) }
func MaskTopFromCrimson(scale int) ApplyProp { return maskPaletteStop(MaskTopFrom, "crimson", scale) }
func MaskTopFromPink(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "pink", scale) }
func MaskTopFromPlum(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "plum", scale) }
func MaskTopFromPurple(scale int) ApplyProp  { return maskPaletteStop(MaskTopFrom, "purple", scale) }
func MaskTopFromViolet(scale int) ApplyProp  { return maskPaletteStop(MaskTopFrom, "violet", scale) }
func MaskTopFromIris(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "iris", scale) }
func MaskTopFromIndigo(scale int) ApplyProp  { return maskPaletteStop(MaskTopFrom, "indigo", scale) }
func MaskTopFromBlue(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "blue", scale) }
func MaskTopFromCyan(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "cyan", scale) }
func MaskTopFromTeal(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "teal", scale) }
func MaskTopFromJade(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "jade", scale) }
func MaskTopFromGreen(scale int) ApplyProp   { return maskPaletteStop(MaskTopFrom, "green", scale) }
func MaskTopFromGrass(scale int) ApplyProp   { return maskPaletteStop(MaskTopFrom, "grass", scale) }
func MaskTopFromBronze(scale int) ApplyProp  { return maskPaletteStop(MaskTopFrom, "bronze", scale) }
func MaskTopFromGold(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "gold", scale) }
func MaskTopFromBrown(scale int) ApplyProp   { return maskPaletteStop(MaskTopFrom, "brown", scale) }
func MaskTopFromOrange(scale int) ApplyProp  { return maskPaletteStop(MaskTopFrom, "orange", scale) }
func MaskTopFromAmber(scale int) ApplyProp   { return maskPaletteStop(MaskTopFrom, "amber", scale) }
func MaskTopFromYellow(scale int) ApplyProp  { return maskPaletteStop(MaskTopFrom, "yellow", scale) }
func MaskTopFromLime(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "lime", scale) }
func MaskTopFromMint(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "mint", scale) }
func MaskTopFromSky(scale int) ApplyProp     { return maskPaletteStop(MaskTopFrom, "sky", scale) }
func MaskTopFromEmerald(scale int) ApplyProp { return maskPaletteStop(MaskTopFrom, "emerald", scale) }
func MaskTopFromFuchsia(scale int) ApplyProp { return maskPaletteStop(MaskTopFrom, "fuchsia", scale) }
func MaskTopFromRose(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "rose", scale) }
func MaskTopFromZinc(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "zinc", scale) }
func MaskTopFromNeutral(scale int) ApplyProp { return maskPaletteStop(MaskTopFrom, "neutral", scale) }
func MaskTopFromStone(scale int) ApplyProp   { return maskPaletteStop(MaskTopFrom, "stone", scale) }
func MaskTopFromMist(scale int) ApplyProp    { return maskPaletteStop(MaskTopFrom, "mist", scale) }
func MaskTopFromTaupe(scale int) ApplyProp   { return maskPaletteStop(MaskTopFrom, "taupe", scale) }
func MaskTopFromGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "gray-alpha", scale)
}
func MaskTopFromMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "mauve-alpha", scale)
}
func MaskTopFromSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "slate-alpha", scale)
}
func MaskTopFromSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "sage-alpha", scale)
}
func MaskTopFromOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "olive-alpha", scale)
}
func MaskTopFromSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "sand-alpha", scale)
}
func MaskTopFromTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "tomato-alpha", scale)
}
func MaskTopFromRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "red-alpha", scale)
}
func MaskTopFromRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "ruby-alpha", scale)
}
func MaskTopFromCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "crimson-alpha", scale)
}
func MaskTopFromPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "pink-alpha", scale)
}
func MaskTopFromPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "plum-alpha", scale)
}
func MaskTopFromPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "purple-alpha", scale)
}
func MaskTopFromVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "violet-alpha", scale)
}
func MaskTopFromIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "iris-alpha", scale)
}
func MaskTopFromIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "indigo-alpha", scale)
}
func MaskTopFromBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "blue-alpha", scale)
}
func MaskTopFromCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "cyan-alpha", scale)
}
func MaskTopFromTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "teal-alpha", scale)
}
func MaskTopFromJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "jade-alpha", scale)
}
func MaskTopFromGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "green-alpha", scale)
}
func MaskTopFromGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "grass-alpha", scale)
}
func MaskTopFromBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "bronze-alpha", scale)
}
func MaskTopFromGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "gold-alpha", scale)
}
func MaskTopFromBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "brown-alpha", scale)
}
func MaskTopFromOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "orange-alpha", scale)
}
func MaskTopFromAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "amber-alpha", scale)
}
func MaskTopFromYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "yellow-alpha", scale)
}
func MaskTopFromLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "lime-alpha", scale)
}
func MaskTopFromMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "mint-alpha", scale)
}
func MaskTopFromSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "sky-alpha", scale)
}
func MaskTopFromBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "black-alpha", scale)
}
func MaskTopFromWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopFrom, "white-alpha", scale)
}

// MaskTopTo with a step of a colour scale (mask-t-to-<color>).
func MaskTopToGray(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "gray", scale) }
func MaskTopToMauve(scale int) ApplyProp     { return maskPaletteStop(MaskTopTo, "mauve", scale) }
func MaskTopToSlate(scale int) ApplyProp     { return maskPaletteStop(MaskTopTo, "slate", scale) }
func MaskTopToSage(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "sage", scale) }
func MaskTopToOlive(scale int) ApplyProp     { return maskPaletteStop(MaskTopTo, "olive", scale) }
func MaskTopToSand(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "sand", scale) }
func MaskTopToTomato(scale int) ApplyProp    { return maskPaletteStop(MaskTopTo, "tomato", scale) }
func MaskTopToRed(scale int) ApplyProp       { return maskPaletteStop(MaskTopTo, "red", scale) }
func MaskTopToRuby(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "ruby", scale) }
func MaskTopToCrimson(scale int) ApplyProp   { return maskPaletteStop(MaskTopTo, "crimson", scale) }
func MaskTopToPink(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "pink", scale) }
func MaskTopToPlum(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "plum", scale) }
func MaskTopToPurple(scale int) ApplyProp    { return maskPaletteStop(MaskTopTo, "purple", scale) }
func MaskTopToViolet(scale int) ApplyProp    { return maskPaletteStop(MaskTopTo, "violet", scale) }
func MaskTopToIris(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "iris", scale) }
func MaskTopToIndigo(scale int) ApplyProp    { return maskPaletteStop(MaskTopTo, "indigo", scale) }
func MaskTopToBlue(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "blue", scale) }
func MaskTopToCyan(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "cyan", scale) }
func MaskTopToTeal(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "teal", scale) }
func MaskTopToJade(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "jade", scale) }
func MaskTopToGreen(scale int) ApplyProp     { return maskPaletteStop(MaskTopTo, "green", scale) }
func MaskTopToGrass(scale int) ApplyProp     { return maskPaletteStop(MaskTopTo, "grass", scale) }
func MaskTopToBronze(scale int) ApplyProp    { return maskPaletteStop(MaskTopTo, "bronze", scale) }
func MaskTopToGold(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "gold", scale) }
func MaskTopToBrown(scale int) ApplyProp     { return maskPaletteStop(MaskTopTo, "brown", scale) }
func MaskTopToOrange(scale int) ApplyProp    { return maskPaletteStop(MaskTopTo, "orange", scale) }
func MaskTopToAmber(scale int) ApplyProp     { return maskPaletteStop(MaskTopTo, "amber", scale) }
func MaskTopToYellow(scale int) ApplyProp    { return maskPaletteStop(MaskTopTo, "yellow", scale) }
func MaskTopToLime(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "lime", scale) }
func MaskTopToMint(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "mint", scale) }
func MaskTopToSky(scale int) ApplyProp       { return maskPaletteStop(MaskTopTo, "sky", scale) }
func MaskTopToEmerald(scale int) ApplyProp   { return maskPaletteStop(MaskTopTo, "emerald", scale) }
func MaskTopToFuchsia(scale int) ApplyProp   { return maskPaletteStop(MaskTopTo, "fuchsia", scale) }
func MaskTopToRose(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "rose", scale) }
func MaskTopToZinc(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "zinc", scale) }
func MaskTopToNeutral(scale int) ApplyProp   { return maskPaletteStop(MaskTopTo, "neutral", scale) }
func MaskTopToStone(scale int) ApplyProp     { return maskPaletteStop(MaskTopTo, "stone", scale) }
func MaskTopToMist(scale int) ApplyProp      { return maskPaletteStop(MaskTopTo, "mist", scale) }
func MaskTopToTaupe(scale int) ApplyProp     { return maskPaletteStop(MaskTopTo, "taupe", scale) }
func MaskTopToGrayAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "gray-alpha", scale) }
func MaskTopToMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "mauve-alpha", scale)
}
func MaskTopToSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "slate-alpha", scale)
}
func MaskTopToSageAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "sage-alpha", scale) }
func MaskTopToOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "olive-alpha", scale)
}
func MaskTopToSandAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "sand-alpha", scale) }
func MaskTopToTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "tomato-alpha", scale)
}
func MaskTopToRedAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskTopTo, "red-alpha", scale) }
func MaskTopToRubyAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "ruby-alpha", scale) }
func MaskTopToCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "crimson-alpha", scale)
}
func MaskTopToPinkAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "pink-alpha", scale) }
func MaskTopToPlumAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "plum-alpha", scale) }
func MaskTopToPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "purple-alpha", scale)
}
func MaskTopToVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "violet-alpha", scale)
}
func MaskTopToIrisAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "iris-alpha", scale) }
func MaskTopToIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "indigo-alpha", scale)
}
func MaskTopToBlueAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "blue-alpha", scale) }
func MaskTopToCyanAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "cyan-alpha", scale) }
func MaskTopToTealAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "teal-alpha", scale) }
func MaskTopToJadeAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "jade-alpha", scale) }
func MaskTopToGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "green-alpha", scale)
}
func MaskTopToGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "grass-alpha", scale)
}
func MaskTopToBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "bronze-alpha", scale)
}
func MaskTopToGoldAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "gold-alpha", scale) }
func MaskTopToBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "brown-alpha", scale)
}
func MaskTopToOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "orange-alpha", scale)
}
func MaskTopToAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "amber-alpha", scale)
}
func MaskTopToYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "yellow-alpha", scale)
}
func MaskTopToLimeAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "lime-alpha", scale) }
func MaskTopToMintAlpha(scale int) ApplyProp { return maskPaletteStop(MaskTopTo, "mint-alpha", scale) }
func MaskTopToSkyAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskTopTo, "sky-alpha", scale) }
func MaskTopToBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "black-alpha", scale)
}
func MaskTopToWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskTopTo, "white-alpha", scale)
}

// MaskRightFrom with a step of a colour scale (mask-r-from-<color>).
func MaskRightFromGray(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "gray", scale) }
func MaskRightFromMauve(scale int) ApplyProp  { return maskPaletteStop(MaskRightFrom, "mauve", scale) }
func MaskRightFromSlate(scale int) ApplyProp  { return maskPaletteStop(MaskRightFrom, "slate", scale) }
func MaskRightFromSage(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "sage", scale) }
func MaskRightFromOlive(scale int) ApplyProp  { return maskPaletteStop(MaskRightFrom, "olive", scale) }
func MaskRightFromSand(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "sand", scale) }
func MaskRightFromTomato(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "tomato", scale) }
func MaskRightFromRed(scale int) ApplyProp    { return maskPaletteStop(MaskRightFrom, "red", scale) }
func MaskRightFromRuby(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "ruby", scale) }
func MaskRightFromCrimson(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "crimson", scale)
}
func MaskRightFromPink(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "pink", scale) }
func MaskRightFromPlum(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "plum", scale) }
func MaskRightFromPurple(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "purple", scale) }
func MaskRightFromViolet(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "violet", scale) }
func MaskRightFromIris(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "iris", scale) }
func MaskRightFromIndigo(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "indigo", scale) }
func MaskRightFromBlue(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "blue", scale) }
func MaskRightFromCyan(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "cyan", scale) }
func MaskRightFromTeal(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "teal", scale) }
func MaskRightFromJade(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "jade", scale) }
func MaskRightFromGreen(scale int) ApplyProp  { return maskPaletteStop(MaskRightFrom, "green", scale) }
func MaskRightFromGrass(scale int) ApplyProp  { return maskPaletteStop(MaskRightFrom, "grass", scale) }
func MaskRightFromBronze(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "bronze", scale) }
func MaskRightFromGold(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "gold", scale) }
func MaskRightFromBrown(scale int) ApplyProp  { return maskPaletteStop(MaskRightFrom, "brown", scale) }
func MaskRightFromOrange(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "orange", scale) }
func MaskRightFromAmber(scale int) ApplyProp  { return maskPaletteStop(MaskRightFrom, "amber", scale) }
func MaskRightFromYellow(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "yellow", scale) }
func MaskRightFromLime(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "lime", scale) }
func MaskRightFromMint(scale int) ApplyProp   { return maskPaletteStop(MaskRightFrom, "mint", scale) }
func MaskRightFromSky(scale int) ApplyProp    { return maskPaletteStop(MaskRightFrom, "sky", scale) }
func MaskRightFromEmerald(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "emerald", scale)
}
func MaskRightFromFuchsia(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "fuchsia", scale)
}
func MaskRightFromRose(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "rose", scale) }
func MaskRightFromZinc(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "zinc", scale) }
func MaskRightFromNeutral(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "neutral", scale)
}
func MaskRightFromStone(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "stone", scale) }
func MaskRightFromMist(scale int) ApplyProp  { return maskPaletteStop(MaskRightFrom, "mist", scale) }
func MaskRightFromTaupe(scale int) ApplyProp { return maskPaletteStop(MaskRightFrom, "taupe", scale) }
func MaskRightFromGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "gray-alpha", scale)
}
func MaskRightFromMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "mauve-alpha", scale)
}
func MaskRightFromSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "slate-alpha", scale)
}
func MaskRightFromSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "sage-alpha", scale)
}
func MaskRightFromOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "olive-alpha", scale)
}
func MaskRightFromSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "sand-alpha", scale)
}
func MaskRightFromTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "tomato-alpha", scale)
}
func MaskRightFromRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "red-alpha", scale)
}
func MaskRightFromRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "ruby-alpha", scale)
}
func MaskRightFromCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "crimson-alpha", scale)
}
func MaskRightFromPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "pink-alpha", scale)
}
func MaskRightFromPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "plum-alpha", scale)
}
func MaskRightFromPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "purple-alpha", scale)
}
func MaskRightFromVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "violet-alpha", scale)
}
func MaskRightFromIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "iris-alpha", scale)
}
func MaskRightFromIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "indigo-alpha", scale)
}
func MaskRightFromBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "blue-alpha", scale)
}
func MaskRightFromCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "cyan-alpha", scale)
}
func MaskRightFromTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "teal-alpha", scale)
}
func MaskRightFromJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "jade-alpha", scale)
}
func MaskRightFromGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "green-alpha", scale)
}
func MaskRightFromGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "grass-alpha", scale)
}
func MaskRightFromBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "bronze-alpha", scale)
}
func MaskRightFromGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "gold-alpha", scale)
}
func MaskRightFromBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "brown-alpha", scale)
}
func MaskRightFromOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "orange-alpha", scale)
}
func MaskRightFromAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "amber-alpha", scale)
}
func MaskRightFromYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "yellow-alpha", scale)
}
func MaskRightFromLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "lime-alpha", scale)
}
func MaskRightFromMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "mint-alpha", scale)
}
func MaskRightFromSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "sky-alpha", scale)
}
func MaskRightFromBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "black-alpha", scale)
}
func MaskRightFromWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightFrom, "white-alpha", scale)
}

// MaskRightTo with a step of a colour scale (mask-r-to-<color>).
func MaskRightToGray(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "gray", scale) }
func MaskRightToMauve(scale int) ApplyProp   { return maskPaletteStop(MaskRightTo, "mauve", scale) }
func MaskRightToSlate(scale int) ApplyProp   { return maskPaletteStop(MaskRightTo, "slate", scale) }
func MaskRightToSage(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "sage", scale) }
func MaskRightToOlive(scale int) ApplyProp   { return maskPaletteStop(MaskRightTo, "olive", scale) }
func MaskRightToSand(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "sand", scale) }
func MaskRightToTomato(scale int) ApplyProp  { return maskPaletteStop(MaskRightTo, "tomato", scale) }
func MaskRightToRed(scale int) ApplyProp     { return maskPaletteStop(MaskRightTo, "red", scale) }
func MaskRightToRuby(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "ruby", scale) }
func MaskRightToCrimson(scale int) ApplyProp { return maskPaletteStop(MaskRightTo, "crimson", scale) }
func MaskRightToPink(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "pink", scale) }
func MaskRightToPlum(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "plum", scale) }
func MaskRightToPurple(scale int) ApplyProp  { return maskPaletteStop(MaskRightTo, "purple", scale) }
func MaskRightToViolet(scale int) ApplyProp  { return maskPaletteStop(MaskRightTo, "violet", scale) }
func MaskRightToIris(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "iris", scale) }
func MaskRightToIndigo(scale int) ApplyProp  { return maskPaletteStop(MaskRightTo, "indigo", scale) }
func MaskRightToBlue(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "blue", scale) }
func MaskRightToCyan(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "cyan", scale) }
func MaskRightToTeal(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "teal", scale) }
func MaskRightToJade(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "jade", scale) }
func MaskRightToGreen(scale int) ApplyProp   { return maskPaletteStop(MaskRightTo, "green", scale) }
func MaskRightToGrass(scale int) ApplyProp   { return maskPaletteStop(MaskRightTo, "grass", scale) }
func MaskRightToBronze(scale int) ApplyProp  { return maskPaletteStop(MaskRightTo, "bronze", scale) }
func MaskRightToGold(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "gold", scale) }
func MaskRightToBrown(scale int) ApplyProp   { return maskPaletteStop(MaskRightTo, "brown", scale) }
func MaskRightToOrange(scale int) ApplyProp  { return maskPaletteStop(MaskRightTo, "orange", scale) }
func MaskRightToAmber(scale int) ApplyProp   { return maskPaletteStop(MaskRightTo, "amber", scale) }
func MaskRightToYellow(scale int) ApplyProp  { return maskPaletteStop(MaskRightTo, "yellow", scale) }
func MaskRightToLime(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "lime", scale) }
func MaskRightToMint(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "mint", scale) }
func MaskRightToSky(scale int) ApplyProp     { return maskPaletteStop(MaskRightTo, "sky", scale) }
func MaskRightToEmerald(scale int) ApplyProp { return maskPaletteStop(MaskRightTo, "emerald", scale) }
func MaskRightToFuchsia(scale int) ApplyProp { return maskPaletteStop(MaskRightTo, "fuchsia", scale) }
func MaskRightToRose(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "rose", scale) }
func MaskRightToZinc(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "zinc", scale) }
func MaskRightToNeutral(scale int) ApplyProp { return maskPaletteStop(MaskRightTo, "neutral", scale) }
func MaskRightToStone(scale int) ApplyProp   { return maskPaletteStop(MaskRightTo, "stone", scale) }
func MaskRightToMist(scale int) ApplyProp    { return maskPaletteStop(MaskRightTo, "mist", scale) }
func MaskRightToTaupe(scale int) ApplyProp   { return maskPaletteStop(MaskRightTo, "taupe", scale) }
func MaskRightToGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "gray-alpha", scale)
}
func MaskRightToMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "mauve-alpha", scale)
}
func MaskRightToSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "slate-alpha", scale)
}
func MaskRightToSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "sage-alpha", scale)
}
func MaskRightToOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "olive-alpha", scale)
}
func MaskRightToSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "sand-alpha", scale)
}
func MaskRightToTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "tomato-alpha", scale)
}
func MaskRightToRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "red-alpha", scale)
}
func MaskRightToRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "ruby-alpha", scale)
}
func MaskRightToCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "crimson-alpha", scale)
}
func MaskRightToPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "pink-alpha", scale)
}
func MaskRightToPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "plum-alpha", scale)
}
func MaskRightToPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "purple-alpha", scale)
}
func MaskRightToVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "violet-alpha", scale)
}
func MaskRightToIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "iris-alpha", scale)
}
func MaskRightToIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "indigo-alpha", scale)
}
func MaskRightToBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "blue-alpha", scale)
}
func MaskRightToCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "cyan-alpha", scale)
}
func MaskRightToTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "teal-alpha", scale)
}
func MaskRightToJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "jade-alpha", scale)
}
func MaskRightToGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "green-alpha", scale)
}
func MaskRightToGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "grass-alpha", scale)
}
func MaskRightToBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "bronze-alpha", scale)
}
func MaskRightToGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "gold-alpha", scale)
}
func MaskRightToBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "brown-alpha", scale)
}
func MaskRightToOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "orange-alpha", scale)
}
func MaskRightToAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "amber-alpha", scale)
}
func MaskRightToYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "yellow-alpha", scale)
}
func MaskRightToLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "lime-alpha", scale)
}
func MaskRightToMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "mint-alpha", scale)
}
func MaskRightToSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "sky-alpha", scale)
}
func MaskRightToBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "black-alpha", scale)
}
func MaskRightToWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRightTo, "white-alpha", scale)
}

// MaskBottomFrom with a step of a colour scale (mask-b-from-<color>).
func MaskBottomFromGray(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "gray", scale) }
func MaskBottomFromMauve(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "mauve", scale) }
func MaskBottomFromSlate(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "slate", scale) }
func MaskBottomFromSage(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "sage", scale) }
func MaskBottomFromOlive(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "olive", scale) }
func MaskBottomFromSand(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "sand", scale) }
func MaskBottomFromTomato(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "tomato", scale)
}
func MaskBottomFromRed(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "red", scale) }
func MaskBottomFromRuby(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "ruby", scale) }
func MaskBottomFromCrimson(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "crimson", scale)
}
func MaskBottomFromPink(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "pink", scale) }
func MaskBottomFromPlum(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "plum", scale) }
func MaskBottomFromPurple(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "purple", scale)
}
func MaskBottomFromViolet(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "violet", scale)
}
func MaskBottomFromIris(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "iris", scale) }
func MaskBottomFromIndigo(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "indigo", scale)
}
func MaskBottomFromBlue(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "blue", scale) }
func MaskBottomFromCyan(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "cyan", scale) }
func MaskBottomFromTeal(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "teal", scale) }
func MaskBottomFromJade(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "jade", scale) }
func MaskBottomFromGreen(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "green", scale) }
func MaskBottomFromGrass(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "grass", scale) }
func MaskBottomFromBronze(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "bronze", scale)
}
func MaskBottomFromGold(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "gold", scale) }
func MaskBottomFromBrown(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "brown", scale) }
func MaskBottomFromOrange(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "orange", scale)
}
func MaskBottomFromAmber(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "amber", scale) }
func MaskBottomFromYellow(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "yellow", scale)
}
func MaskBottomFromLime(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "lime", scale) }
func MaskBottomFromMint(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "mint", scale) }
func MaskBottomFromSky(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "sky", scale) }
func MaskBottomFromEmerald(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "emerald", scale)
}
func MaskBottomFromFuchsia(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "fuchsia", scale)
}
func MaskBottomFromRose(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "rose", scale) }
func MaskBottomFromZinc(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "zinc", scale) }
func MaskBottomFromNeutral(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "neutral", scale)
}
func MaskBottomFromStone(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "stone", scale) }
func MaskBottomFromMist(scale int) ApplyProp  { return maskPaletteStop(MaskBottomFrom, "mist", scale) }
func MaskBottomFromTaupe(scale int) ApplyProp { return maskPaletteStop(MaskBottomFrom, "taupe", scale) }
func MaskBottomFromGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "gray-alpha", scale)
}
func MaskBottomFromMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "mauve-alpha", scale)
}
func MaskBottomFromSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "slate-alpha", scale)
}
func MaskBottomFromSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "sage-alpha", scale)
}
func MaskBottomFromOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "olive-alpha", scale)
}
func MaskBottomFromSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "sand-alpha", scale)
}
func MaskBottomFromTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "tomato-alpha", scale)
}
func MaskBottomFromRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "red-alpha", scale)
}
func MaskBottomFromRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "ruby-alpha", scale)
}
func MaskBottomFromCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "crimson-alpha", scale)
}
func MaskBottomFromPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "pink-alpha", scale)
}
func MaskBottomFromPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "plum-alpha", scale)
}
func MaskBottomFromPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "purple-alpha", scale)
}
func MaskBottomFromVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "violet-alpha", scale)
}
func MaskBottomFromIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "iris-alpha", scale)
}
func MaskBottomFromIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "indigo-alpha", scale)
}
func MaskBottomFromBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "blue-alpha", scale)
}
func MaskBottomFromCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "cyan-alpha", scale)
}
func MaskBottomFromTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "teal-alpha", scale)
}
func MaskBottomFromJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "jade-alpha", scale)
}
func MaskBottomFromGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "green-alpha", scale)
}
func MaskBottomFromGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "grass-alpha", scale)
}
func MaskBottomFromBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "bronze-alpha", scale)
}
func MaskBottomFromGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "gold-alpha", scale)
}
func MaskBottomFromBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "brown-alpha", scale)
}
func MaskBottomFromOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "orange-alpha", scale)
}
func MaskBottomFromAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "amber-alpha", scale)
}
func MaskBottomFromYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "yellow-alpha", scale)
}
func MaskBottomFromLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "lime-alpha", scale)
}
func MaskBottomFromMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "mint-alpha", scale)
}
func MaskBottomFromSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "sky-alpha", scale)
}
func MaskBottomFromBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "black-alpha", scale)
}
func MaskBottomFromWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomFrom, "white-alpha", scale)
}

// MaskBottomTo with a step of a colour scale (mask-b-to-<color>).
func MaskBottomToGray(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "gray", scale) }
func MaskBottomToMauve(scale int) ApplyProp   { return maskPaletteStop(MaskBottomTo, "mauve", scale) }
func MaskBottomToSlate(scale int) ApplyProp   { return maskPaletteStop(MaskBottomTo, "slate", scale) }
func MaskBottomToSage(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "sage", scale) }
func MaskBottomToOlive(scale int) ApplyProp   { return maskPaletteStop(MaskBottomTo, "olive", scale) }
func MaskBottomToSand(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "sand", scale) }
func MaskBottomToTomato(scale int) ApplyProp  { return maskPaletteStop(MaskBottomTo, "tomato", scale) }
func MaskBottomToRed(scale int) ApplyProp     { return maskPaletteStop(MaskBottomTo, "red", scale) }
func MaskBottomToRuby(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "ruby", scale) }
func MaskBottomToCrimson(scale int) ApplyProp { return maskPaletteStop(MaskBottomTo, "crimson", scale) }
func MaskBottomToPink(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "pink", scale) }
func MaskBottomToPlum(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "plum", scale) }
func MaskBottomToPurple(scale int) ApplyProp  { return maskPaletteStop(MaskBottomTo, "purple", scale) }
func MaskBottomToViolet(scale int) ApplyProp  { return maskPaletteStop(MaskBottomTo, "violet", scale) }
func MaskBottomToIris(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "iris", scale) }
func MaskBottomToIndigo(scale int) ApplyProp  { return maskPaletteStop(MaskBottomTo, "indigo", scale) }
func MaskBottomToBlue(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "blue", scale) }
func MaskBottomToCyan(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "cyan", scale) }
func MaskBottomToTeal(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "teal", scale) }
func MaskBottomToJade(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "jade", scale) }
func MaskBottomToGreen(scale int) ApplyProp   { return maskPaletteStop(MaskBottomTo, "green", scale) }
func MaskBottomToGrass(scale int) ApplyProp   { return maskPaletteStop(MaskBottomTo, "grass", scale) }
func MaskBottomToBronze(scale int) ApplyProp  { return maskPaletteStop(MaskBottomTo, "bronze", scale) }
func MaskBottomToGold(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "gold", scale) }
func MaskBottomToBrown(scale int) ApplyProp   { return maskPaletteStop(MaskBottomTo, "brown", scale) }
func MaskBottomToOrange(scale int) ApplyProp  { return maskPaletteStop(MaskBottomTo, "orange", scale) }
func MaskBottomToAmber(scale int) ApplyProp   { return maskPaletteStop(MaskBottomTo, "amber", scale) }
func MaskBottomToYellow(scale int) ApplyProp  { return maskPaletteStop(MaskBottomTo, "yellow", scale) }
func MaskBottomToLime(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "lime", scale) }
func MaskBottomToMint(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "mint", scale) }
func MaskBottomToSky(scale int) ApplyProp     { return maskPaletteStop(MaskBottomTo, "sky", scale) }
func MaskBottomToEmerald(scale int) ApplyProp { return maskPaletteStop(MaskBottomTo, "emerald", scale) }
func MaskBottomToFuchsia(scale int) ApplyProp { return maskPaletteStop(MaskBottomTo, "fuchsia", scale) }
func MaskBottomToRose(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "rose", scale) }
func MaskBottomToZinc(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "zinc", scale) }
func MaskBottomToNeutral(scale int) ApplyProp { return maskPaletteStop(MaskBottomTo, "neutral", scale) }
func MaskBottomToStone(scale int) ApplyProp   { return maskPaletteStop(MaskBottomTo, "stone", scale) }
func MaskBottomToMist(scale int) ApplyProp    { return maskPaletteStop(MaskBottomTo, "mist", scale) }
func MaskBottomToTaupe(scale int) ApplyProp   { return maskPaletteStop(MaskBottomTo, "taupe", scale) }
func MaskBottomToGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "gray-alpha", scale)
}
func MaskBottomToMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "mauve-alpha", scale)
}
func MaskBottomToSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "slate-alpha", scale)
}
func MaskBottomToSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "sage-alpha", scale)
}
func MaskBottomToOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "olive-alpha", scale)
}
func MaskBottomToSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "sand-alpha", scale)
}
func MaskBottomToTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "tomato-alpha", scale)
}
func MaskBottomToRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "red-alpha", scale)
}
func MaskBottomToRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "ruby-alpha", scale)
}
func MaskBottomToCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "crimson-alpha", scale)
}
func MaskBottomToPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "pink-alpha", scale)
}
func MaskBottomToPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "plum-alpha", scale)
}
func MaskBottomToPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "purple-alpha", scale)
}
func MaskBottomToVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "violet-alpha", scale)
}
func MaskBottomToIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "iris-alpha", scale)
}
func MaskBottomToIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "indigo-alpha", scale)
}
func MaskBottomToBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "blue-alpha", scale)
}
func MaskBottomToCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "cyan-alpha", scale)
}
func MaskBottomToTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "teal-alpha", scale)
}
func MaskBottomToJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "jade-alpha", scale)
}
func MaskBottomToGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "green-alpha", scale)
}
func MaskBottomToGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "grass-alpha", scale)
}
func MaskBottomToBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "bronze-alpha", scale)
}
func MaskBottomToGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "gold-alpha", scale)
}
func MaskBottomToBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "brown-alpha", scale)
}
func MaskBottomToOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "orange-alpha", scale)
}
func MaskBottomToAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "amber-alpha", scale)
}
func MaskBottomToYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "yellow-alpha", scale)
}
func MaskBottomToLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "lime-alpha", scale)
}
func MaskBottomToMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "mint-alpha", scale)
}
func MaskBottomToSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "sky-alpha", scale)
}
func MaskBottomToBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "black-alpha", scale)
}
func MaskBottomToWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskBottomTo, "white-alpha", scale)
}

// MaskLeftFrom with a step of a colour scale (mask-l-from-<color>).
func MaskLeftFromGray(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "gray", scale) }
func MaskLeftFromMauve(scale int) ApplyProp   { return maskPaletteStop(MaskLeftFrom, "mauve", scale) }
func MaskLeftFromSlate(scale int) ApplyProp   { return maskPaletteStop(MaskLeftFrom, "slate", scale) }
func MaskLeftFromSage(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "sage", scale) }
func MaskLeftFromOlive(scale int) ApplyProp   { return maskPaletteStop(MaskLeftFrom, "olive", scale) }
func MaskLeftFromSand(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "sand", scale) }
func MaskLeftFromTomato(scale int) ApplyProp  { return maskPaletteStop(MaskLeftFrom, "tomato", scale) }
func MaskLeftFromRed(scale int) ApplyProp     { return maskPaletteStop(MaskLeftFrom, "red", scale) }
func MaskLeftFromRuby(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "ruby", scale) }
func MaskLeftFromCrimson(scale int) ApplyProp { return maskPaletteStop(MaskLeftFrom, "crimson", scale) }
func MaskLeftFromPink(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "pink", scale) }
func MaskLeftFromPlum(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "plum", scale) }
func MaskLeftFromPurple(scale int) ApplyProp  { return maskPaletteStop(MaskLeftFrom, "purple", scale) }
func MaskLeftFromViolet(scale int) ApplyProp  { return maskPaletteStop(MaskLeftFrom, "violet", scale) }
func MaskLeftFromIris(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "iris", scale) }
func MaskLeftFromIndigo(scale int) ApplyProp  { return maskPaletteStop(MaskLeftFrom, "indigo", scale) }
func MaskLeftFromBlue(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "blue", scale) }
func MaskLeftFromCyan(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "cyan", scale) }
func MaskLeftFromTeal(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "teal", scale) }
func MaskLeftFromJade(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "jade", scale) }
func MaskLeftFromGreen(scale int) ApplyProp   { return maskPaletteStop(MaskLeftFrom, "green", scale) }
func MaskLeftFromGrass(scale int) ApplyProp   { return maskPaletteStop(MaskLeftFrom, "grass", scale) }
func MaskLeftFromBronze(scale int) ApplyProp  { return maskPaletteStop(MaskLeftFrom, "bronze", scale) }
func MaskLeftFromGold(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "gold", scale) }
func MaskLeftFromBrown(scale int) ApplyProp   { return maskPaletteStop(MaskLeftFrom, "brown", scale) }
func MaskLeftFromOrange(scale int) ApplyProp  { return maskPaletteStop(MaskLeftFrom, "orange", scale) }
func MaskLeftFromAmber(scale int) ApplyProp   { return maskPaletteStop(MaskLeftFrom, "amber", scale) }
func MaskLeftFromYellow(scale int) ApplyProp  { return maskPaletteStop(MaskLeftFrom, "yellow", scale) }
func MaskLeftFromLime(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "lime", scale) }
func MaskLeftFromMint(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "mint", scale) }
func MaskLeftFromSky(scale int) ApplyProp     { return maskPaletteStop(MaskLeftFrom, "sky", scale) }
func MaskLeftFromEmerald(scale int) ApplyProp { return maskPaletteStop(MaskLeftFrom, "emerald", scale) }
func MaskLeftFromFuchsia(scale int) ApplyProp { return maskPaletteStop(MaskLeftFrom, "fuchsia", scale) }
func MaskLeftFromRose(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "rose", scale) }
func MaskLeftFromZinc(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "zinc", scale) }
func MaskLeftFromNeutral(scale int) ApplyProp { return maskPaletteStop(MaskLeftFrom, "neutral", scale) }
func MaskLeftFromStone(scale int) ApplyProp   { return maskPaletteStop(MaskLeftFrom, "stone", scale) }
func MaskLeftFromMist(scale int) ApplyProp    { return maskPaletteStop(MaskLeftFrom, "mist", scale) }
func MaskLeftFromTaupe(scale int) ApplyProp   { return maskPaletteStop(MaskLeftFrom, "taupe", scale) }
func MaskLeftFromGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "gray-alpha", scale)
}
func MaskLeftFromMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "mauve-alpha", scale)
}
func MaskLeftFromSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "slate-alpha", scale)
}
func MaskLeftFromSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "sage-alpha", scale)
}
func MaskLeftFromOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "olive-alpha", scale)
}
func MaskLeftFromSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "sand-alpha", scale)
}
func MaskLeftFromTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "tomato-alpha", scale)
}
func MaskLeftFromRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "red-alpha", scale)
}
func MaskLeftFromRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "ruby-alpha", scale)
}
func MaskLeftFromCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "crimson-alpha", scale)
}
func MaskLeftFromPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "pink-alpha", scale)
}
func MaskLeftFromPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "plum-alpha", scale)
}
func MaskLeftFromPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "purple-alpha", scale)
}
func MaskLeftFromVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "violet-alpha", scale)
}
func MaskLeftFromIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "iris-alpha", scale)
}
func MaskLeftFromIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "indigo-alpha", scale)
}
func MaskLeftFromBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "blue-alpha", scale)
}
func MaskLeftFromCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "cyan-alpha", scale)
}
func MaskLeftFromTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "teal-alpha", scale)
}
func MaskLeftFromJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "jade-alpha", scale)
}
func MaskLeftFromGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "green-alpha", scale)
}
func MaskLeftFromGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "grass-alpha", scale)
}
func MaskLeftFromBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "bronze-alpha", scale)
}
func MaskLeftFromGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "gold-alpha", scale)
}
func MaskLeftFromBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "brown-alpha", scale)
}
func MaskLeftFromOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "orange-alpha", scale)
}
func MaskLeftFromAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "amber-alpha", scale)
}
func MaskLeftFromYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "yellow-alpha", scale)
}
func MaskLeftFromLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "lime-alpha", scale)
}
func MaskLeftFromMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "mint-alpha", scale)
}
func MaskLeftFromSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "sky-alpha", scale)
}
func MaskLeftFromBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "black-alpha", scale)
}
func MaskLeftFromWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftFrom, "white-alpha", scale)
}

// MaskLeftTo with a step of a colour scale (mask-l-to-<color>).
func MaskLeftToGray(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "gray", scale) }
func MaskLeftToMauve(scale int) ApplyProp   { return maskPaletteStop(MaskLeftTo, "mauve", scale) }
func MaskLeftToSlate(scale int) ApplyProp   { return maskPaletteStop(MaskLeftTo, "slate", scale) }
func MaskLeftToSage(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "sage", scale) }
func MaskLeftToOlive(scale int) ApplyProp   { return maskPaletteStop(MaskLeftTo, "olive", scale) }
func MaskLeftToSand(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "sand", scale) }
func MaskLeftToTomato(scale int) ApplyProp  { return maskPaletteStop(MaskLeftTo, "tomato", scale) }
func MaskLeftToRed(scale int) ApplyProp     { return maskPaletteStop(MaskLeftTo, "red", scale) }
func MaskLeftToRuby(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "ruby", scale) }
func MaskLeftToCrimson(scale int) ApplyProp { return maskPaletteStop(MaskLeftTo, "crimson", scale) }
func MaskLeftToPink(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "pink", scale) }
func MaskLeftToPlum(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "plum", scale) }
func MaskLeftToPurple(scale int) ApplyProp  { return maskPaletteStop(MaskLeftTo, "purple", scale) }
func MaskLeftToViolet(scale int) ApplyProp  { return maskPaletteStop(MaskLeftTo, "violet", scale) }
func MaskLeftToIris(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "iris", scale) }
func MaskLeftToIndigo(scale int) ApplyProp  { return maskPaletteStop(MaskLeftTo, "indigo", scale) }
func MaskLeftToBlue(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "blue", scale) }
func MaskLeftToCyan(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "cyan", scale) }
func MaskLeftToTeal(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "teal", scale) }
func MaskLeftToJade(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "jade", scale) }
func MaskLeftToGreen(scale int) ApplyProp   { return maskPaletteStop(MaskLeftTo, "green", scale) }
func MaskLeftToGrass(scale int) ApplyProp   { return maskPaletteStop(MaskLeftTo, "grass", scale) }
func MaskLeftToBronze(scale int) ApplyProp  { return maskPaletteStop(MaskLeftTo, "bronze", scale) }
func MaskLeftToGold(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "gold", scale) }
func MaskLeftToBrown(scale int) ApplyProp   { return maskPaletteStop(MaskLeftTo, "brown", scale) }
func MaskLeftToOrange(scale int) ApplyProp  { return maskPaletteStop(MaskLeftTo, "orange", scale) }
func MaskLeftToAmber(scale int) ApplyProp   { return maskPaletteStop(MaskLeftTo, "amber", scale) }
func MaskLeftToYellow(scale int) ApplyProp  { return maskPaletteStop(MaskLeftTo, "yellow", scale) }
func MaskLeftToLime(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "lime", scale) }
func MaskLeftToMint(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "mint", scale) }
func MaskLeftToSky(scale int) ApplyProp     { return maskPaletteStop(MaskLeftTo, "sky", scale) }
func MaskLeftToEmerald(scale int) ApplyProp { return maskPaletteStop(MaskLeftTo, "emerald", scale) }
func MaskLeftToFuchsia(scale int) ApplyProp { return maskPaletteStop(MaskLeftTo, "fuchsia", scale) }
func MaskLeftToRose(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "rose", scale) }
func MaskLeftToZinc(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "zinc", scale) }
func MaskLeftToNeutral(scale int) ApplyProp { return maskPaletteStop(MaskLeftTo, "neutral", scale) }
func MaskLeftToStone(scale int) ApplyProp   { return maskPaletteStop(MaskLeftTo, "stone", scale) }
func MaskLeftToMist(scale int) ApplyProp    { return maskPaletteStop(MaskLeftTo, "mist", scale) }
func MaskLeftToTaupe(scale int) ApplyProp   { return maskPaletteStop(MaskLeftTo, "taupe", scale) }
func MaskLeftToGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "gray-alpha", scale)
}
func MaskLeftToMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "mauve-alpha", scale)
}
func MaskLeftToSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "slate-alpha", scale)
}
func MaskLeftToSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "sage-alpha", scale)
}
func MaskLeftToOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "olive-alpha", scale)
}
func MaskLeftToSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "sand-alpha", scale)
}
func MaskLeftToTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "tomato-alpha", scale)
}
func MaskLeftToRedAlpha(scale int) ApplyProp { return maskPaletteStop(MaskLeftTo, "red-alpha", scale) }
func MaskLeftToRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "ruby-alpha", scale)
}
func MaskLeftToCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "crimson-alpha", scale)
}
func MaskLeftToPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "pink-alpha", scale)
}
func MaskLeftToPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "plum-alpha", scale)
}
func MaskLeftToPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "purple-alpha", scale)
}
func MaskLeftToVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "violet-alpha", scale)
}
func MaskLeftToIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "iris-alpha", scale)
}
func MaskLeftToIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "indigo-alpha", scale)
}
func MaskLeftToBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "blue-alpha", scale)
}
func MaskLeftToCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "cyan-alpha", scale)
}
func MaskLeftToTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "teal-alpha", scale)
}
func MaskLeftToJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "jade-alpha", scale)
}
func MaskLeftToGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "green-alpha", scale)
}
func MaskLeftToGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "grass-alpha", scale)
}
func MaskLeftToBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "bronze-alpha", scale)
}
func MaskLeftToGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "gold-alpha", scale)
}
func MaskLeftToBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "brown-alpha", scale)
}
func MaskLeftToOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "orange-alpha", scale)
}
func MaskLeftToAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "amber-alpha", scale)
}
func MaskLeftToYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "yellow-alpha", scale)
}
func MaskLeftToLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "lime-alpha", scale)
}
func MaskLeftToMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "mint-alpha", scale)
}
func MaskLeftToSkyAlpha(scale int) ApplyProp { return maskPaletteStop(MaskLeftTo, "sky-alpha", scale) }
func MaskLeftToBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "black-alpha", scale)
}
func MaskLeftToWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskLeftTo, "white-alpha", scale)
}

// MaskXFrom with a step of a colour scale (mask-x-from-<color>).
func MaskXFromGray(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "gray", scale) }
func MaskXFromMauve(scale int) ApplyProp     { return maskPaletteStop(MaskXFrom, "mauve", scale) }
func MaskXFromSlate(scale int) ApplyProp     { return maskPaletteStop(MaskXFrom, "slate", scale) }
func MaskXFromSage(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "sage", scale) }
func MaskXFromOlive(scale int) ApplyProp     { return maskPaletteStop(MaskXFrom, "olive", scale) }
func MaskXFromSand(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "sand", scale) }
func MaskXFromTomato(scale int) ApplyProp    { return maskPaletteStop(MaskXFrom, "tomato", scale) }
func MaskXFromRed(scale int) ApplyProp       { return maskPaletteStop(MaskXFrom, "red", scale) }
func MaskXFromRuby(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "ruby", scale) }
func MaskXFromCrimson(scale int) ApplyProp   { return maskPaletteStop(MaskXFrom, "crimson", scale) }
func MaskXFromPink(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "pink", scale) }
func MaskXFromPlum(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "plum", scale) }
func MaskXFromPurple(scale int) ApplyProp    { return maskPaletteStop(MaskXFrom, "purple", scale) }
func MaskXFromViolet(scale int) ApplyProp    { return maskPaletteStop(MaskXFrom, "violet", scale) }
func MaskXFromIris(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "iris", scale) }
func MaskXFromIndigo(scale int) ApplyProp    { return maskPaletteStop(MaskXFrom, "indigo", scale) }
func MaskXFromBlue(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "blue", scale) }
func MaskXFromCyan(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "cyan", scale) }
func MaskXFromTeal(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "teal", scale) }
func MaskXFromJade(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "jade", scale) }
func MaskXFromGreen(scale int) ApplyProp     { return maskPaletteStop(MaskXFrom, "green", scale) }
func MaskXFromGrass(scale int) ApplyProp     { return maskPaletteStop(MaskXFrom, "grass", scale) }
func MaskXFromBronze(scale int) ApplyProp    { return maskPaletteStop(MaskXFrom, "bronze", scale) }
func MaskXFromGold(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "gold", scale) }
func MaskXFromBrown(scale int) ApplyProp     { return maskPaletteStop(MaskXFrom, "brown", scale) }
func MaskXFromOrange(scale int) ApplyProp    { return maskPaletteStop(MaskXFrom, "orange", scale) }
func MaskXFromAmber(scale int) ApplyProp     { return maskPaletteStop(MaskXFrom, "amber", scale) }
func MaskXFromYellow(scale int) ApplyProp    { return maskPaletteStop(MaskXFrom, "yellow", scale) }
func MaskXFromLime(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "lime", scale) }
func MaskXFromMint(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "mint", scale) }
func MaskXFromSky(scale int) ApplyProp       { return maskPaletteStop(MaskXFrom, "sky", scale) }
func MaskXFromEmerald(scale int) ApplyProp   { return maskPaletteStop(MaskXFrom, "emerald", scale) }
func MaskXFromFuchsia(scale int) ApplyProp   { return maskPaletteStop(MaskXFrom, "fuchsia", scale) }
func MaskXFromRose(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "rose", scale) }
func MaskXFromZinc(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "zinc", scale) }
func MaskXFromNeutral(scale int) ApplyProp   { return maskPaletteStop(MaskXFrom, "neutral", scale) }
func MaskXFromStone(scale int) ApplyProp     { return maskPaletteStop(MaskXFrom, "stone", scale) }
func MaskXFromMist(scale int) ApplyProp      { return maskPaletteStop(MaskXFrom, "mist", scale) }
func MaskXFromTaupe(scale int) ApplyProp     { return maskPaletteStop(MaskXFrom, "taupe", scale) }
func MaskXFromGrayAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "gray-alpha", scale) }
func MaskXFromMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "mauve-alpha", scale)
}
func MaskXFromSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "slate-alpha", scale)
}
func MaskXFromSageAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "sage-alpha", scale) }
func MaskXFromOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "olive-alpha", scale)
}
func MaskXFromSandAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "sand-alpha", scale) }
func MaskXFromTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "tomato-alpha", scale)
}
func MaskXFromRedAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXFrom, "red-alpha", scale) }
func MaskXFromRubyAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "ruby-alpha", scale) }
func MaskXFromCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "crimson-alpha", scale)
}
func MaskXFromPinkAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "pink-alpha", scale) }
func MaskXFromPlumAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "plum-alpha", scale) }
func MaskXFromPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "purple-alpha", scale)
}
func MaskXFromVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "violet-alpha", scale)
}
func MaskXFromIrisAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "iris-alpha", scale) }
func MaskXFromIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "indigo-alpha", scale)
}
func MaskXFromBlueAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "blue-alpha", scale) }
func MaskXFromCyanAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "cyan-alpha", scale) }
func MaskXFromTealAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "teal-alpha", scale) }
func MaskXFromJadeAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "jade-alpha", scale) }
func MaskXFromGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "green-alpha", scale)
}
func MaskXFromGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "grass-alpha", scale)
}
func MaskXFromBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "bronze-alpha", scale)
}
func MaskXFromGoldAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "gold-alpha", scale) }
func MaskXFromBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "brown-alpha", scale)
}
func MaskXFromOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "orange-alpha", scale)
}
func MaskXFromAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "amber-alpha", scale)
}
func MaskXFromYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "yellow-alpha", scale)
}
func MaskXFromLimeAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "lime-alpha", scale) }
func MaskXFromMintAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXFrom, "mint-alpha", scale) }
func MaskXFromSkyAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXFrom, "sky-alpha", scale) }
func MaskXFromBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "black-alpha", scale)
}
func MaskXFromWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXFrom, "white-alpha", scale)
}

// MaskXTo with a step of a colour scale (mask-x-to-<color>).
func MaskXToGray(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "gray", scale) }
func MaskXToMauve(scale int) ApplyProp       { return maskPaletteStop(MaskXTo, "mauve", scale) }
func MaskXToSlate(scale int) ApplyProp       { return maskPaletteStop(MaskXTo, "slate", scale) }
func MaskXToSage(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "sage", scale) }
func MaskXToOlive(scale int) ApplyProp       { return maskPaletteStop(MaskXTo, "olive", scale) }
func MaskXToSand(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "sand", scale) }
func MaskXToTomato(scale int) ApplyProp      { return maskPaletteStop(MaskXTo, "tomato", scale) }
func MaskXToRed(scale int) ApplyProp         { return maskPaletteStop(MaskXTo, "red", scale) }
func MaskXToRuby(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "ruby", scale) }
func MaskXToCrimson(scale int) ApplyProp     { return maskPaletteStop(MaskXTo, "crimson", scale) }
func MaskXToPink(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "pink", scale) }
func MaskXToPlum(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "plum", scale) }
func MaskXToPurple(scale int) ApplyProp      { return maskPaletteStop(MaskXTo, "purple", scale) }
func MaskXToViolet(scale int) ApplyProp      { return maskPaletteStop(MaskXTo, "violet", scale) }
func MaskXToIris(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "iris", scale) }
func MaskXToIndigo(scale int) ApplyProp      { return maskPaletteStop(MaskXTo, "indigo", scale) }
func MaskXToBlue(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "blue", scale) }
func MaskXToCyan(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "cyan", scale) }
func MaskXToTeal(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "teal", scale) }
func MaskXToJade(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "jade", scale) }
func MaskXToGreen(scale int) ApplyProp       { return maskPaletteStop(MaskXTo, "green", scale) }
func MaskXToGrass(scale int) ApplyProp       { return maskPaletteStop(MaskXTo, "grass", scale) }
func MaskXToBronze(scale int) ApplyProp      { return maskPaletteStop(MaskXTo, "bronze", scale) }
func MaskXToGold(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "gold", scale) }
func MaskXToBrown(scale int) ApplyProp       { return maskPaletteStop(MaskXTo, "brown", scale) }
func MaskXToOrange(scale int) ApplyProp      { return maskPaletteStop(MaskXTo, "orange", scale) }
func MaskXToAmber(scale int) ApplyProp       { return maskPaletteStop(MaskXTo, "amber", scale) }
func MaskXToYellow(scale int) ApplyProp      { return maskPaletteStop(MaskXTo, "yellow", scale) }
func MaskXToLime(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "lime", scale) }
func MaskXToMint(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "mint", scale) }
func MaskXToSky(scale int) ApplyProp         { return maskPaletteStop(MaskXTo, "sky", scale) }
func MaskXToEmerald(scale int) ApplyProp     { return maskPaletteStop(MaskXTo, "emerald", scale) }
func MaskXToFuchsia(scale int) ApplyProp     { return maskPaletteStop(MaskXTo, "fuchsia", scale) }
func MaskXToRose(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "rose", scale) }
func MaskXToZinc(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "zinc", scale) }
func MaskXToNeutral(scale int) ApplyProp     { return maskPaletteStop(MaskXTo, "neutral", scale) }
func MaskXToStone(scale int) ApplyProp       { return maskPaletteStop(MaskXTo, "stone", scale) }
func MaskXToMist(scale int) ApplyProp        { return maskPaletteStop(MaskXTo, "mist", scale) }
func MaskXToTaupe(scale int) ApplyProp       { return maskPaletteStop(MaskXTo, "taupe", scale) }
func MaskXToGrayAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "gray-alpha", scale) }
func MaskXToMauveAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXTo, "mauve-alpha", scale) }
func MaskXToSlateAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXTo, "slate-alpha", scale) }
func MaskXToSageAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "sage-alpha", scale) }
func MaskXToOliveAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXTo, "olive-alpha", scale) }
func MaskXToSandAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "sand-alpha", scale) }
func MaskXToTomatoAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXTo, "tomato-alpha", scale) }
func MaskXToRedAlpha(scale int) ApplyProp    { return maskPaletteStop(MaskXTo, "red-alpha", scale) }
func MaskXToRubyAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "ruby-alpha", scale) }
func MaskXToCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskXTo, "crimson-alpha", scale)
}
func MaskXToPinkAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "pink-alpha", scale) }
func MaskXToPlumAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "plum-alpha", scale) }
func MaskXToPurpleAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXTo, "purple-alpha", scale) }
func MaskXToVioletAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXTo, "violet-alpha", scale) }
func MaskXToIrisAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "iris-alpha", scale) }
func MaskXToIndigoAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXTo, "indigo-alpha", scale) }
func MaskXToBlueAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "blue-alpha", scale) }
func MaskXToCyanAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "cyan-alpha", scale) }
func MaskXToTealAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "teal-alpha", scale) }
func MaskXToJadeAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "jade-alpha", scale) }
func MaskXToGreenAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXTo, "green-alpha", scale) }
func MaskXToGrassAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXTo, "grass-alpha", scale) }
func MaskXToBronzeAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXTo, "bronze-alpha", scale) }
func MaskXToGoldAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "gold-alpha", scale) }
func MaskXToBrownAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXTo, "brown-alpha", scale) }
func MaskXToOrangeAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXTo, "orange-alpha", scale) }
func MaskXToAmberAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXTo, "amber-alpha", scale) }
func MaskXToYellowAlpha(scale int) ApplyProp { return maskPaletteStop(MaskXTo, "yellow-alpha", scale) }
func MaskXToLimeAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "lime-alpha", scale) }
func MaskXToMintAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskXTo, "mint-alpha", scale) }
func MaskXToSkyAlpha(scale int) ApplyProp    { return maskPaletteStop(MaskXTo, "sky-alpha", scale) }
func MaskXToBlackAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXTo, "black-alpha", scale) }
func MaskXToWhiteAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskXTo, "white-alpha", scale) }

// MaskYFrom with a step of a colour scale (mask-y-from-<color>).
func MaskYFromGray(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "gray", scale) }
func MaskYFromMauve(scale int) ApplyProp     { return maskPaletteStop(MaskYFrom, "mauve", scale) }
func MaskYFromSlate(scale int) ApplyProp     { return maskPaletteStop(MaskYFrom, "slate", scale) }
func MaskYFromSage(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "sage", scale) }
func MaskYFromOlive(scale int) ApplyProp     { return maskPaletteStop(MaskYFrom, "olive", scale) }
func MaskYFromSand(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "sand", scale) }
func MaskYFromTomato(scale int) ApplyProp    { return maskPaletteStop(MaskYFrom, "tomato", scale) }
func MaskYFromRed(scale int) ApplyProp       { return maskPaletteStop(MaskYFrom, "red", scale) }
func MaskYFromRuby(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "ruby", scale) }
func MaskYFromCrimson(scale int) ApplyProp   { return maskPaletteStop(MaskYFrom, "crimson", scale) }
func MaskYFromPink(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "pink", scale) }
func MaskYFromPlum(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "plum", scale) }
func MaskYFromPurple(scale int) ApplyProp    { return maskPaletteStop(MaskYFrom, "purple", scale) }
func MaskYFromViolet(scale int) ApplyProp    { return maskPaletteStop(MaskYFrom, "violet", scale) }
func MaskYFromIris(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "iris", scale) }
func MaskYFromIndigo(scale int) ApplyProp    { return maskPaletteStop(MaskYFrom, "indigo", scale) }
func MaskYFromBlue(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "blue", scale) }
func MaskYFromCyan(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "cyan", scale) }
func MaskYFromTeal(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "teal", scale) }
func MaskYFromJade(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "jade", scale) }
func MaskYFromGreen(scale int) ApplyProp     { return maskPaletteStop(MaskYFrom, "green", scale) }
func MaskYFromGrass(scale int) ApplyProp     { return maskPaletteStop(MaskYFrom, "grass", scale) }
func MaskYFromBronze(scale int) ApplyProp    { return maskPaletteStop(MaskYFrom, "bronze", scale) }
func MaskYFromGold(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "gold", scale) }
func MaskYFromBrown(scale int) ApplyProp     { return maskPaletteStop(MaskYFrom, "brown", scale) }
func MaskYFromOrange(scale int) ApplyProp    { return maskPaletteStop(MaskYFrom, "orange", scale) }
func MaskYFromAmber(scale int) ApplyProp     { return maskPaletteStop(MaskYFrom, "amber", scale) }
func MaskYFromYellow(scale int) ApplyProp    { return maskPaletteStop(MaskYFrom, "yellow", scale) }
func MaskYFromLime(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "lime", scale) }
func MaskYFromMint(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "mint", scale) }
func MaskYFromSky(scale int) ApplyProp       { return maskPaletteStop(MaskYFrom, "sky", scale) }
func MaskYFromEmerald(scale int) ApplyProp   { return maskPaletteStop(MaskYFrom, "emerald", scale) }
func MaskYFromFuchsia(scale int) ApplyProp   { return maskPaletteStop(MaskYFrom, "fuchsia", scale) }
func MaskYFromRose(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "rose", scale) }
func MaskYFromZinc(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "zinc", scale) }
func MaskYFromNeutral(scale int) ApplyProp   { return maskPaletteStop(MaskYFrom, "neutral", scale) }
func MaskYFromStone(scale int) ApplyProp     { return maskPaletteStop(MaskYFrom, "stone", scale) }
func MaskYFromMist(scale int) ApplyProp      { return maskPaletteStop(MaskYFrom, "mist", scale) }
func MaskYFromTaupe(scale int) ApplyProp     { return maskPaletteStop(MaskYFrom, "taupe", scale) }
func MaskYFromGrayAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "gray-alpha", scale) }
func MaskYFromMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "mauve-alpha", scale)
}
func MaskYFromSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "slate-alpha", scale)
}
func MaskYFromSageAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "sage-alpha", scale) }
func MaskYFromOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "olive-alpha", scale)
}
func MaskYFromSandAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "sand-alpha", scale) }
func MaskYFromTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "tomato-alpha", scale)
}
func MaskYFromRedAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYFrom, "red-alpha", scale) }
func MaskYFromRubyAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "ruby-alpha", scale) }
func MaskYFromCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "crimson-alpha", scale)
}
func MaskYFromPinkAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "pink-alpha", scale) }
func MaskYFromPlumAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "plum-alpha", scale) }
func MaskYFromPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "purple-alpha", scale)
}
func MaskYFromVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "violet-alpha", scale)
}
func MaskYFromIrisAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "iris-alpha", scale) }
func MaskYFromIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "indigo-alpha", scale)
}
func MaskYFromBlueAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "blue-alpha", scale) }
func MaskYFromCyanAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "cyan-alpha", scale) }
func MaskYFromTealAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "teal-alpha", scale) }
func MaskYFromJadeAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "jade-alpha", scale) }
func MaskYFromGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "green-alpha", scale)
}
func MaskYFromGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "grass-alpha", scale)
}
func MaskYFromBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "bronze-alpha", scale)
}
func MaskYFromGoldAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "gold-alpha", scale) }
func MaskYFromBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "brown-alpha", scale)
}
func MaskYFromOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "orange-alpha", scale)
}
func MaskYFromAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "amber-alpha", scale)
}
func MaskYFromYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "yellow-alpha", scale)
}
func MaskYFromLimeAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "lime-alpha", scale) }
func MaskYFromMintAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYFrom, "mint-alpha", scale) }
func MaskYFromSkyAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYFrom, "sky-alpha", scale) }
func MaskYFromBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "black-alpha", scale)
}
func MaskYFromWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYFrom, "white-alpha", scale)
}

// MaskYTo with a step of a colour scale (mask-y-to-<color>).
func MaskYToGray(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "gray", scale) }
func MaskYToMauve(scale int) ApplyProp       { return maskPaletteStop(MaskYTo, "mauve", scale) }
func MaskYToSlate(scale int) ApplyProp       { return maskPaletteStop(MaskYTo, "slate", scale) }
func MaskYToSage(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "sage", scale) }
func MaskYToOlive(scale int) ApplyProp       { return maskPaletteStop(MaskYTo, "olive", scale) }
func MaskYToSand(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "sand", scale) }
func MaskYToTomato(scale int) ApplyProp      { return maskPaletteStop(MaskYTo, "tomato", scale) }
func MaskYToRed(scale int) ApplyProp         { return maskPaletteStop(MaskYTo, "red", scale) }
func MaskYToRuby(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "ruby", scale) }
func MaskYToCrimson(scale int) ApplyProp     { return maskPaletteStop(MaskYTo, "crimson", scale) }
func MaskYToPink(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "pink", scale) }
func MaskYToPlum(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "plum", scale) }
func MaskYToPurple(scale int) ApplyProp      { return maskPaletteStop(MaskYTo, "purple", scale) }
func MaskYToViolet(scale int) ApplyProp      { return maskPaletteStop(MaskYTo, "violet", scale) }
func MaskYToIris(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "iris", scale) }
func MaskYToIndigo(scale int) ApplyProp      { return maskPaletteStop(MaskYTo, "indigo", scale) }
func MaskYToBlue(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "blue", scale) }
func MaskYToCyan(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "cyan", scale) }
func MaskYToTeal(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "teal", scale) }
func MaskYToJade(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "jade", scale) }
func MaskYToGreen(scale int) ApplyProp       { return maskPaletteStop(MaskYTo, "green", scale) }
func MaskYToGrass(scale int) ApplyProp       { return maskPaletteStop(MaskYTo, "grass", scale) }
func MaskYToBronze(scale int) ApplyProp      { return maskPaletteStop(MaskYTo, "bronze", scale) }
func MaskYToGold(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "gold", scale) }
func MaskYToBrown(scale int) ApplyProp       { return maskPaletteStop(MaskYTo, "brown", scale) }
func MaskYToOrange(scale int) ApplyProp      { return maskPaletteStop(MaskYTo, "orange", scale) }
func MaskYToAmber(scale int) ApplyProp       { return maskPaletteStop(MaskYTo, "amber", scale) }
func MaskYToYellow(scale int) ApplyProp      { return maskPaletteStop(MaskYTo, "yellow", scale) }
func MaskYToLime(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "lime", scale) }
func MaskYToMint(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "mint", scale) }
func MaskYToSky(scale int) ApplyProp         { return maskPaletteStop(MaskYTo, "sky", scale) }
func MaskYToEmerald(scale int) ApplyProp     { return maskPaletteStop(MaskYTo, "emerald", scale) }
func MaskYToFuchsia(scale int) ApplyProp     { return maskPaletteStop(MaskYTo, "fuchsia", scale) }
func MaskYToRose(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "rose", scale) }
func MaskYToZinc(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "zinc", scale) }
func MaskYToNeutral(scale int) ApplyProp     { return maskPaletteStop(MaskYTo, "neutral", scale) }
func MaskYToStone(scale int) ApplyProp       { return maskPaletteStop(MaskYTo, "stone", scale) }
func MaskYToMist(scale int) ApplyProp        { return maskPaletteStop(MaskYTo, "mist", scale) }
func MaskYToTaupe(scale int) ApplyProp       { return maskPaletteStop(MaskYTo, "taupe", scale) }
func MaskYToGrayAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "gray-alpha", scale) }
func MaskYToMauveAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYTo, "mauve-alpha", scale) }
func MaskYToSlateAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYTo, "slate-alpha", scale) }
func MaskYToSageAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "sage-alpha", scale) }
func MaskYToOliveAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYTo, "olive-alpha", scale) }
func MaskYToSandAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "sand-alpha", scale) }
func MaskYToTomatoAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYTo, "tomato-alpha", scale) }
func MaskYToRedAlpha(scale int) ApplyProp    { return maskPaletteStop(MaskYTo, "red-alpha", scale) }
func MaskYToRubyAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "ruby-alpha", scale) }
func MaskYToCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskYTo, "crimson-alpha", scale)
}
func MaskYToPinkAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "pink-alpha", scale) }
func MaskYToPlumAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "plum-alpha", scale) }
func MaskYToPurpleAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYTo, "purple-alpha", scale) }
func MaskYToVioletAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYTo, "violet-alpha", scale) }
func MaskYToIrisAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "iris-alpha", scale) }
func MaskYToIndigoAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYTo, "indigo-alpha", scale) }
func MaskYToBlueAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "blue-alpha", scale) }
func MaskYToCyanAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "cyan-alpha", scale) }
func MaskYToTealAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "teal-alpha", scale) }
func MaskYToJadeAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "jade-alpha", scale) }
func MaskYToGreenAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYTo, "green-alpha", scale) }
func MaskYToGrassAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYTo, "grass-alpha", scale) }
func MaskYToBronzeAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYTo, "bronze-alpha", scale) }
func MaskYToGoldAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "gold-alpha", scale) }
func MaskYToBrownAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYTo, "brown-alpha", scale) }
func MaskYToOrangeAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYTo, "orange-alpha", scale) }
func MaskYToAmberAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYTo, "amber-alpha", scale) }
func MaskYToYellowAlpha(scale int) ApplyProp { return maskPaletteStop(MaskYTo, "yellow-alpha", scale) }
func MaskYToLimeAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "lime-alpha", scale) }
func MaskYToMintAlpha(scale int) ApplyProp   { return maskPaletteStop(MaskYTo, "mint-alpha", scale) }
func MaskYToSkyAlpha(scale int) ApplyProp    { return maskPaletteStop(MaskYTo, "sky-alpha", scale) }
func MaskYToBlackAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYTo, "black-alpha", scale) }
func MaskYToWhiteAlpha(scale int) ApplyProp  { return maskPaletteStop(MaskYTo, "white-alpha", scale) }

// MaskRadialFrom with a step of a colour scale (mask-radial-from-<color>).
func MaskRadialFromGray(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "gray", scale) }
func MaskRadialFromMauve(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "mauve", scale) }
func MaskRadialFromSlate(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "slate", scale) }
func MaskRadialFromSage(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "sage", scale) }
func MaskRadialFromOlive(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "olive", scale) }
func MaskRadialFromSand(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "sand", scale) }
func MaskRadialFromTomato(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "tomato", scale)
}
func MaskRadialFromRed(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "red", scale) }
func MaskRadialFromRuby(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "ruby", scale) }
func MaskRadialFromCrimson(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "crimson", scale)
}
func MaskRadialFromPink(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "pink", scale) }
func MaskRadialFromPlum(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "plum", scale) }
func MaskRadialFromPurple(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "purple", scale)
}
func MaskRadialFromViolet(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "violet", scale)
}
func MaskRadialFromIris(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "iris", scale) }
func MaskRadialFromIndigo(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "indigo", scale)
}
func MaskRadialFromBlue(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "blue", scale) }
func MaskRadialFromCyan(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "cyan", scale) }
func MaskRadialFromTeal(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "teal", scale) }
func MaskRadialFromJade(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "jade", scale) }
func MaskRadialFromGreen(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "green", scale) }
func MaskRadialFromGrass(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "grass", scale) }
func MaskRadialFromBronze(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "bronze", scale)
}
func MaskRadialFromGold(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "gold", scale) }
func MaskRadialFromBrown(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "brown", scale) }
func MaskRadialFromOrange(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "orange", scale)
}
func MaskRadialFromAmber(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "amber", scale) }
func MaskRadialFromYellow(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "yellow", scale)
}
func MaskRadialFromLime(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "lime", scale) }
func MaskRadialFromMint(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "mint", scale) }
func MaskRadialFromSky(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "sky", scale) }
func MaskRadialFromEmerald(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "emerald", scale)
}
func MaskRadialFromFuchsia(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "fuchsia", scale)
}
func MaskRadialFromRose(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "rose", scale) }
func MaskRadialFromZinc(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "zinc", scale) }
func MaskRadialFromNeutral(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "neutral", scale)
}
func MaskRadialFromStone(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "stone", scale) }
func MaskRadialFromMist(scale int) ApplyProp  { return maskPaletteStop(MaskRadialFrom, "mist", scale) }
func MaskRadialFromTaupe(scale int) ApplyProp { return maskPaletteStop(MaskRadialFrom, "taupe", scale) }
func MaskRadialFromGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "gray-alpha", scale)
}
func MaskRadialFromMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "mauve-alpha", scale)
}
func MaskRadialFromSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "slate-alpha", scale)
}
func MaskRadialFromSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "sage-alpha", scale)
}
func MaskRadialFromOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "olive-alpha", scale)
}
func MaskRadialFromSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "sand-alpha", scale)
}
func MaskRadialFromTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "tomato-alpha", scale)
}
func MaskRadialFromRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "red-alpha", scale)
}
func MaskRadialFromRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "ruby-alpha", scale)
}
func MaskRadialFromCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "crimson-alpha", scale)
}
func MaskRadialFromPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "pink-alpha", scale)
}
func MaskRadialFromPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "plum-alpha", scale)
}
func MaskRadialFromPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "purple-alpha", scale)
}
func MaskRadialFromVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "violet-alpha", scale)
}
func MaskRadialFromIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "iris-alpha", scale)
}
func MaskRadialFromIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "indigo-alpha", scale)
}
func MaskRadialFromBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "blue-alpha", scale)
}
func MaskRadialFromCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "cyan-alpha", scale)
}
func MaskRadialFromTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "teal-alpha", scale)
}
func MaskRadialFromJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "jade-alpha", scale)
}
func MaskRadialFromGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "green-alpha", scale)
}
func MaskRadialFromGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "grass-alpha", scale)
}
func MaskRadialFromBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "bronze-alpha", scale)
}
func MaskRadialFromGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "gold-alpha", scale)
}
func MaskRadialFromBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "brown-alpha", scale)
}
func MaskRadialFromOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "orange-alpha", scale)
}
func MaskRadialFromAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "amber-alpha", scale)
}
func MaskRadialFromYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "yellow-alpha", scale)
}
func MaskRadialFromLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "lime-alpha", scale)
}
func MaskRadialFromMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "mint-alpha", scale)
}
func MaskRadialFromSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "sky-alpha", scale)
}
func MaskRadialFromBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "black-alpha", scale)
}
func MaskRadialFromWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialFrom, "white-alpha", scale)
}

// MaskRadialTo with a step of a colour scale (mask-radial-to-<color>).
func MaskRadialToGray(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "gray", scale) }
func MaskRadialToMauve(scale int) ApplyProp   { return maskPaletteStop(MaskRadialTo, "mauve", scale) }
func MaskRadialToSlate(scale int) ApplyProp   { return maskPaletteStop(MaskRadialTo, "slate", scale) }
func MaskRadialToSage(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "sage", scale) }
func MaskRadialToOlive(scale int) ApplyProp   { return maskPaletteStop(MaskRadialTo, "olive", scale) }
func MaskRadialToSand(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "sand", scale) }
func MaskRadialToTomato(scale int) ApplyProp  { return maskPaletteStop(MaskRadialTo, "tomato", scale) }
func MaskRadialToRed(scale int) ApplyProp     { return maskPaletteStop(MaskRadialTo, "red", scale) }
func MaskRadialToRuby(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "ruby", scale) }
func MaskRadialToCrimson(scale int) ApplyProp { return maskPaletteStop(MaskRadialTo, "crimson", scale) }
func MaskRadialToPink(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "pink", scale) }
func MaskRadialToPlum(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "plum", scale) }
func MaskRadialToPurple(scale int) ApplyProp  { return maskPaletteStop(MaskRadialTo, "purple", scale) }
func MaskRadialToViolet(scale int) ApplyProp  { return maskPaletteStop(MaskRadialTo, "violet", scale) }
func MaskRadialToIris(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "iris", scale) }
func MaskRadialToIndigo(scale int) ApplyProp  { return maskPaletteStop(MaskRadialTo, "indigo", scale) }
func MaskRadialToBlue(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "blue", scale) }
func MaskRadialToCyan(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "cyan", scale) }
func MaskRadialToTeal(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "teal", scale) }
func MaskRadialToJade(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "jade", scale) }
func MaskRadialToGreen(scale int) ApplyProp   { return maskPaletteStop(MaskRadialTo, "green", scale) }
func MaskRadialToGrass(scale int) ApplyProp   { return maskPaletteStop(MaskRadialTo, "grass", scale) }
func MaskRadialToBronze(scale int) ApplyProp  { return maskPaletteStop(MaskRadialTo, "bronze", scale) }
func MaskRadialToGold(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "gold", scale) }
func MaskRadialToBrown(scale int) ApplyProp   { return maskPaletteStop(MaskRadialTo, "brown", scale) }
func MaskRadialToOrange(scale int) ApplyProp  { return maskPaletteStop(MaskRadialTo, "orange", scale) }
func MaskRadialToAmber(scale int) ApplyProp   { return maskPaletteStop(MaskRadialTo, "amber", scale) }
func MaskRadialToYellow(scale int) ApplyProp  { return maskPaletteStop(MaskRadialTo, "yellow", scale) }
func MaskRadialToLime(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "lime", scale) }
func MaskRadialToMint(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "mint", scale) }
func MaskRadialToSky(scale int) ApplyProp     { return maskPaletteStop(MaskRadialTo, "sky", scale) }
func MaskRadialToEmerald(scale int) ApplyProp { return maskPaletteStop(MaskRadialTo, "emerald", scale) }
func MaskRadialToFuchsia(scale int) ApplyProp { return maskPaletteStop(MaskRadialTo, "fuchsia", scale) }
func MaskRadialToRose(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "rose", scale) }
func MaskRadialToZinc(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "zinc", scale) }
func MaskRadialToNeutral(scale int) ApplyProp { return maskPaletteStop(MaskRadialTo, "neutral", scale) }
func MaskRadialToStone(scale int) ApplyProp   { return maskPaletteStop(MaskRadialTo, "stone", scale) }
func MaskRadialToMist(scale int) ApplyProp    { return maskPaletteStop(MaskRadialTo, "mist", scale) }
func MaskRadialToTaupe(scale int) ApplyProp   { return maskPaletteStop(MaskRadialTo, "taupe", scale) }
func MaskRadialToGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "gray-alpha", scale)
}
func MaskRadialToMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "mauve-alpha", scale)
}
func MaskRadialToSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "slate-alpha", scale)
}
func MaskRadialToSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "sage-alpha", scale)
}
func MaskRadialToOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "olive-alpha", scale)
}
func MaskRadialToSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "sand-alpha", scale)
}
func MaskRadialToTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "tomato-alpha", scale)
}
func MaskRadialToRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "red-alpha", scale)
}
func MaskRadialToRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "ruby-alpha", scale)
}
func MaskRadialToCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "crimson-alpha", scale)
}
func MaskRadialToPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "pink-alpha", scale)
}
func MaskRadialToPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "plum-alpha", scale)
}
func MaskRadialToPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "purple-alpha", scale)
}
func MaskRadialToVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "violet-alpha", scale)
}
func MaskRadialToIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "iris-alpha", scale)
}
func MaskRadialToIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "indigo-alpha", scale)
}
func MaskRadialToBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "blue-alpha", scale)
}
func MaskRadialToCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "cyan-alpha", scale)
}
func MaskRadialToTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "teal-alpha", scale)
}
func MaskRadialToJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "jade-alpha", scale)
}
func MaskRadialToGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "green-alpha", scale)
}
func MaskRadialToGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "grass-alpha", scale)
}
func MaskRadialToBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "bronze-alpha", scale)
}
func MaskRadialToGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "gold-alpha", scale)
}
func MaskRadialToBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "brown-alpha", scale)
}
func MaskRadialToOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "orange-alpha", scale)
}
func MaskRadialToAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "amber-alpha", scale)
}
func MaskRadialToYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "yellow-alpha", scale)
}
func MaskRadialToLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "lime-alpha", scale)
}
func MaskRadialToMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "mint-alpha", scale)
}
func MaskRadialToSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "sky-alpha", scale)
}
func MaskRadialToBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "black-alpha", scale)
}
func MaskRadialToWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskRadialTo, "white-alpha", scale)
}

// MaskConicFrom with a step of a colour scale (mask-conic-from-<color>).
func MaskConicFromGray(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "gray", scale) }
func MaskConicFromMauve(scale int) ApplyProp  { return maskPaletteStop(MaskConicFrom, "mauve", scale) }
func MaskConicFromSlate(scale int) ApplyProp  { return maskPaletteStop(MaskConicFrom, "slate", scale) }
func MaskConicFromSage(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "sage", scale) }
func MaskConicFromOlive(scale int) ApplyProp  { return maskPaletteStop(MaskConicFrom, "olive", scale) }
func MaskConicFromSand(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "sand", scale) }
func MaskConicFromTomato(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "tomato", scale) }
func MaskConicFromRed(scale int) ApplyProp    { return maskPaletteStop(MaskConicFrom, "red", scale) }
func MaskConicFromRuby(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "ruby", scale) }
func MaskConicFromCrimson(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "crimson", scale)
}
func MaskConicFromPink(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "pink", scale) }
func MaskConicFromPlum(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "plum", scale) }
func MaskConicFromPurple(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "purple", scale) }
func MaskConicFromViolet(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "violet", scale) }
func MaskConicFromIris(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "iris", scale) }
func MaskConicFromIndigo(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "indigo", scale) }
func MaskConicFromBlue(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "blue", scale) }
func MaskConicFromCyan(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "cyan", scale) }
func MaskConicFromTeal(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "teal", scale) }
func MaskConicFromJade(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "jade", scale) }
func MaskConicFromGreen(scale int) ApplyProp  { return maskPaletteStop(MaskConicFrom, "green", scale) }
func MaskConicFromGrass(scale int) ApplyProp  { return maskPaletteStop(MaskConicFrom, "grass", scale) }
func MaskConicFromBronze(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "bronze", scale) }
func MaskConicFromGold(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "gold", scale) }
func MaskConicFromBrown(scale int) ApplyProp  { return maskPaletteStop(MaskConicFrom, "brown", scale) }
func MaskConicFromOrange(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "orange", scale) }
func MaskConicFromAmber(scale int) ApplyProp  { return maskPaletteStop(MaskConicFrom, "amber", scale) }
func MaskConicFromYellow(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "yellow", scale) }
func MaskConicFromLime(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "lime", scale) }
func MaskConicFromMint(scale int) ApplyProp   { return maskPaletteStop(MaskConicFrom, "mint", scale) }
func MaskConicFromSky(scale int) ApplyProp    { return maskPaletteStop(MaskConicFrom, "sky", scale) }
func MaskConicFromEmerald(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "emerald", scale)
}
func MaskConicFromFuchsia(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "fuchsia", scale)
}
func MaskConicFromRose(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "rose", scale) }
func MaskConicFromZinc(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "zinc", scale) }
func MaskConicFromNeutral(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "neutral", scale)
}
func MaskConicFromStone(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "stone", scale) }
func MaskConicFromMist(scale int) ApplyProp  { return maskPaletteStop(MaskConicFrom, "mist", scale) }
func MaskConicFromTaupe(scale int) ApplyProp { return maskPaletteStop(MaskConicFrom, "taupe", scale) }
func MaskConicFromGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "gray-alpha", scale)
}
func MaskConicFromMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "mauve-alpha", scale)
}
func MaskConicFromSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "slate-alpha", scale)
}
func MaskConicFromSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "sage-alpha", scale)
}
func MaskConicFromOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "olive-alpha", scale)
}
func MaskConicFromSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "sand-alpha", scale)
}
func MaskConicFromTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "tomato-alpha", scale)
}
func MaskConicFromRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "red-alpha", scale)
}
func MaskConicFromRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "ruby-alpha", scale)
}
func MaskConicFromCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "crimson-alpha", scale)
}
func MaskConicFromPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "pink-alpha", scale)
}
func MaskConicFromPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "plum-alpha", scale)
}
func MaskConicFromPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "purple-alpha", scale)
}
func MaskConicFromVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "violet-alpha", scale)
}
func MaskConicFromIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "iris-alpha", scale)
}
func MaskConicFromIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "indigo-alpha", scale)
}
func MaskConicFromBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "blue-alpha", scale)
}
func MaskConicFromCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "cyan-alpha", scale)
}
func MaskConicFromTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "teal-alpha", scale)
}
func MaskConicFromJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "jade-alpha", scale)
}
func MaskConicFromGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "green-alpha", scale)
}
func MaskConicFromGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "grass-alpha", scale)
}
func MaskConicFromBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "bronze-alpha", scale)
}
func MaskConicFromGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "gold-alpha", scale)
}
func MaskConicFromBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "brown-alpha", scale)
}
func MaskConicFromOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "orange-alpha", scale)
}
func MaskConicFromAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "amber-alpha", scale)
}
func MaskConicFromYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "yellow-alpha", scale)
}
func MaskConicFromLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "lime-alpha", scale)
}
func MaskConicFromMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "mint-alpha", scale)
}
func MaskConicFromSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "sky-alpha", scale)
}
func MaskConicFromBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "black-alpha", scale)
}
func MaskConicFromWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicFrom, "white-alpha", scale)
}

// MaskConicTo with a step of a colour scale (mask-conic-to-<color>).
func MaskConicToGray(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "gray", scale) }
func MaskConicToMauve(scale int) ApplyProp   { return maskPaletteStop(MaskConicTo, "mauve", scale) }
func MaskConicToSlate(scale int) ApplyProp   { return maskPaletteStop(MaskConicTo, "slate", scale) }
func MaskConicToSage(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "sage", scale) }
func MaskConicToOlive(scale int) ApplyProp   { return maskPaletteStop(MaskConicTo, "olive", scale) }
func MaskConicToSand(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "sand", scale) }
func MaskConicToTomato(scale int) ApplyProp  { return maskPaletteStop(MaskConicTo, "tomato", scale) }
func MaskConicToRed(scale int) ApplyProp     { return maskPaletteStop(MaskConicTo, "red", scale) }
func MaskConicToRuby(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "ruby", scale) }
func MaskConicToCrimson(scale int) ApplyProp { return maskPaletteStop(MaskConicTo, "crimson", scale) }
func MaskConicToPink(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "pink", scale) }
func MaskConicToPlum(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "plum", scale) }
func MaskConicToPurple(scale int) ApplyProp  { return maskPaletteStop(MaskConicTo, "purple", scale) }
func MaskConicToViolet(scale int) ApplyProp  { return maskPaletteStop(MaskConicTo, "violet", scale) }
func MaskConicToIris(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "iris", scale) }
func MaskConicToIndigo(scale int) ApplyProp  { return maskPaletteStop(MaskConicTo, "indigo", scale) }
func MaskConicToBlue(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "blue", scale) }
func MaskConicToCyan(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "cyan", scale) }
func MaskConicToTeal(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "teal", scale) }
func MaskConicToJade(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "jade", scale) }
func MaskConicToGreen(scale int) ApplyProp   { return maskPaletteStop(MaskConicTo, "green", scale) }
func MaskConicToGrass(scale int) ApplyProp   { return maskPaletteStop(MaskConicTo, "grass", scale) }
func MaskConicToBronze(scale int) ApplyProp  { return maskPaletteStop(MaskConicTo, "bronze", scale) }
func MaskConicToGold(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "gold", scale) }
func MaskConicToBrown(scale int) ApplyProp   { return maskPaletteStop(MaskConicTo, "brown", scale) }
func MaskConicToOrange(scale int) ApplyProp  { return maskPaletteStop(MaskConicTo, "orange", scale) }
func MaskConicToAmber(scale int) ApplyProp   { return maskPaletteStop(MaskConicTo, "amber", scale) }
func MaskConicToYellow(scale int) ApplyProp  { return maskPaletteStop(MaskConicTo, "yellow", scale) }
func MaskConicToLime(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "lime", scale) }
func MaskConicToMint(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "mint", scale) }
func MaskConicToSky(scale int) ApplyProp     { return maskPaletteStop(MaskConicTo, "sky", scale) }
func MaskConicToEmerald(scale int) ApplyProp { return maskPaletteStop(MaskConicTo, "emerald", scale) }
func MaskConicToFuchsia(scale int) ApplyProp { return maskPaletteStop(MaskConicTo, "fuchsia", scale) }
func MaskConicToRose(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "rose", scale) }
func MaskConicToZinc(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "zinc", scale) }
func MaskConicToNeutral(scale int) ApplyProp { return maskPaletteStop(MaskConicTo, "neutral", scale) }
func MaskConicToStone(scale int) ApplyProp   { return maskPaletteStop(MaskConicTo, "stone", scale) }
func MaskConicToMist(scale int) ApplyProp    { return maskPaletteStop(MaskConicTo, "mist", scale) }
func MaskConicToTaupe(scale int) ApplyProp   { return maskPaletteStop(MaskConicTo, "taupe", scale) }
func MaskConicToGrayAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "gray-alpha", scale)
}
func MaskConicToMauveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "mauve-alpha", scale)
}
func MaskConicToSlateAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "slate-alpha", scale)
}
func MaskConicToSageAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "sage-alpha", scale)
}
func MaskConicToOliveAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "olive-alpha", scale)
}
func MaskConicToSandAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "sand-alpha", scale)
}
func MaskConicToTomatoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "tomato-alpha", scale)
}
func MaskConicToRedAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "red-alpha", scale)
}
func MaskConicToRubyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "ruby-alpha", scale)
}
func MaskConicToCrimsonAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "crimson-alpha", scale)
}
func MaskConicToPinkAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "pink-alpha", scale)
}
func MaskConicToPlumAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "plum-alpha", scale)
}
func MaskConicToPurpleAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "purple-alpha", scale)
}
func MaskConicToVioletAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "violet-alpha", scale)
}
func MaskConicToIrisAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "iris-alpha", scale)
}
func MaskConicToIndigoAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "indigo-alpha", scale)
}
func MaskConicToBlueAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "blue-alpha", scale)
}
func MaskConicToCyanAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "cyan-alpha", scale)
}
func MaskConicToTealAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "teal-alpha", scale)
}
func MaskConicToJadeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "jade-alpha", scale)
}
func MaskConicToGreenAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "green-alpha", scale)
}
func MaskConicToGrassAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "grass-alpha", scale)
}
func MaskConicToBronzeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "bronze-alpha", scale)
}
func MaskConicToGoldAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "gold-alpha", scale)
}
func MaskConicToBrownAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "brown-alpha", scale)
}
func MaskConicToOrangeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "orange-alpha", scale)
}
func MaskConicToAmberAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "amber-alpha", scale)
}
func MaskConicToYellowAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "yellow-alpha", scale)
}
func MaskConicToLimeAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "lime-alpha", scale)
}
func MaskConicToMintAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "mint-alpha", scale)
}
func MaskConicToSkyAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "sky-alpha", scale)
}
func MaskConicToBlackAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "black-alpha", scale)
}
func MaskConicToWhiteAlpha(scale int) ApplyProp {
	return maskPaletteStop(MaskConicTo, "white-alpha", scale)
}
