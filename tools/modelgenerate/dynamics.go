package main

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strconv"
	"strings"
)

// system is one flow or map that chaosrack registers.
type system struct {
	key       string
	planeMap  bool
	field     ast.Node // *ast.FuncDecl or *ast.FuncLit
	fieldName string   // the function's name, empty for a literal
	stepSize  types.Object
	knobs     []knob
}

// knob is a row of chaosrack's params table.
type knob struct {
	label    string
	variable types.Object // nil for the step size of a table's row
	standard string       // the default, as the shortest f32 decimal
	low      string
	high     string
	step     string
	position token.Pos
}

// dynamics is chaosrack's pkg/dynamics, type checked.
type dynamics struct {
	fileSet   *token.FileSet
	files     []*ast.File
	info      *types.Info
	scope     *types.Scope
	functions map[types.Object]*ast.FuncDecl
	values    map[types.Object]ast.Expr // the initializers of package variables
	systems   map[string]*system
}

func dynamicsLoad(directory string) (*dynamics, error) {
	listed, err := build.ImportDir(directory, 0)
	if err != nil {
		return nil, err
	}
	d := &dynamics{
		fileSet: token.NewFileSet(),
		info: &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{},
			Defs:  map[*ast.Ident]types.Object{},
			Uses:  map[*ast.Ident]types.Object{},
		},
		functions: map[types.Object]*ast.FuncDecl{},
		values:    map[types.Object]ast.Expr{},
		systems:   map[string]*system{},
	}
	for _, name := range listed.GoFiles {
		file, err := parser.ParseFile(d.fileSet, filepath.Join(directory, name), nil, 0)
		if err != nil {
			return nil, err
		}
		d.files = append(d.files, file)
	}
	config := types.Config{Importer: importer.ForCompiler(d.fileSet, "source", nil)}
	checked, err := config.Check("dynamics", d.fileSet, d.files, d.info)
	if err != nil {
		return nil, err
	}
	d.scope = checked.Scope()
	for _, file := range d.files {
		for _, declaration := range file.Decls {
			d.declarationIndex(declaration)
		}
	}
	if err := d.systemsFind(); err != nil {
		return nil, err
	}
	return d, nil
}

func (d *dynamics) declarationIndex(declaration ast.Decl) {
	switch declaration := declaration.(type) {
	case *ast.FuncDecl:
		d.functions[d.info.Defs[declaration.Name]] = declaration
	case *ast.GenDecl:
		for _, specification := range declaration.Specs {
			if value, ok := specification.(*ast.ValueSpec); ok && len(value.Names) == len(value.Values) {
				for i, name := range value.Names {
					d.values[d.info.Defs[name]] = value.Values[i]
				}
			}
		}
	}
}

// refuse is an error at a place in chaosrack's source.
func (d *dynamics) refuse(at token.Pos, format string, arguments ...any) error {
	position := d.fileSet.Position(at)
	return &refusal{
		place:  fmt.Sprintf("%s:%d", position.Filename, position.Line),
		reason: fmt.Sprintf(format, arguments...),
	}
}

// refusal is what the translator does not support, and where.
type refusal struct {
	place  string
	reason string
}

func (r *refusal) Error() string { return r.place + ": " + r.reason }

// systemsFind follows chaosrack's calls of registerFlow, registerFlow64,
// RegisterMap and RegisterEnsembleMap, and reads the knobs of each system.
func (d *dynamics) systemsFind() error {
	for _, function := range d.functions {
		if function.Body == nil {
			continue
		}
		if err := d.registrationsFind(function.Body, nil); err != nil {
			return err
		}
	}
	return d.knobsFind()
}

// registrationsFind reads the registrations under node. loop is the range
// statement around it over a table of systems, if any.
func (d *dynamics) registrationsFind(node ast.Node, loop *ast.RangeStmt) error {
	var found error
	ast.Inspect(node, func(n ast.Node) bool {
		if found != nil || n == nil {
			return false
		}
		if inner, ok := n.(*ast.RangeStmt); ok && n != node {
			found = d.registrationsFind(inner, inner)
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name, ok := call.Fun.(*ast.Ident)
		if !ok || d.info.Uses[name] == nil || d.info.Uses[name].Parent() != d.scope {
			return true
		}
		switch name.Name {
		case "registerFlow", "registerFlow64":
			if key, ok := d.text(call.Args[0]); ok {
				found = d.systemAdd(&system{key: key, stepSize: d.address(call.Args[1])}, call.Args[2])
			} else {
				found = d.tableAdd(call, loop)
			}
		case "RegisterMap", "RegisterEnsembleMap":
			key, ok := d.text(call.Args[0])
			if !ok {
				found = d.refuse(call.Pos(), "%s with a key that is not constant", name.Name)
				return false
			}
			found = d.systemAdd(&system{key: key, planeMap: true}, call.Args[len(call.Args)-1])
		}
		return true
	})
	return found
}

func (d *dynamics) systemAdd(s *system, field ast.Expr) error {
	if d.systems[s.key] != nil {
		return d.refuse(field.Pos(), "%s is registered twice", s.key)
	}
	switch field := field.(type) {
	case *ast.FuncLit:
		s.field = field
	case *ast.Ident:
		declaration := d.functions[d.info.Uses[field]]
		if declaration == nil {
			return d.refuse(field.Pos(), "the field %s of %s is not a function of the package", field.Name, s.key)
		}
		s.field, s.fieldName = declaration, field.Name
	default:
		return d.refuse(field.Pos(), "the field of %s is neither a function's name nor a literal", s.key)
	}
	d.systems[s.key] = s
	return nil
}

// tableAdd adds the systems of the table that loop ranges over, whose rows
// have a Key, a Deriv and perhaps a DT and Knobs.
func (d *dynamics) tableAdd(call *ast.CallExpr, loop *ast.RangeStmt) error {
	refused := d.refuse(call.Pos(), "a registration that is neither by a constant key nor over a table of systems")
	if loop == nil {
		return refused
	}
	name, ok := loop.X.(*ast.Ident)
	if !ok {
		return refused
	}
	table, ok := d.values[d.info.Uses[name]].(*ast.CompositeLit)
	if !ok {
		return refused
	}
	for _, element := range table.Elts {
		row, ok := element.(*ast.CompositeLit)
		if !ok {
			return d.refuse(element.Pos(), "a row of %s that is not a literal", name.Name)
		}
		cells := d.cells(row)
		key, ok := d.text(cells["Key"])
		if !ok || cells["Deriv"] == nil {
			return d.refuse(row.Pos(), "a row of %s without a constant Key and a Deriv", name.Name)
		}
		s := &system{key: key, stepSize: d.address(cells["DT"])}
		if s.stepSize == nil {
			stepSize, err := d.stepSizeRow(loop, cells["DT"])
			if err != nil {
				return err
			}
			s.knobs = []knob{stepSize}
		}
		if knobs, ok := cells["Knobs"].(*ast.CompositeLit); ok {
			rows, err := d.knobRows(knobs)
			if err != nil {
				return err
			}
			s.knobs = rows
		}
		if err := d.systemAdd(s, cells["Deriv"]); err != nil {
			return err
		}
	}
	return nil
}

// stepSizeRow is the dt knob that a loop over a table gives each row, whose
// default is the row's own.
func (d *dynamics) stepSizeRow(loop *ast.RangeStmt, standard ast.Expr) (knob, error) {
	k := knob{position: loop.Pos()}
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		if row, ok := n.(*ast.CompositeLit); ok {
			cells := d.cells(row)
			if label, ok := d.text(cells["Label"]); ok {
				k.label = label
				k.low, k.high, k.step = d.number(cells["Min"]), d.number(cells["Max"]), d.number(cells["Step"])
			}
		}
		return true
	})
	k.standard = d.number(standard)
	if k.label != "dt" || k.standard == "" || k.low == "" || k.high == "" || k.step == "" {
		return k, d.refuse(loop.Pos(), "a table of systems without a constant dt and its knob")
	}
	return k, nil
}

// number is the value of a constant as the shortest f32 decimal, or empty.
func (d *dynamics) number(e ast.Expr) string {
	if e == nil || d.info.Types[e].Value == nil {
		return ""
	}
	return decimal(d.info.Types[e].Value, 32)
}

// standard is the value a variable starts with, or empty.
func (d *dynamics) standard(variable types.Object) string { return d.number(d.values[variable]) }

// cells is a struct literal's values by field name.
func (d *dynamics) cells(literal *ast.CompositeLit) map[string]ast.Expr {
	cells := map[string]ast.Expr{}
	structure, ok := d.info.Types[literal].Type.Underlying().(*types.Struct)
	if !ok {
		return cells
	}
	for i, element := range literal.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			if name, ok := pair.Key.(*ast.Ident); ok {
				cells[name.Name] = pair.Value
			}
		} else {
			cells[structure.Field(i).Name()] = element
		}
	}
	return cells
}

// knobsFind reads the rows of the params table.
func (d *dynamics) knobsFind() error {
	table, ok := d.values[d.scope.Lookup("params")].(*ast.CompositeLit)
	if !ok {
		return fmt.Errorf("pkg/dynamics has no table params")
	}
	for _, element := range table.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return d.refuse(element.Pos(), "a row of params without a key")
		}
		key, _ := d.text(pair.Key)
		rows, ok := pair.Value.(*ast.CompositeLit)
		if !ok {
			return d.refuse(pair.Pos(), "the knobs of %s are not a literal", key)
		}
		if s := d.systems[key]; s != nil {
			knobs, err := d.knobRows(rows)
			if err != nil {
				return err
			}
			s.knobs = knobs
		}
	}
	return nil
}

func (d *dynamics) knobRows(literal *ast.CompositeLit) ([]knob, error) {
	var knobs []knob
	for _, element := range literal.Elts {
		row, ok := element.(*ast.CompositeLit)
		if !ok {
			return nil, d.refuse(element.Pos(), "a knob that is not a literal")
		}
		cells := d.cells(row)
		k := knob{variable: d.address(cells["Value"]), position: row.Pos()}
		k.label, ok = d.text(cells["Label"])
		if !ok || k.variable == nil {
			return nil, d.refuse(row.Pos(), "a knob without a constant label and the address of a variable")
		}
		k.standard, k.low = d.number(cells["Def"]), d.number(cells["Min"])
		k.high, k.step = d.number(cells["Max"]), d.number(cells["Step"])
		if k.standard == "" || k.low == "" || k.high == "" || k.step == "" {
			return nil, d.refuse(row.Pos(), "a number of knob %s is not constant", k.label)
		}
		knobs = append(knobs, k)
	}
	return knobs, nil
}

// text is the value of a constant string.
func (d *dynamics) text(e ast.Expr) (string, bool) {
	value := d.info.Types[e].Value
	if e == nil || value == nil || value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(value), true
}

// address is the variable that e takes the address of, or nil.
func (d *dynamics) address(e ast.Expr) types.Object {
	if unary, ok := e.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		if name, ok := unary.X.(*ast.Ident); ok {
			return d.info.Uses[name]
		}
	}
	return nil
}

// decimal is the shortest decimal that reads back as value in a float of
// bits, always with a point.
func decimal(value constant.Value, bits int) string {
	number, _ := constant.Float64Val(value)
	if bits == 32 {
		single, _ := constant.Float32Val(value)
		number = float64(single)
	}
	text := strconv.FormatFloat(number, 'f', -1, bits)
	if !strings.Contains(text, ".") {
		text += ".0"
	}
	return text
}
