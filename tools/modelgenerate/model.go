package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// portedModel is a flow or map this repository has, by chaosrack's key,
// which is its package's name too.
type portedModel struct {
	key  string
	noun string // what the package comment calls it
}

// portedModels are the flows in the order of package flow and then the maps
// in the order of package planemap.
var portedModels = []portedModel{
	{"lorenz", "the Lorenz system"},
	{"rossler", "the Rössler system"},
	{"thomas", "Thomas' cyclically symmetric attractor"},
	{"aizawa", "the Aizawa attractor"},
	{"henon", "Hénon's map"},
	{"clifford", "Clifford Pickover's map"},
}

// model is a system translated to CX.
type model struct {
	name       string // the CX package
	comment    string
	planeMap   bool
	arguments  [3]string
	step       string // the body of Derivative or Step in CX
	field      string // the body of field in GLSL, for a flow
	source64   bool   // a field in f64
	constants  []constantRow
	fieldReads []string // the constants the step reads, in the order of constants
	fieldName  string
}

// constantRow is a knob: a variable of the package and its range.
type constantRow struct {
	name     string // the CX variable
	label    string
	standard string
	low      string
	high     string
	decimals int
}

// stepSizeName is a flow's dt in CX, which its field does not read.
const stepSizeName = "StepSize"

func modelTranslate(d *dynamics, ported portedModel) (*model, error) {
	s := d.systems[ported.key]
	if s == nil {
		return nil, fmt.Errorf("chaosrack registers no flow or map %s", ported.key)
	}
	m := &model{name: ported.key, planeMap: s.planeMap, fieldName: s.fieldName}
	file := filepath.Base(d.fileSet.Position(s.field.Pos()).Filename)
	names, err := m.knobsAdd(d, s)
	if err != nil {
		return nil, err
	}
	signature, body := fieldParts(s.field)
	if err := m.argumentsRead(d, signature, names); err != nil {
		return nil, err
	}
	t := &translator{dynamics: d, names: names, results: []string{"dx", "dy", "dz"}, dimension: 3, constants: map[types.Object]bool{}}
	if s.planeMap {
		t.results, t.dimension = []string{"nx", "ny"}, 2
	}
	for _, argument := range m.arguments {
		if slices.Contains(t.results, argument) || slices.Contains(keywordsCX, argument) {
			return nil, d.refuse(signature.Pos(), "the name %s has a meaning in the translation", argument)
		}
	}
	if m.step, err = t.body(body); err != nil {
		return nil, err
	}
	for object := range t.constants {
		if names[object] == stepSizeName {
			return nil, d.refuse(body.Pos(), "a field that reads its step size")
		}
	}
	m.source64 = floatBits(d.info.Types[signature.Params.List[0].Type].Type) == "64"
	m.comment = "// Package " + m.name + " is " + ported.noun + " of chaosrack\n// (pkg/dynamics/" + file + "), its " + m.kindText()
	for _, row := range m.constants {
		if slices.ContainsFunc(s.knobs, func(k knob) bool { return names[k.variable] == row.name && t.constants[k.variable] }) {
			m.fieldReads = append(m.fieldReads, row.name)
		}
	}
	if !s.planeMap {
		if err := m.fieldTranslate(d, signature, body, names); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func (m *model) kindText() string {
	bits := "f32"
	if m.source64 {
		bits = "f64"
	}
	if m.planeMap {
		return "step in " + bits + " and its parameters in f32."
	}
	return "field in " + bits + "."
}

// knobsAdd names the CX variable of each knob, checking the variable's
// value against the row's default.
func (m *model) knobsAdd(d *dynamics, s *system) (map[types.Object]string, error) {
	names := map[types.Object]string{}
	for _, k := range s.knobs {
		label, err := labelLatin(k.label)
		if err != nil {
			return nil, d.refuse(k.position, "%v", err)
		}
		row := constantRow{label: label, standard: k.standard, low: k.low, high: k.high}
		row.name = label[:1] + strings.ToLower(label[1:])
		if k.variable == s.stepSize {
			row.name = stepSizeName
		}
		if row.decimals, err = stepDecimals(k.step); err != nil {
			return nil, d.refuse(k.position, "%v", err)
		}
		if k.variable != nil && d.standard(k.variable) != k.standard {
			return nil, d.refuse(k.position, "the default of knob %s is not its variable's value", k.label)
		}
		if slices.ContainsFunc(m.constants, func(other constantRow) bool { return other.name == row.name }) {
			return nil, d.refuse(k.position, "two knobs named %s", row.name)
		}
		names[k.variable] = row.name
		m.constants = append(m.constants, row)
	}
	return names, nil
}

func fieldParts(field ast.Node) (*ast.FuncType, *ast.BlockStmt) {
	if declaration, ok := field.(*ast.FuncDecl); ok {
		return declaration.Type, declaration.Body
	}
	literal := field.(*ast.FuncLit)
	return literal.Type, literal.Body
}

// argumentsRead names the coordinates as chaosrack does. A map's third,
// which this port has not, stays out of names and so cannot be read.
func (m *model) argumentsRead(d *dynamics, signature *ast.FuncType, names map[types.Object]string) error {
	i := 0
	for _, list := range signature.Params.List {
		for _, name := range list.Names {
			m.arguments[i] = name.Name
			if !m.planeMap || i < 2 {
				names[d.info.Defs[name]] = name.Name
			}
			i++
		}
	}
	if i != 3 || slices.Contains(m.arguments[:2], "_") || !m.planeMap && m.arguments[2] == "_" {
		return d.refuse(signature.Pos(), "a coordinate without a name")
	}
	return nil
}

// uniformNames are where the GPU has a flow's constants, in their order.
var uniformNames = []string{"pa.x", "pa.y", "pa.z", "pa.w", "pb.x", "pb.y", "pb.z", "pb.w"}

// fieldTranslate writes the flow's field in GLSL, in f32.
func (m *model) fieldTranslate(d *dynamics, signature *ast.FuncType, body *ast.BlockStmt, names map[types.Object]string) error {
	uniforms := map[types.Object]string{}
	parameters := m.parameters()
	if len(parameters) > len(uniformNames) {
		return d.refuse(signature.Pos(), "more than %d parameters", len(uniformNames))
	}
	for object, name := range names {
		if at := slices.Index(parameters, name); at >= 0 && object.Parent() == d.scope {
			uniforms[object] = uniformNames[at]
		}
	}
	axis := 0
	for _, list := range signature.Params.List {
		for _, name := range list.Names {
			uniforms[d.info.Defs[name]] = []string{"p.x", "p.y", "p.z"}[axis]
			axis++
		}
	}
	t := &translator{dynamics: d, language: languageGLSL, names: uniforms, dimension: 3, constants: map[types.Object]bool{}}
	var err error
	m.field, err = t.body(body)
	return err
}

// parameters are the constants of the model but its step size.
func (m *model) parameters() []string {
	var names []string
	for _, row := range m.constants {
		if row.name != stepSizeName {
			names = append(names, row.name)
		}
	}
	return names
}

// typeName is the model's constant in the packages flow and catalog.
func (m *model) typeName() string { return strings.ToUpper(m.name[:1]) + m.name[1:] }

// source is the model's CX package.
func (m *model) source() []byte {
	var out strings.Builder
	out.WriteString(generatedLine + "\n\n" + m.comment + "\npackage " + m.name + "\n\n")
	for _, stepSize := range []bool{false, true} {
		for _, row := range m.constants {
			if (row.name == stepSizeName) == stepSize {
				out.WriteString("var " + row.name + " f32 = " + row.standard + "\n")
			}
		}
	}
	x, y, z := m.arguments[0], m.arguments[1], m.arguments[2]
	global := ""
	if len(m.fieldReads) > 0 {
		global = " global " + strings.Join(m.fieldReads, ", ")
	}
	if m.planeMap {
		out.WriteString("\n// Step is the next iterate of " + x + ", " + y + ".\n")
		out.WriteString("func Step(" + x + " f64, " + y + " f64) (nx f64, ny f64) {" + global + "\n")
	} else {
		bits := "f32"
		if m.source64 {
			bits = "f64"
		}
		out.WriteString("\n// Derivative is the vector field")
		if m.fieldName != "" {
			out.WriteString(", " + m.fieldName + " of chaosrack")
		}
		out.WriteString(".\nfunc Derivative(" + x + " " + bits + ", " + y + " " + bits + ", " + z + " " + bits + ") (dx " + bits + ", dy " + bits + ", dz " + bits + ") {" + global + "\n")
	}
	out.WriteString(m.step + "}\n")
	return []byte(out.String())
}

// lettersGreek are the letters chaosrack labels knobs with, in the letters
// that package segment draws.
var lettersGreek = map[string]string{
	"α": "ALPHA", "β": "BETA", "γ": "GAMMA", "δ": "DELTA", "κ": "KAPPA",
	"λ": "LAMBDA", "μ": "MU", "ρ": "RHO", "σ": "SIGMA", "ω": "OMEGA",
}

func labelLatin(label string) (string, error) {
	if name, ok := lettersGreek[label]; ok {
		return name, nil
	}
	latin := strings.ToUpper(label)
	for i, letter := range latin {
		if (letter < 'A' || letter > 'Z') && (i == 0 || letter < '0' || letter > '9') {
			return "", fmt.Errorf("the label %q has no Latin form", label)
		}
	}
	if latin == "" {
		return "", fmt.Errorf("a knob without a label")
	}
	return latin, nil
}

// stepDecimals is how many decimals a knob of this step shows.
func stepDecimals(step string) (int, error) {
	value, err := strconv.ParseFloat(step, 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("a knob step of %s", step)
	}
	fraction := step[strings.Index(step, ".")+1:]
	return len(strings.TrimRight(fraction, "0")), nil
}
