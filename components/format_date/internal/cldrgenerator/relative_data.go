package main

import "strings"

// relativeUnits are the units of relative times, as the CLDR names their
// fields and as the generated code names them.
var relativeUnits = []struct{ field, expression string }{
	{"second", "unitSecond"},
	{"minute", "unitMinute"},
	{"hour", "unitHour"},
	{"day", "unitDay"},
	{"week", "unitWeek"},
	{"month", "unitMonth"},
	{"year", "unitYear"},
}

// pluralCategories are the plural categories of the CLDR, in its order,
// with the names the generated code gives them.
var pluralCategories = []struct{ key, expression string }{
	{"zero", "i18n.PluralZero"},
	{"one", "i18n.PluralOne"},
	{"two", "i18n.PluralTwo"},
	{"few", "i18n.PluralFew"},
	{"many", "i18n.PluralMany"},
	{"other", "i18n.PluralOther"},
}

// wordOffsets are the offsets the CLDR may have a word for, such as -2
// for the day before yesterday.
var wordOffsets = []string{"-2", "-1", "0", "1", "2"}

// languageRelative is how a language writes relative times, by unit.
type languageRelative struct {
	language language
	units    map[string]relativeUnit
}

// relativeUnit is how a language writes a time some units away: the
// patterns of the future and of the past by plural category, and its words
// by offset.
type relativeUnit struct {
	future map[string]string
	past   map[string]string
	words  map[string]string
}

// dateFieldsFile is the part of a dateFields.json file the generator
// reads.
type dateFieldsFile struct {
	Main map[string]struct {
		Dates struct {
			Fields map[string]map[string]any `json:"fields"`
		} `json:"dates"`
	} `json:"main"`
}

// readRelative reads how language writes relative times.
func readRelative(source *cldrSource, language language) (languageRelative, error) {
	var file dateFieldsFile
	if err := source.read("cldr-dates-full/main/"+language.cldr+"/dateFields.json", &file); err != nil {
		return languageRelative{}, err
	}
	fields := file.Main[language.cldr].Dates.Fields
	relative := languageRelative{language: language, units: map[string]relativeUnit{}}
	for _, unit := range relativeUnits {
		field := fields[unit.field]
		read := relativeUnit{future: forms(field["relativeTime-type-future"]), past: forms(field["relativeTime-type-past"]), words: map[string]string{}}
		for _, offset := range wordOffsets {
			if word, found := field["relative-type-"+offset].(string); found {
				read.words[offset] = word
			}
		}
		relative.units[unit.field] = read
	}
	return relative, nil
}

// forms are the patterns of a relativeTime object by plural category.
func forms(patterns any) map[string]string {
	read := map[string]string{}
	object, _ := patterns.(map[string]any)
	for key, pattern := range object {
		if text, isText := pattern.(string); isText {
			read[strings.TrimPrefix(key, "relativeTimePattern-count-")] = text
		}
	}
	return read
}
