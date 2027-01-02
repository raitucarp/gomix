package alias

import (
	"go/ast"
	"go/token"
)

// freeNames walks a package's files and records every identifier that no
// block of the code declares, which is every name that can only come from
// the package level: its own declarations, the universe, or the alias file.
//
// Names that never refer to a package-level name are passed over: the
// selected name of value.Member, the field names of struct types and keyed
// struct literals, the method names of interfaces and declarations, labels,
// and the names of parameters, results, type parameters and local variables,
// constants and types wherever they are in scope.
type freeNames struct {
	used  map[string]bool
	scope *lexicalScope
	// packageTypes holds the type expression of each type the package
	// declares at the package level, with the imports of its file.
	packageTypes map[string]importedType
	// aliased finds the types the alias file can name; nil knows none.
	aliased typeLookup
	// imported finds the types of imported packages; nil knows none.
	imported *importedTypes
	// names holds the name of each package by import path.
	names map[string]string
	// imports maps the import names of the file being walked to their
	// import paths.
	imports map[string]string
}

func (walker *freeNames) open() { walker.scope = &lexicalScope{outer: walker.scope} }

func (walker *freeNames) close() { walker.scope = walker.scope.outer }

// use records an identifier unless a block declares it.
func (walker *freeNames) use(identifier *ast.Ident) {
	if _, declared := walker.scope.find(identifier.Name); !declared {
		walker.used[identifier.Name] = true
	}
}

// declareNames declares each identifier in the current block.
func (walker *freeNames) declareNames(identifiers []*ast.Ident) {
	for _, identifier := range identifiers {
		walker.scope.declare(identifier.Name, nil)
	}
}

// lookup resolves type names as seen from the current block.
func (walker *freeNames) lookup() typeLookup { return walker.lookupFrom(walker.scope, walker.imports) }

// lookupFrom resolves type names as seen from a block, nil being the package
// level, of a file with those imports: a qualified name in the package its
// import names, unless a block declares the qualifier; any other name among
// the local types first, then the package's types, then the aliased ones.
func (walker *freeNames) lookupFrom(scope *lexicalScope, imports map[string]string) typeLookup {
	return func(qualifier, name string) (ast.Expr, typeLookup) {
		if qualifier != "" {
			if _, shadowed := scope.find(qualifier); shadowed {
				return nil, nil
			}
			if importPath, known := imports[qualifier]; known {
				return walker.imported.find(importPath, name)
			}
			return nil, nil
		}
		if typeExpression, declared := scope.find(name); declared {
			if typeExpression == nil {
				return nil, nil // a local variable or constant, not a type
			}
			return typeExpression, walker.lookupFrom(scope, imports)
		}
		if declared, found := walker.packageTypes[name]; found {
			return declared.expression, walker.lookupFrom(nil, declared.imports)
		}
		if walker.aliased == nil {
			return nil, nil
		}
		return walker.aliased("", name)
	}
}

// file walks the declarations of one file. Imports declare nothing the
// alias file could provide.
func (walker *freeNames) file(file *ast.File) {
	walker.imports = fileImports(file, walker.names)
	for _, declaration := range file.Decls {
		switch declaration := declaration.(type) {
		case *ast.FuncDecl:
			walker.function(declaration)
		case *ast.GenDecl:
			if declaration.Tok != token.IMPORT {
				walker.packageDeclaration(declaration)
			}
		}
	}
}

// packageDeclaration walks the types and values of a package-level var,
// const or type declaration, leaving out the names it declares.
func (walker *freeNames) packageDeclaration(declaration *ast.GenDecl) {
	for _, specification := range declaration.Specs {
		switch specification := specification.(type) {
		case *ast.ValueSpec:
			walker.expression(specification.Type)
			walker.expressions(specification.Values)
		case *ast.TypeSpec:
			walker.open()
			walker.typeParameters(specification.TypeParams)
			walker.expression(specification.Type)
			walker.close()
		}
	}
}

// function walks a function declaration. Its receiver, type parameters,
// parameters and results are in scope throughout its signature and body.
func (walker *freeNames) function(declaration *ast.FuncDecl) {
	walker.open()
	defer walker.close()
	if declaration.Recv != nil {
		for _, field := range declaration.Recv.List {
			walker.receiverType(field.Type)
		}
	}
	walker.typeParameters(declaration.Type.TypeParams)
	walker.signature(declaration.Type)
	if declaration.Recv != nil {
		for _, field := range declaration.Recv.List {
			walker.declareNames(field.Names)
		}
	}
	if declaration.Body != nil {
		walker.statements(declaration.Body.List)
	}
}

// receiverType walks a receiver's type, whose bracketed names declare the
// type parameters of a method on a generic type: (list *List[Item]).
func (walker *freeNames) receiverType(typeExpression ast.Expr) {
	if star, isPointer := typeExpression.(*ast.StarExpr); isPointer {
		typeExpression = star.X
	}
	var parameters []ast.Expr
	switch generic := typeExpression.(type) {
	case *ast.IndexExpr:
		typeExpression, parameters = generic.X, []ast.Expr{generic.Index}
	case *ast.IndexListExpr:
		typeExpression, parameters = generic.X, generic.Indices
	}
	for _, parameter := range parameters {
		if identifier, isName := parameter.(*ast.Ident); isName {
			walker.scope.declare(identifier.Name, nil)
		}
	}
	walker.expression(typeExpression)
}

// typeParameters declares type parameters, then walks their constraints,
// which may refer to one another.
func (walker *freeNames) typeParameters(parameters *ast.FieldList) {
	if parameters == nil {
		return
	}
	for _, field := range parameters.List {
		walker.declareNames(field.Names)
	}
	walker.fieldTypes(parameters)
}

// signature walks the parameter and result types of a function that has a
// body, then declares the parameter and result names for it.
func (walker *freeNames) signature(function *ast.FuncType) {
	walker.fieldTypes(function.Params)
	walker.fieldTypes(function.Results)
	for _, list := range []*ast.FieldList{function.Params, function.Results} {
		if list == nil {
			continue
		}
		for _, field := range list.List {
			walker.declareNames(field.Names)
		}
	}
}

// fieldTypes walks the types of a field list and never its names.
func (walker *freeNames) fieldTypes(list *ast.FieldList) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		walker.expression(field.Type)
	}
}

func (walker *freeNames) expressions(expressions []ast.Expr) {
	for _, expression := range expressions {
		walker.expression(expression)
	}
}

// expression walks an expression or a type.
func (walker *freeNames) expression(expression ast.Expr) {
	if expression == nil {
		return
	}
	walker.node(expression)
}

// node walks the expressions inside a node that holds no statements of its
// own except inside function literals.
func (walker *freeNames) node(node ast.Node) {
	ast.Inspect(node, func(inner ast.Node) bool {
		switch inner := inner.(type) {
		case *ast.Ident:
			walker.use(inner)
		case *ast.SelectorExpr:
			walker.expression(inner.X)
		case *ast.FuncLit:
			walker.open()
			walker.signature(inner.Type)
			walker.statements(inner.Body.List)
			walker.close()
		case *ast.CompositeLit:
			walker.compositeLiteral(inner, nil, nil)
		case *ast.StructType:
			walker.fieldTypes(inner.Fields)
		case *ast.InterfaceType:
			walker.fieldTypes(inner.Methods)
		case *ast.FuncType:
			walker.fieldTypes(inner.Params)
			walker.fieldTypes(inner.Results)
		default:
			return true
		}
		return false
	})
}

// compositeLiteral walks a composite literal. The keys of a struct literal
// are field names; the keys of a map, array or slice literal, and of a
// literal whose type cannot be followed, are expressions. A literal written
// without its type takes the element type of the literal around it.
func (walker *freeNames) compositeLiteral(literal *ast.CompositeLit, elidedType ast.Expr, elidedLookup typeLookup) {
	typeExpression, lookup := elidedType, elidedLookup
	if literal.Type != nil {
		walker.expression(literal.Type)
		typeExpression, lookup = literal.Type, walker.lookup()
	}
	shape, shapeLookup := literalShape(typeExpression, lookup)
	var keyType, elementType ast.Expr
	_, structLiteral := shape.(*ast.StructType)
	switch shape := shape.(type) {
	case *ast.MapType:
		keyType, elementType = shape.Key, shape.Value
	case *ast.ArrayType:
		elementType = shape.Elt
	}
	for _, element := range literal.Elts {
		if pair, keyed := element.(*ast.KeyValueExpr); keyed {
			if _, fieldName := pair.Key.(*ast.Ident); !structLiteral || !fieldName {
				walker.element(pair.Key, keyType, shapeLookup)
			}
			element = pair.Value
		}
		walker.element(element, elementType, shapeLookup)
	}
}

// element walks one key or value of a composite literal, passing the
// element type to a literal written without it.
func (walker *freeNames) element(element ast.Expr, elementType ast.Expr, lookup typeLookup) {
	literal, isLiteral := element.(*ast.CompositeLit)
	if !isLiteral || literal.Type != nil {
		walker.expression(element)
		return
	}
	if pointer, isPointer := elementType.(*ast.StarExpr); isPointer {
		elementType = pointer.X // {...} in a []*Point stands for &Point{...}
	}
	walker.compositeLiteral(literal, elementType, lookup)
}

func (walker *freeNames) statements(statements []ast.Stmt) {
	for _, statement := range statements {
		walker.statement(statement)
	}
}

// statement walks one statement, opening a block for each statement that
// has its own scope.
func (walker *freeNames) statement(statement ast.Stmt) {
	switch statement := statement.(type) {
	case nil:
	case *ast.BlockStmt:
		walker.open()
		walker.statements(statement.List)
		walker.close()
	case *ast.AssignStmt:
		walker.expressions(statement.Rhs)
		if statement.Tok != token.DEFINE {
			walker.expressions(statement.Lhs)
			return
		}
		for _, target := range statement.Lhs {
			if identifier, isName := target.(*ast.Ident); isName {
				walker.scope.declare(identifier.Name, nil)
			}
		}
	case *ast.DeclStmt:
		walker.localDeclaration(statement.Decl)
	case *ast.LabeledStmt:
		walker.statement(statement.Stmt)
	case *ast.BranchStmt, *ast.EmptyStmt, *ast.BadStmt:
	case *ast.IfStmt:
		walker.open()
		walker.statement(statement.Init)
		walker.expression(statement.Cond)
		walker.statement(statement.Body)
		walker.statement(statement.Else)
		walker.close()
	case *ast.ForStmt:
		walker.open()
		walker.statement(statement.Init)
		walker.expression(statement.Cond)
		walker.statement(statement.Post)
		walker.statement(statement.Body)
		walker.close()
	case *ast.RangeStmt:
		walker.expression(statement.X)
		walker.open()
		for _, target := range []ast.Expr{statement.Key, statement.Value} {
			if target == nil {
				continue
			}
			identifier, isName := target.(*ast.Ident)
			if statement.Tok == token.DEFINE && isName {
				walker.scope.declare(identifier.Name, nil)
			} else {
				walker.expression(target)
			}
		}
		walker.statement(statement.Body)
		walker.close()
	case *ast.SwitchStmt:
		walker.open()
		walker.statement(statement.Init)
		walker.expression(statement.Tag)
		walker.clauses(statement.Body, nil)
		walker.close()
	case *ast.TypeSwitchStmt:
		walker.open()
		walker.statement(statement.Init)
		var bound *ast.Ident
		if assignment, assigns := statement.Assign.(*ast.AssignStmt); assigns {
			walker.expressions(assignment.Rhs)
			if len(assignment.Lhs) == 1 {
				bound, _ = assignment.Lhs[0].(*ast.Ident)
			}
		} else {
			walker.statement(statement.Assign)
		}
		walker.clauses(statement.Body, bound)
		walker.close()
	case *ast.SelectStmt:
		walker.clauses(statement.Body, nil)
	default:
		// Expression, send, increment, return, go and defer statements
		// hold only expressions.
		walker.node(statement)
	}
}

// clauses walks the case clauses of a switch or select statement, each in
// its own block. A type switch binds its variable in every clause.
func (walker *freeNames) clauses(body *ast.BlockStmt, bound *ast.Ident) {
	for _, clause := range body.List {
		walker.open()
		switch clause := clause.(type) {
		case *ast.CaseClause:
			walker.expressions(clause.List)
			if bound != nil {
				walker.scope.declare(bound.Name, nil)
			}
			walker.statements(clause.Body)
		case *ast.CommClause:
			walker.statement(clause.Comm)
			walker.statements(clause.Body)
		}
		walker.close()
	}
}

// localDeclaration walks a var, const or type declaration inside a
// function. A variable or constant is in scope after its declaration; a
// type is in scope within its own definition.
func (walker *freeNames) localDeclaration(declaration ast.Decl) {
	general, isGeneral := declaration.(*ast.GenDecl)
	if !isGeneral {
		return
	}
	for _, specification := range general.Specs {
		switch specification := specification.(type) {
		case *ast.ValueSpec:
			walker.expression(specification.Type)
			walker.expressions(specification.Values)
			walker.declareNames(specification.Names)
		case *ast.TypeSpec:
			walker.scope.declare(specification.Name.Name, specification.Type)
			walker.open()
			walker.typeParameters(specification.TypeParams)
			walker.expression(specification.Type)
			walker.close()
		}
	}
}
