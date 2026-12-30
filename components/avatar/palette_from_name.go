package avatar

import "hash/fnv"

// namePalettes are the palettes PaletteFromName chooses from.
var namePalettes = []Palette{PaletteRed, PaletteOrange, PaletteYellow, PaletteGreen, PaletteTeal, PaletteBlue, PaletteCyan, PalettePurple, PalettePink}

// paletteOf picks a palette for name, the same one every time.
func paletteOf(name string) Palette {
	hash := fnv.New32a()
	hash.Write([]byte(name))
	return namePalettes[hash.Sum32()%uint32(len(namePalettes))]
}
