package dashboard

// activityTime is the part of the activity list that says when it was
// updated.
const activityTime = "time"

// activityRecipe styles the activity list. The list is also sent alone, as
// a fragment, and a fragment carries no utility styles of its own: those
// are collected into the CSS of a whole page. A recipe's classes are on
// the elements themselves, and its CSS is in the page that first showed
// the list, so the fresh list looks the same.
var activityRecipe = NewRecipe("activity",
	RecipeBase(
		RootStyle(ListNone(), CssFlex(), FlexCol(), Gap(2), TextSm(), Mb(4)),
		PartStyle(activityTime, TextXs(), TextColor(TokenFgMuted)),
	),
)
