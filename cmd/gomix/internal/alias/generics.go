package alias

import (
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// qualifier rewrites type expressions from a source package so they can be
// used from the alias file.
type qualifier struct {
	sym     *symbol
	pkg     string // alias of the symbol's package in the output
	imports *importSet
	tparams map[string]bool
}

var errUnexported = errors.New("signature uses an unexported type")

func (q *qualifier) expr(e ast.Expr) (ast.Expr, error) {
	switch e := e.(type) {
	case nil:
		return nil, nil
	case *ast.Ident:
		if q.tparams[e.Name] || types.Universe.Lookup(e.Name) != nil {
			return ast.NewIdent(e.Name), nil
		}
		if !e.IsExported() {
			return nil, errUnexported
		}
		return &ast.SelectorExpr{X: ast.NewIdent(q.pkg), Sel: ast.NewIdent(e.Name)}, nil
	case *ast.SelectorExpr:
		x, ok := e.X.(*ast.Ident)
		if !ok {
			return nil, fmt.Errorf("unsupported selector")
		}
		path, ok := q.sym.imports[x.Name]
		if !ok {
			return nil, fmt.Errorf("unknown package %s", x.Name)
		}
		return &ast.SelectorExpr{X: ast.NewIdent(q.imports.use(path)), Sel: ast.NewIdent(e.Sel.Name)}, nil
	case *ast.StarExpr:
		x, err := q.expr(e.X)
		return &ast.StarExpr{X: x}, err
	case *ast.ParenExpr:
		x, err := q.expr(e.X)
		return &ast.ParenExpr{X: x}, err
	case *ast.UnaryExpr:
		x, err := q.expr(e.X)
		return &ast.UnaryExpr{Op: e.Op, X: x}, err
	case *ast.BinaryExpr:
		x, err := q.expr(e.X)
		if err != nil {
			return nil, err
		}
		y, err := q.expr(e.Y)
		return &ast.BinaryExpr{X: x, Op: e.Op, Y: y}, err
	case *ast.Ellipsis:
		x, err := q.expr(e.Elt)
		return &ast.Ellipsis{Elt: x}, err
	case *ast.ArrayType:
		elt, err := q.expr(e.Elt)
		if err != nil {
			return nil, err
		}
		l, err := q.expr(e.Len)
		return &ast.ArrayType{Len: l, Elt: elt}, err
	case *ast.MapType:
		k, err := q.expr(e.Key)
		if err != nil {
			return nil, err
		}
		v, err := q.expr(e.Value)
		return &ast.MapType{Key: k, Value: v}, err
	case *ast.ChanType:
		v, err := q.expr(e.Value)
		return &ast.ChanType{Dir: e.Dir, Value: v}, err
	case *ast.FuncType:
		params, err := q.fields(e.Params)
		if err != nil {
			return nil, err
		}
		results, err := q.fields(e.Results)
		return &ast.FuncType{Params: params, Results: results}, err
	case *ast.IndexExpr:
		x, err := q.expr(e.X)
		if err != nil {
			return nil, err
		}
		i, err := q.expr(e.Index)
		return &ast.IndexExpr{X: x, Index: i}, err
	case *ast.IndexListExpr:
		x, err := q.expr(e.X)
		if err != nil {
			return nil, err
		}
		var idx []ast.Expr
		for _, i := range e.Indices {
			qi, err := q.expr(i)
			if err != nil {
				return nil, err
			}
			idx = append(idx, qi)
		}
		return &ast.IndexListExpr{X: x, Indices: idx}, nil
	case *ast.InterfaceType:
		methods, err := q.fields(e.Methods)
		return &ast.InterfaceType{Methods: methods}, err
	case *ast.StructType:
		fields, err := q.fields(e.Fields)
		return &ast.StructType{Fields: fields}, err
	case *ast.BasicLit:
		return &ast.BasicLit{Kind: e.Kind, Value: e.Value}, nil
	}
	return nil, fmt.Errorf("unsupported type expression %T", e)
}

func (q *qualifier) fields(fl *ast.FieldList) (*ast.FieldList, error) {
	if fl == nil {
		return nil, nil
	}
	out := &ast.FieldList{}
	for _, f := range fl.List {
		t, err := q.expr(f.Type)
		if err != nil {
			return nil, err
		}
		var names []*ast.Ident
		for _, n := range f.Names {
			names = append(names, ast.NewIdent(n.Name))
		}
		out.List = append(out.List, &ast.Field{Names: names, Type: t})
	}
	return out, nil
}

func typeParamNames(fl *ast.FieldList) []string {
	var names []string
	for _, f := range fl.List {
		for _, n := range f.Names {
			names = append(names, n.Name)
		}
	}
	return names
}

func newQualifier(s *symbol, pkg string, imports *importSet) *qualifier {
	tp := map[string]bool{}
	for _, n := range typeParamNames(s.tparams) {
		tp[n] = true
	}
	return &qualifier{sym: s, pkg: pkg, imports: imports, tparams: tp}
}

func genericType(s *symbol, pkg string, imports *importSet) (string, error) {
	q := newQualifier(s, pkg, imports)
	tparams, err := q.fields(s.tparams)
	if err != nil {
		return "", err
	}
	names := typeParamNames(s.tparams)
	return fmt.Sprintf("%s%s = %s.%s[%s]",
		s.alias, printTypeParams(tparams), pkg, s.name, strings.Join(names, ", ")), nil
}

func printTypeParams(fl *ast.FieldList) string {
	var parts []string
	for _, f := range fl.List {
		var names []string
		for _, n := range f.Names {
			names = append(names, n.Name)
		}
		parts = append(parts, strings.Join(names, ", ")+" "+printNode(f.Type))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// genericFunc writes a wrapper, since generic functions can't be aliased
// with var.
func genericFunc(s *symbol, pkg string, imports *importSet) (string, error) {
	q := newQualifier(s, pkg, imports)
	tparams, err := q.fields(s.tparams)
	if err != nil {
		return "", err
	}

	var params []string
	var callArgs []string
	i := 0
	for _, f := range s.fn.Params.List {
		t, err := q.expr(f.Type)
		if err != nil {
			return "", err
		}
		count := len(f.Names)
		if count == 0 {
			count = 1
		}
		for range count {
			name := fmt.Sprintf("p%d", i)
			i++
			if _, variadic := t.(*ast.Ellipsis); variadic {
				callArgs = append(callArgs, name+"...")
			} else {
				callArgs = append(callArgs, name)
			}
			params = append(params, name+" "+printNode(t))
		}
	}

	results := ""
	if s.fn.Results != nil && len(s.fn.Results.List) > 0 {
		var rs []string
		for _, f := range s.fn.Results.List {
			t, err := q.expr(f.Type)
			if err != nil {
				return "", err
			}
			count := len(f.Names)
			if count == 0 {
				count = 1
			}
			for range count {
				rs = append(rs, printNode(t))
			}
		}
		results = " " + strings.Join(rs, ", ")
		if len(rs) > 1 {
			results = " (" + strings.Join(rs, ", ") + ")"
		}
	}

	call := fmt.Sprintf("%s.%s[%s](%s)", pkg, s.name, strings.Join(typeParamNames(s.tparams), ", "), strings.Join(callArgs, ", "))
	ret := ""
	if results != "" {
		ret = "return "
	}
	return fmt.Sprintf("func %s%s(%s)%s {\n\t%s%s\n}",
		s.alias, printTypeParams(tparams), strings.Join(params, ", "), results, ret, call), nil
}
