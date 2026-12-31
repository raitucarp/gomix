package main

import "strings"

// callWidth is the widest a line of example source may be before its
// calls are broken one argument a line.
const callWidth = 64

// layOutCall lays out a Go expression the way gofmt keeps a long call
// readable: a call wider than callWidth gets each argument on a line of
// its own, indented by a tab, and the same is done inside each argument.
// depth is the indentation the expression starts at.
func layOutCall(source string, depth int) string {
	if len(source)+depth*2 <= callWidth {
		return source
	}
	var builder strings.Builder
	rest := source
	for rest != "" {
		open := topLevelParenthesis(rest)
		if open < 0 {
			builder.WriteString(rest)
			break
		}
		close := matchingParenthesis(rest, open)
		if close < 0 {
			builder.WriteString(rest)
			break
		}
		written := builder.String()
		column := len(written) - strings.LastIndex(written, "\n") - 1 + depth*2
		builder.WriteString(rest[:open+1])
		arguments := splitArguments(rest[open+1 : close])
		if len(arguments) == 0 || column+len(rest[:close+1]) <= callWidth {
			builder.WriteString(rest[open+1 : close+1])
		} else {
			indent := strings.Repeat("\t", depth+1)
			builder.WriteString("\n")
			for _, argument := range arguments {
				builder.WriteString(indent + layOutCall(strings.TrimSpace(argument), depth+1) + ",\n")
			}
			builder.WriteString(strings.Repeat("\t", depth) + ")")
		}
		rest = rest[close+1:]
	}
	return builder.String()
}

// topLevelParenthesis finds the first parenthesis outside a string.
func topLevelParenthesis(source string) int {
	inString := false
	for index := 0; index < len(source); index++ {
		switch {
		case source[index] == '\\' && inString:
			index++
		case source[index] == '"':
			inString = !inString
		case source[index] == '(' && !inString:
			return index
		}
	}
	return -1
}

// matchingParenthesis finds the parenthesis that closes the one at open.
func matchingParenthesis(source string, open int) int {
	depth := 0
	inString := false
	for index := open; index < len(source); index++ {
		switch {
		case source[index] == '\\' && inString:
			index++
		case source[index] == '"':
			inString = !inString
		case inString:
		case source[index] == '(':
			depth++
		case source[index] == ')':
			depth--
			if depth == 0 {
				return index
			}
		}
	}
	return -1
}

// splitArguments splits a call's arguments at the commas outside strings
// and nested calls.
func splitArguments(source string) []string {
	var arguments []string
	depth := 0
	inString := false
	start := 0
	for index := 0; index < len(source); index++ {
		switch {
		case source[index] == '\\' && inString:
			index++
		case source[index] == '"':
			inString = !inString
		case inString:
		case source[index] == '(':
			depth++
		case source[index] == ')':
			depth--
		case source[index] == ',' && depth == 0:
			arguments = append(arguments, source[start:index])
			start = index + 1
		}
	}
	if strings.TrimSpace(source[start:]) != "" {
		arguments = append(arguments, source[start:])
	}
	return arguments
}
