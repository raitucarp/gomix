package icon

import (
	"strconv"
	"strings"
	"unicode"
)

// galleryBudget is about how much icon markup one gallery page holds, in
// bytes, which keeps every page well under 3 MB.
const galleryBudget = 2_500_000

// cellMarkup is about how much markup a gallery cell adds around an icon's
// SVG and name, in bytes.
const cellMarkup = 200

// galleryPart is a run of a set's icons shown on one page.
type galleryPart struct {
	// Label names the part by the first letters of its icons, as in "A–C"
	// or "S, part 2 of 3"; it is empty when the whole set fits one page.
	Label string
	// Slug is the part's path below its set's page.
	Slug  string
	Icons []GalleryIcon
}

// letterGroup is the icons whose names start with one letter, after the
// set's prefix.
type letterGroup struct {
	letter string
	icons  []GalleryIcon
	bytes  int
}

// splitGallery cuts a set's icons into parts that each fit the budget,
// between first letters where it can. A set that fits one page is one part
// with no label.
func splitGallery(list iconList, prefix string) []galleryPart {
	if len(list.icons) == 0 {
		return nil
	}
	average := list.markupBytes / len(list.icons)
	estimate := func(icon GalleryIcon) int { return average + cellMarkup + 2*len(icon.Name) }

	total := 0
	for _, icon := range list.icons {
		total += estimate(icon)
	}
	if total <= galleryBudget {
		return []galleryPart{{Icons: list.icons}}
	}

	var groups []letterGroup
	for _, icon := range list.icons {
		letter := firstLetter(icon.Name, prefix)
		if len(groups) == 0 || groups[len(groups)-1].letter != letter {
			groups = append(groups, letterGroup{letter: letter})
		}
		last := &groups[len(groups)-1]
		last.icons = append(last.icons, icon)
		last.bytes += estimate(icon)
	}

	var parts []galleryPart
	var pending []letterGroup
	pendingBytes := 0
	flush := func() {
		if len(pending) == 0 {
			return
		}
		part := galleryPart{Label: pending[0].letter}
		if len(pending) > 1 {
			first, _, _ := strings.Cut(pending[0].letter, "–")
			last := pending[len(pending)-1].letter
			if _, end, isRange := strings.Cut(last, "–"); isRange {
				last = end
			}
			part.Label = first + "–" + last
		}
		part.Slug = slugOf(part.Label)
		for _, group := range pending {
			part.Icons = append(part.Icons, group.icons...)
		}
		parts = append(parts, part)
		pending, pendingBytes = nil, 0
	}
	for _, group := range groups {
		if group.bytes > galleryBudget {
			flush()
			parts = append(parts, splitLetter(group)...)
			continue
		}
		if pendingBytes+group.bytes > galleryBudget {
			flush()
		}
		pending = append(pending, group)
		pendingBytes += group.bytes
	}
	flush()
	return parts
}

// splitLetter cuts a letter whose icons do not fit one page into parts of
// equal length.
func splitLetter(group letterGroup) []galleryPart {
	count := (group.bytes + galleryBudget - 1) / galleryBudget
	size := (len(group.icons) + count - 1) / count
	var parts []galleryPart
	for index := 0; index < count; index++ {
		start, end := index*size, min((index+1)*size, len(group.icons))
		ordinal := strconv.Itoa(index + 1)
		parts = append(parts, galleryPart{
			Label: group.letter + ", part " + ordinal + " of " + strconv.Itoa(count),
			Slug:  slugOf(group.letter) + "-" + ordinal,
			Icons: group.icons[start:end],
		})
	}
	return parts
}

// firstLetter is the letter an icon is filed under: the first letter of
// its name after the set's prefix, in upper case; names starting with a
// digit are filed together under "0–9".
func firstLetter(name string, prefix string) string {
	for _, letter := range strings.TrimPrefix(name, prefix) {
		if unicode.IsDigit(letter) {
			return "0–9"
		}
		return string(unicode.ToUpper(letter))
	}
	return "?"
}

// slugOf turns a label into a path segment: "A–C" becomes "a-c".
func slugOf(label string) string {
	return strings.ToLower(strings.NewReplacer("–", "-", ", part ", "-", " of ", "-", " ", "-").Replace(label))
}
