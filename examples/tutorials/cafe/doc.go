// Package cafe is the finished code of the multilingual site tutorial: a
// café's pages in English, Indonesian and Japanese, each at its own
// address, with a language switcher and prices written the way each
// language writes numbers.
package cafe

//go:generate go run github.com/raitucarp/gomix/cmd/gomix messages
//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=i18n,icons,icons/lucide -tidy=false
