package box

import "github.com/raitucarp/gomix/components/ui"

// recipe marks a box with the gomix-box class. A box has no default look:
// it is styled by the utilities it is given. Apps can extend it.
var recipe = ui.NewRecipe("box")
