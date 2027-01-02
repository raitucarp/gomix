package alias

import "go/ast"

// typeLookup finds the declaration of a named type, qualified by the name of
// an import or not: the type expression the name stands for, and the lookup
// that resolves the names inside that expression. Both are nil when the name
// is not a type it knows.
type typeLookup func(qualifier, name string) (ast.Expr, typeLookup)

// maximumTypeDepth bounds how many named types literalShape follows, so a
// chain of definitions that loops back on itself ends.
const maximumTypeDepth = 16

// literalShape follows a composite literal's type through the named types it
// refers to until it reaches a struct, map, array or slice type, and returns
// that type with the lookup for the names inside it. It returns nil when the
// type cannot be followed from source alone: a type parameter, or a name no
// lookup knows.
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
			typeExpression, lookup = lookup("", expression.Name)
		case *ast.SelectorExpr:
			qualifier, qualified := expression.X.(*ast.Ident)
			if lookup == nil || !qualified {
				return nil, nil
			}
			typeExpression, lookup = lookup(qualifier.Name, expression.Sel.Name)
		case *ast.StructType, *ast.MapType, *ast.ArrayType:
			return typeExpression, lookup
		default:
			return nil, nil
		}
	}
	return nil, nil
}

// aliasedTypes looks up the types of the scanned packages by the alias the
// file gives them, and the names inside each through the package and the
// file that declare it, so the target's literals of aliased struct types are
// recognised. imported finds the types the scanned packages do not alias.
func aliasedTypes(symbols []*symbol, imported *importedTypes) typeLookup {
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
	var declaredBy func(declaration *symbol) typeLookup
	declaredBy = func(declaration *symbol) typeLookup {
		return func(qualifier, name string) (ast.Expr, typeLookup) {
			if qualifier != "" {
				if importPath, known := declaration.imports[qualifier]; known {
					return imported.find(importPath, name)
				}
				return nil, nil
			}
			if s, found := byPackage[declaration.pkg.ImportPath][name]; found {
				return s.spec.Type, declaredBy(s)
			}
			return imported.find(declaration.pkg.ImportPath, name)
		}
	}
	return func(qualifier, name string) (ast.Expr, typeLookup) {
		if s, found := byAlias[name]; found && qualifier == "" {
			return s.spec.Type, declaredBy(s)
		}
		return nil, nil
	}
}
