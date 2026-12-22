package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// language is what a field is written in.
type language int

const (
	languageCX language = iota
	languageGLSL
)

// functionsTranslated are the functions of math and pkg/dynamics that CX and
// GLSL have too. sinFast and cosFast are math.Sin and math.Cos bit for bit.
var functionsTranslated = map[string]string{
	"math.Sin":  "sin",
	"math.Cos":  "cos",
	"math.Abs":  "abs",
	"math.Sqrt": "sqrt",
	"sinFast":   "sin",
	"cosFast":   "cos",
}

// keywordsCX cannot be names in CX (LanguageGuide.md, Allowed Names).
var keywordsCX = strings.Fields(`aff bool break case const continue default
	else enum f32 f64 false for func global goto i8 i16 i32 i64 if import new
	package return str struct switch true type ui8 ui16 ui32 ui64 union var`)

// namesGLSL are words of GLSL and names of gpuflow's shaders that a local of
// a field could meet.
var namesGLSL = strings.Fields(`float int uint vec2 vec3 vec4 mat2 mat3 mat4 in
	out inout uniform highp mediump lowp precision do while discard sin cos abs
	sqrt field start rk4 dt p pa pb`)

// translator writes the body of one field or map step.
type translator struct {
	dynamics  *dynamics
	language  language
	names     map[types.Object]string // the parameters, locals and constants in reach
	results   []string                // the results of the CX function
	dimension int                     // the results that are kept, 2 for a map of the plane
	constants map[types.Object]bool   // the package variables the body reads
}

// body translates the statements of a function that ends in a return.
func (t *translator) body(block *ast.BlockStmt) (string, error) {
	var out strings.Builder
	if err := t.statements(&out, block.List, 1, true); err != nil {
		return "", err
	}
	if len(block.List) == 0 {
		return "", t.dynamics.refuse(block.Pos(), "an empty function")
	}
	last := block.List[len(block.List)-1]
	if _, ok := last.(*ast.ReturnStmt); !ok {
		return "", t.dynamics.refuse(last.Pos(), "a function that does not end in a return")
	}
	return out.String(), nil
}

func (t *translator) statements(out *strings.Builder, list []ast.Stmt, depth int, outermost bool) error {
	indent := strings.Repeat("\t", depth)
	for i, statement := range list {
		switch statement := statement.(type) {
		case *ast.AssignStmt:
			if err := t.assignment(out, statement, indent, outermost); err != nil {
				return err
			}
		case *ast.IfStmt:
			if statement.Init != nil || statement.Else != nil {
				return t.dynamics.refuse(statement.Pos(), "an if with a statement before its condition or an else")
			}
			condition, err := t.expression(statement.Cond)
			if err != nil {
				return err
			}
			text := expressionText(condition)
			if t.language == languageGLSL {
				text = "(" + text + ")"
			}
			out.WriteString(indent + "if " + text + " {\n")
			if err := t.statements(out, statement.Body.List, depth+1, false); err != nil {
				return err
			}
			out.WriteString(indent + "}\n")
		case *ast.ReturnStmt:
			if i != len(list)-1 {
				return t.dynamics.refuse(statement.Pos(), "a statement after a return")
			}
			if err := t.returned(out, statement, indent, outermost); err != nil {
				return err
			}
		default:
			return t.dynamics.refuse(statement.Pos(), "%s", constructName(statement))
		}
	}
	return nil
}

func (t *translator) assignment(out *strings.Builder, statement *ast.AssignStmt, indent string, outermost bool) error {
	if statement.Tok != token.DEFINE && statement.Tok != token.ASSIGN {
		return t.dynamics.refuse(statement.Pos(), "the assignment %s", statement.Tok)
	}
	if statement.Tok == token.ASSIGN && len(statement.Lhs) != 1 {
		return t.dynamics.refuse(statement.Pos(), "an assignment to several variables at once")
	}
	if len(statement.Lhs) != len(statement.Rhs) {
		return t.dynamics.refuse(statement.Pos(), "an assignment from a function of several results")
	}
	for i, left := range statement.Lhs {
		name, ok := left.(*ast.Ident)
		if !ok {
			return t.dynamics.refuse(left.Pos(), "an assignment to other than a variable")
		}
		value, err := t.expression(statement.Rhs[i])
		if err != nil {
			return err
		}
		if statement.Tok == token.ASSIGN {
			target, err := t.expression(name)
			if err != nil {
				return err
			}
			if t.dynamics.info.Uses[name].Parent() == t.dynamics.scope {
				return t.dynamics.refuse(left.Pos(), "an assignment to the package variable %s", name.Name)
			}
			out.WriteString(indent + expressionText(target) + " = " + expressionText(value) + t.end())
			continue
		}
		object := t.dynamics.info.Defs[name]
		if object == nil || !outermost {
			return t.dynamics.refuse(left.Pos(), "a := in a block or of the name %s in use", name.Name)
		}
		if err := t.localAdd(name, object); err != nil {
			return err
		}
		declared := "var " + name.Name + " f" + floatBits(object.Type())
		if t.language == languageGLSL {
			declared = "float " + name.Name
		}
		out.WriteString(indent + declared + " = " + expressionText(value) + t.end())
	}
	return nil
}

// localAdd takes a local variable's name into use.
func (t *translator) localAdd(name *ast.Ident, object types.Object) error {
	if floatBits(object.Type()) == "" {
		return t.dynamics.refuse(name.Pos(), "%s is a %s, not a float32 or float64", name.Name, object.Type())
	}
	reserved := slices.Contains(keywordsCX, name.Name) || slices.Contains(namesGLSL, name.Name) || slices.Contains(t.results, name.Name)
	for _, used := range t.names {
		reserved = reserved || used == name.Name
	}
	if reserved {
		return t.dynamics.refuse(name.Pos(), "the name %s has a meaning in the translation", name.Name)
	}
	t.names[object] = name.Name
	return nil
}

func (t *translator) returned(out *strings.Builder, statement *ast.ReturnStmt, indent string, outermost bool) error {
	if len(statement.Results) != 3 {
		return t.dynamics.refuse(statement.Pos(), "a return of %d values in place of 3", len(statement.Results))
	}
	for _, unused := range statement.Results[t.dimension:] {
		value := t.dynamics.info.Types[unused].Value
		if value == nil || decimal(value, 64) != "0.0" {
			return t.dynamics.refuse(unused.Pos(), "a map whose third coordinate is not 0")
		}
	}
	values := make([]string, t.dimension)
	for i, result := range statement.Results[:t.dimension] {
		value, err := t.expression(result)
		if err != nil {
			return err
		}
		values[i] = expressionText(value)
	}
	if t.language == languageGLSL {
		out.WriteString(indent + "return vec3(" + strings.Join(values, ", ") + ")" + t.end())
		return nil
	}
	for i, value := range values {
		out.WriteString(indent + t.results[i] + " = " + value + "\n")
	}
	if !outermost {
		out.WriteString(indent + "return\n")
	}
	return nil
}

// expression rewrites e in the names, numbers and functions of the language.
func (t *translator) expression(e ast.Expr) (ast.Expr, error) {
	typed := t.dynamics.info.Types[e]
	if typed.Value != nil {
		bits := floatBits(typed.Type)
		if bits == "" {
			return nil, t.dynamics.refuse(e.Pos(), "a constant of %s, not of float32 or float64", typed.Type)
		}
		return t.number(typed, bits), nil
	}
	switch e := e.(type) {
	case *ast.Ident:
		return t.identifier(e)
	case *ast.ParenExpr:
		inner, err := t.expression(e.X)
		return &ast.ParenExpr{X: inner}, err
	case *ast.UnaryExpr:
		if e.Op != token.SUB {
			return nil, t.dynamics.refuse(e.Pos(), "the operator %s before a value", e.Op)
		}
		inner, err := t.expression(e.X)
		return &ast.UnaryExpr{Op: token.SUB, X: inner}, err
	case *ast.BinaryExpr:
		if !slices.Contains(operatorsTranslated, e.Op) {
			return nil, t.dynamics.refuse(e.OpPos, "the operator %s", e.Op)
		}
		if floatBits(t.dynamics.info.Types[e.X].Type) == "" {
			return nil, t.dynamics.refuse(e.Pos(), "%s of %s, not of float32 or float64", e.Op, t.dynamics.info.Types[e.X].Type)
		}
		left, err := t.expression(e.X)
		if err != nil {
			return nil, err
		}
		right, err := t.expression(e.Y)
		return &ast.BinaryExpr{X: left, Op: e.Op, Y: right}, err
	case *ast.CallExpr:
		return t.call(e)
	}
	return nil, t.dynamics.refuse(e.Pos(), "%s", constructName(e))
}

var operatorsTranslated = []token.Token{token.ADD, token.SUB, token.MUL, token.QUO, token.LSS, token.GTR, token.LEQ, token.GEQ}

func (t *translator) number(typed types.TypeAndValue, bits string) ast.Expr {
	text := decimal(typed.Value, 64)
	if bits == "32" || t.language == languageGLSL {
		text = decimal(typed.Value, 32)
	} else {
		text += "D"
	}
	number := &ast.BasicLit{Kind: token.FLOAT, Value: strings.TrimPrefix(text, "-")}
	if strings.HasPrefix(text, "-") {
		return &ast.UnaryExpr{Op: token.SUB, X: number}
	}
	return number
}

func (t *translator) identifier(name *ast.Ident) (ast.Expr, error) {
	object := t.dynamics.info.Uses[name]
	translated, ok := t.names[object]
	if !ok {
		return nil, t.dynamics.refuse(name.Pos(), "%s is not a coordinate, a local or a knob of the model", name.Name)
	}
	if object.Parent() == t.dynamics.scope {
		t.constants[object] = true
	}
	return ast.NewIdent(translated), nil
}

func (t *translator) call(call *ast.CallExpr) (ast.Expr, error) {
	if len(call.Args) != 1 {
		return nil, t.dynamics.refuse(call.Pos(), "a call of %s", types.ExprString(call.Fun))
	}
	argument := call.Args[0]
	from := floatBits(t.dynamics.info.Types[argument].Type)
	if !t.dynamics.info.Types[call.Fun].IsType() {
		function, err := t.function(call)
		if err != nil {
			return nil, err
		}
		inner, err := t.expression(argument)
		if err != nil {
			return nil, err
		}
		return t.apply(function, "64", inner), nil
	}
	to := floatBits(t.dynamics.info.Types[call.Fun].Type)
	if to == "" || from == "" {
		return nil, t.dynamics.refuse(call.Pos(), "a conversion to %s", types.ExprString(call.Fun))
	}
	if single, ok, err := t.singleCall(argument, to); ok || err != nil {
		return single, err
	}
	inner, err := t.expression(argument)
	if err != nil || from == to {
		return &ast.ParenExpr{X: inner}, err
	}
	if t.language == languageGLSL {
		if _, binary := inner.(*ast.BinaryExpr); binary {
			inner = &ast.ParenExpr{X: inner}
		}
		return inner, nil
	}
	return &ast.CallExpr{Fun: ast.NewIdent("f" + from + ".f" + to), Args: []ast.Expr{inner}}, nil
}

// singleCall writes float32(f(float64(x))) of a float32 x as CX's f32.f(x),
// which computes in f64 and rounds the same.
func (t *translator) singleCall(argument ast.Expr, to string) (ast.Expr, bool, error) {
	outer, ok := argument.(*ast.CallExpr)
	if !ok || to != "32" || len(outer.Args) != 1 || t.dynamics.info.Types[outer.Fun].IsType() {
		return nil, false, nil
	}
	inner, ok := outer.Args[0].(*ast.CallExpr)
	if !ok || len(inner.Args) != 1 || !t.dynamics.info.Types[inner.Fun].IsType() || floatBits(t.dynamics.info.Types[inner.Args[0]].Type) != "32" {
		return nil, false, nil
	}
	function, err := t.function(outer)
	if err != nil {
		return nil, false, err
	}
	value, err := t.expression(inner.Args[0])
	if err != nil {
		return nil, false, err
	}
	return t.apply(function, "32", value), true, nil
}

func (t *translator) apply(function, bits string, argument ast.Expr) ast.Expr {
	if t.language == languageCX {
		function = "f" + bits + "." + function
	}
	return &ast.CallExpr{Fun: ast.NewIdent(function), Args: []ast.Expr{argument}}
}

// function is the translation of the function that call calls.
func (t *translator) function(call *ast.CallExpr) (string, error) {
	name := types.ExprString(call.Fun)
	var object types.Object
	switch function := call.Fun.(type) {
	case *ast.Ident:
		object = t.dynamics.info.Uses[function]
	case *ast.SelectorExpr:
		object = t.dynamics.info.Uses[function.Sel]
	}
	translated, ok := functionsTranslated[name]
	known := object != nil && object.Pkg() != nil && (object.Pkg().Path() == "math" || object.Parent() == t.dynamics.scope)
	if !ok || !known {
		return "", t.dynamics.refuse(call.Pos(), "a call of %s", name)
	}
	return translated, nil
}

// floatBits is "32" or "64" for a float type and empty for any other.
func floatBits(t types.Type) string {
	if basic, ok := t.Underlying().(*types.Basic); ok {
		switch basic.Kind() {
		case types.Float32:
			return "32"
		case types.Float64, types.UntypedFloat:
			return "64"
		}
	}
	return ""
}

// constructName says what a node is where nothing supports it.
func constructName(node ast.Node) string {
	switch node := node.(type) {
	case *ast.FuncLit:
		return "a function literal"
	case *ast.ForStmt, *ast.RangeStmt:
		return "a loop"
	case *ast.IncDecStmt:
		return "a " + node.Tok.String()
	case *ast.DeclStmt:
		return "a declaration inside the function"
	case *ast.SwitchStmt:
		return "a switch"
	case *ast.IndexExpr:
		return "an index"
	}
	return "a construct the translator has no form for (" + strings.TrimPrefix(fmt.Sprintf("%T", node), "*ast.") + ")"
}

// expressionText prints an expression as gofmt spaces it.
func expressionText(e ast.Expr) string {
	var out bytes.Buffer
	// An assignment, so gofmt picks the spacing it gives a whole statement.
	statement := &ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent("_")}, Tok: token.ASSIGN, Rhs: []ast.Expr{e}}
	if err := format.Node(&out, token.NewFileSet(), statement); err != nil {
		panic(err) // the tree is made here, so it always prints
	}
	return strings.TrimPrefix(out.String(), "_ = ")
}

// end is what a statement ends in.
func (t *translator) end() string {
	if t.language == languageGLSL {
		return ";\n"
	}
	return "\n"
}
