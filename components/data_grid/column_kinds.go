package data_grid

import (
	"cmp"
	"strconv"
	"strings"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/badge"
	formatdate "github.com/raitucarp/gomix/components/format_date"
	formatnumber "github.com/raitucarp/gomix/components/format_number"
	"github.com/raitucarp/gomix/element"
)

// dateLayout is how a date filter writes its day, as a date input sends it.
const dateLayout = time.DateOnly

// TextColumn is a column of words, value of each row. Its filter keeps the
// rows whose words contain the filter's, whatever their case.
func TextColumn[Row any](key string, label string, value func(row Row) string) *Column[Row] {
	return &Column[Row]{
		key: key, label: label, kind: KindText,
		render: func(row Row) components.IsComponent { return element.Text(value(row)) },
		compare: func(first Row, second Row) int {
			return strings.Compare(strings.ToLower(value(first)), strings.ToLower(value(second)))
		},
		matches: func(row Row, filter string) bool {
			return strings.Contains(strings.ToLower(value(row)), strings.ToLower(strings.TrimSpace(filter)))
		},
	}
}

// NumberColumn is a column of numbers, value of each row, formatted in the
// page's language. format, when given, adjusts each number's format, such
// as giving it a currency. Its filter keeps the rows holding the number.
func NumberColumn[Row any](key string, label string, value func(row Row) float64, format ...func(number *formatnumber.RootComponent) *formatnumber.RootComponent) *Column[Row] {
	return &Column[Row]{
		key: key, label: label, kind: KindNumber,
		render: func(row Row) components.IsComponent {
			number := formatnumber.Root(value(row)).Tabular()
			for _, adjust := range format {
				number = adjust(number)
			}
			return number
		},
		compare: func(first Row, second Row) int { return cmp.Compare(value(first), value(second)) },
		matches: func(row Row, filter string) bool {
			number, err := strconv.ParseFloat(strings.TrimSpace(filter), 64)
			return err == nil && number == value(row)
		},
	}
}

// DateColumn is a column of dates, value of each row, formatted in the
// page's language. format, when given, adjusts each date's format, such as
// its style. Its filter keeps the rows of one day.
func DateColumn[Row any](key string, label string, value func(row Row) time.Time, format ...func(date *formatdate.RootComponent) *formatdate.RootComponent) *Column[Row] {
	return &Column[Row]{
		key: key, label: label, kind: KindDate,
		render: func(row Row) components.IsComponent {
			date := formatdate.Root(value(row))
			for _, adjust := range format {
				date = adjust(date)
			}
			return date
		},
		compare: func(first Row, second Row) int { return value(first).Compare(value(second)) },
		matches: func(row Row, filter string) bool {
			return value(row).Format(dateLayout) == strings.TrimSpace(filter)
		},
	}
}

// BadgeColumn is a column of a few values, value of each row, each drawn as
// a badge. Options lists the values for its filter, and Palette colours
// each badge by its value.
func BadgeColumn[Row any](key string, label string, value func(row Row) string) *Column[Row] {
	column := &Column[Row]{key: key, label: label, kind: KindBadge}
	column.render = func(row Row) components.IsComponent {
		text := value(row)
		drawn := badge.Root(element.Text(text))
		if column.palette != nil {
			drawn.Palette(column.palette(text))
		}
		return drawn
	}
	column.compare = func(first Row, second Row) int { return strings.Compare(value(first), value(second)) }
	column.matches = func(row Row, filter string) bool { return value(row) == filter }
	return column
}

// CustomColumn is a column that draws each row with render, such as a row's
// actions. It cannot be sorted or filtered.
func CustomColumn[Row any](key string, label string, render func(row Row) components.IsComponent) *Column[Row] {
	return &Column[Row]{key: key, label: label, kind: KindCustom, render: render}
}
