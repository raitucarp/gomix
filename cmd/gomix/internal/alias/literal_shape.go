package alias

import "go/ast"

// typeLookup finds the declaration of a named type: the type expression the
// name stands for, and the lookup that resolves the names inside that
// expression. Both are nil when the name is not a type it knows.
type typeLookup func(name string) (ast.Expr, typeLookup)

// maximumTypeDepth bounds how many named types literalShape follows, so a
// chain of definitions that loops back on itself ends.
const maximumTypeDepth = 16

// literalShape follows a composite literal's type through the named types it
// refers to until it reaches a struct, map, array or slice type, and returns
// that type with the lookup for the names inside it. It returns nil when the
// type cannot be followed from source alone: a qualified name, a type
// parameter, or a name no lookup knows.
func literalShape(typeExpression ast.Expr, lookup typeLookup) (ast.Expr, typeLookup) {
	for range maximumTypeDepth {
		switch expression := typeExpression.(type) {
		case *ast.ParenExpr:
			typeExpression = expression.X
		case *ast.IndexExpr:
			typeExpression = expression.X // an instance of a generic type
		case *ast.IndexListExpr:
			typeExpression = expression.X
		case *ast.Ident:
			if lookup == nil {
				return nil, nil
			}
			typeExpression, lookup = lookup(expression.Name)
		case *ast.StructType, *ast.MapType, *ast.ArrayType:
			return typeExpression, lookup
		default:
			return nil, nil
		}
	}
	return nil, nil
}

// aliasedTypes looks up the types of the scanned packages by the alias the
// file gives them, and the names inside each by the package that declares
// them, so the target's literals of aliased struct types are recognised.
func aliasedTypes(symbols []*symbol) typeLookup {
	byAlias := map[string]*symbol{}
	byPackage := map[string]map[string]*symbol{}
	for _, s := range symbols {
		if s.kind != kindType || s.spec == nil {
			continue
		}
		byAlias[s.alias] = s
		if byPackage[s.pkg.ImportPath] == nil {
			byPackage[s.pkg.ImportPath] = map[string]*symbol{}
		}
		byPackage[s.pkg.ImportPath][s.name] = s
	}
	var inPackage func(importPath string) typeLookup
	inPackage = func(importPath string) typeLookup {
		return func(name string) (ast.Expr, typeLookup) {
			if s, found := byPackage[importPath][name]; found {
				return s.spec.Type, inPackage(importPath)
			}
			return nil, nil
		}
	}
	return func(name string) (ast.Expr, typeLookup) {
		if s, found := byAlias[name]; found {
			return s.spec.Type, inPackage(s.pkg.ImportPath)
		}
		return nil, nil
	}
}
