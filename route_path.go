package gomix

import (
	"errors"
	"fmt"
	"strings"
)

// pathVariable is a variable of a route's pattern, such as {slug} or
// {id:[0-9]+}: its name, and where it starts and ends in the pattern.
type pathVariable struct {
	name       string
	start, end int
}

// pathVariables finds the variables of pattern. A variable's pattern may
// hold braces of its own, as {code:[a-z]{3}} does, so braces are counted.
func pathVariables(pattern string) ([]pathVariable, error) {
	var variables []pathVariable
	seen := map[string]bool{}
	for index := 0; index < len(pattern); index++ {
		switch pattern[index] {
		case '}':
			return nil, fmt.Errorf("a } at %d closes no variable", index)
		case '{':
			depth := 0
			end := -1
			for scan := index; scan < len(pattern); scan++ {
				if pattern[scan] == '{' {
					depth++
				} else if pattern[scan] == '}' {
					depth--
					if depth == 0 {
						end = scan + 1
						break
					}
				}
			}
			if end < 0 {
				return nil, errors.New("a variable is not closed")
			}
			name, _, _ := strings.Cut(pattern[index+1:end-1], ":")
			if name == "" {
				return nil, fmt.Errorf("the variable at %d has no name", index)
			}
			if seen[name] {
				return nil, fmt.Errorf("the variable %s comes twice", name)
			}
			seen[name] = true
			variables = append(variables, pathVariable{name: name, start: index, end: end})
			index = end - 1
		}
	}
	return variables, nil
}
