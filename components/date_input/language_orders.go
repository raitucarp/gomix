package dateinput

import "github.com/raitucarp/gomix/i18n"

// britishEnglish is English as written in the United Kingdom, day first.
const britishEnglish i18n.Language = "en-GB"

// languageOrders are how the languages gomix speaks write a date in
// numbers, as the Unicode CLDR has it: the order of the day, month and
// year, the text between them and the text after the last. English comes
// first.
var languageOrders = []languageOrder{
	{i18n.English, MonthDayYear, "/", ""},
	{britishEnglish, DayMonthYear, "/", ""},
	{i18n.Indonesian, DayMonthYear, "/", ""},
	{i18n.Malay, DayMonthYear, "/", ""},
	{i18n.Javanese, DayMonthYear, "-", ""},
	{i18n.ChineseSimplified, YearMonthDay, "/", ""},
	{i18n.ChineseTraditional, YearMonthDay, "/", ""},
	{i18n.Japanese, YearMonthDay, "/", ""},
	{i18n.Korean, YearMonthDay, ". ", "."},
	{i18n.Vietnamese, DayMonthYear, "/", ""},
	{i18n.Thai, DayMonthYear, "/", ""},
	{i18n.Filipino, MonthDayYear, "/", ""},
	{i18n.Hindi, DayMonthYear, "/", ""},
	{i18n.Bengali, DayMonthYear, "/", ""},
	{i18n.Urdu, DayMonthYear, "/", ""},
	{i18n.Tamil, DayMonthYear, "/", ""},
	{i18n.Telugu, DayMonthYear, "-", ""},
	{i18n.Marathi, DayMonthYear, "/", ""},
	{i18n.Arabic, DayMonthYear, "/", ""},
	{i18n.Hebrew, DayMonthYear, ".", ""},
	{i18n.Persian, YearMonthDay, "/", ""},
	{i18n.Turkish, DayMonthYear, ".", ""},
	{i18n.Russian, DayMonthYear, ".", ""},
	{i18n.Ukrainian, DayMonthYear, ".", ""},
	{i18n.Polish, DayMonthYear, ".", ""},
	{i18n.Czech, DayMonthYear, ". ", ""},
	{i18n.German, DayMonthYear, ".", ""},
	{i18n.Dutch, DayMonthYear, "-", ""},
	{i18n.French, DayMonthYear, "/", ""},
	{i18n.Spanish, DayMonthYear, "/", ""},
	{i18n.PortugueseBrazil, DayMonthYear, "/", ""},
	{i18n.PortuguesePortugal, DayMonthYear, "/", ""},
	{i18n.Italian, DayMonthYear, "/", ""},
	{i18n.Swedish, YearMonthDay, "-", ""},
	{i18n.Danish, DayMonthYear, ".", ""},
	{i18n.Norwegian, DayMonthYear, ".", ""},
	{i18n.Finnish, DayMonthYear, ".", ""},
	{i18n.Greek, DayMonthYear, "/", ""},
	{i18n.Romanian, DayMonthYear, ".", ""},
	{i18n.Hungarian, YearMonthDay, ". ", "."},
	{i18n.Swahili, DayMonthYear, "/", ""},
}
