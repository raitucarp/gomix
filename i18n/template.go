package i18n

import (
	"fmt"
	"strings"
)

// template is a message's text, split into literal runs and placeholders.
type template []templatePart

// templatePart is a literal run of text, or a placeholder when name is set.
type templatePart struct {
	literal string
	name    string
	number  bool
}

// numberKind marks a placeholder that holds a whole number.
const numberKind = "number"

// parseTemplate splits text at its placeholders: {name} for text,
// {name:number} for a whole number, and {{ and }} for braces.
func parseTemplate(text string) (template, error) {
	var parts template
	var literal strings.Builder
	flush := func() {
		if literal.Len() > 0 {
			parts = append(parts, templatePart{literal: literal.String()})
			literal.Reset()
		}
	}
	for index := 0; index < len(text); index++ {
		switch character := text[index]; {
		case character == '{' && strings.HasPrefix(text[index:], "{{"):
			literal.WriteByte('{')
			index++
		case character == '}' && strings.HasPrefix(text[index:], "}}"):
			literal.WriteByte('}')
			index++
		case character == '{':
			end := strings.IndexByte(text[index:], '}')
			if end < 0 {
				return nil, fmt.Errorf("an unclosed { in %q", text)
			}
			name, kind, typed := strings.Cut(text[index+1:index+end], ":")
			if !isName(name) || (typed && kind != numberKind) {
				return nil, fmt.Errorf("a placeholder in %q is not {name} or {name:number}", text)
			}
			flush()
			parts = append(parts, templatePart{name: name, number: typed})
			index += end
		case character == '}':
			return nil, fmt.Errorf("a } with no { in %q; write }} for a brace", text)
		default:
			literal.WriteByte(character)
		}
	}
	flush()
	return parts, nil
}

// isName reports whether a placeholder's name can name a Go parameter:
// a letter, then letters and digits.
func isName(name string) bool {
	if name == "" {
		return false
	}
	for index, character := range name {
		letter := character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z'
		digit := character >= '0' && character <= '9'
		if !letter && (index == 0 || !digit) {
			return false
		}
	}
	return true
}

// say writes the template with its arguments.
func (parts template) say(arguments map[string]Argument) string {
	var out strings.Builder
	for _, part := range parts {
		if part.name == "" {
			out.WriteString(part.literal)
			continue
		}
		out.WriteString(arguments[part.name].String())
	}
	return out.String()
}
