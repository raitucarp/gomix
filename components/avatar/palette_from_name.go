package avatar

import (
	"github.com/raitucarp/gomix/components/ui"
	"hash/fnv"
)

// namePalettes are the palettes PaletteFromName chooses from.
var namePalettes = []ui.Palette{ui.PaletteRed, ui.PaletteOrange, ui.PaletteYellow, ui.PaletteGreen, ui.PaletteTeal, ui.PaletteBlue, ui.PaletteCyan, ui.PalettePurple, ui.PalettePink}

// paletteOf picks a palette for name, the same one every time.
func paletteOf(name string) ui.Palette {
	hash := fnv.New32a()
	hash.Write([]byte(name))
	return namePalettes[hash.Sum32()%uint32(len(namePalettes))]
}
