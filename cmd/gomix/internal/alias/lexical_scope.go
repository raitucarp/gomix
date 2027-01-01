package alias

import "go/ast"

// lexicalScope is one block of a function and the names declared in it:
// parameters, results, type parameters, local variables, constants and
// types. A local type keeps its type expression, so a composite literal of
// that type can tell field names from keys; every other name maps to nil.
type lexicalScope struct {
	outer *lexicalScope
	names map[string]ast.Expr
}

// declare adds a name to the scope. The blank identifier declares nothing.
func (scope *lexicalScope) declare(name string, typeExpression ast.Expr) {
	if name == "_" {
		return
	}
	if scope.names == nil {
		scope.names = map[string]ast.Expr{}
	}
	scope.names[name] = typeExpression
}

// find looks a name up from this scope outwards and reports whether a block
// declares it, with its type expression when the name is a local type. A nil
// scope is the package level, where find declares nothing.
func (scope *lexicalScope) find(name string) (ast.Expr, bool) {
	for ; scope != nil; scope = scope.outer {
		if typeExpression, declared := scope.names[name]; declared {
			return typeExpression, true
		}
	}
	return nil, false
}
