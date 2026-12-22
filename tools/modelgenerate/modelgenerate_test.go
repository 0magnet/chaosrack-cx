package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixture is a pkg/dynamics with one flow, whose field starts at line 32.
const fixture = `package dynamics

import "math"

type Param struct {
	ID, Label           string
	Value               *float32
	Def, Min, Max, Step float32
}

var (
	TestDT  float32 = 0.01
	TestRho float32 = 28
	Hidden  float32 = 1
)

var params = map[string][]Param{
	"test": {
		{"test-dt", "dt", &TestDT, 0.01, 0.0005, 0.02, 0.0005},
		{"test-r", "ρ", &TestRho, 28, 1, 60, 0.1},
	},
}

func registerFlow(key string, dt *float32, f func(x, y, z float32) (float32, float32, float32)) {}

func sinFast(x float64) float64 { return math.Sin(x) }

func several(x float32) (float32, float32) { return x, x }

func init() { registerFlow("test", &TestDT, testDeriv) }

func testDeriv(x, y, z float32) (float32, float32, float32) {
BODY
}
`

// modelOf translates the fixture with body as its field.
func modelOf(t *testing.T, source string) (*model, error) {
	t.Helper()
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "test.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := dynamicsLoad(directory)
	if err != nil {
		return nil, err
	}
	return modelTranslate(d, portedModel{"test", "the test system"})
}

func withBody(body string) string { return strings.Replace(fixture, "BODY", body, 1) }

func TestModelSource(t *testing.T) {
	m, err := modelOf(t, withBody(`	a, big := float64(TestRho), float64(x)
	low := x - 1
	if low < 0 {
		low = -low
	}
	if low >= 1e3 {
		return 0, 0, 0
	}
	return -x*2 + float32(sinFast(float64(y))), float32(a * math.Cos(big)), (low + z/3) * (2 * math.Pi)`))
	if err != nil {
		t.Fatal(err)
	}
	want := generatedLine + `

// Package test is the test system of chaosrack
// (pkg/dynamics/test.go), its field in f32.
package test

var Rho f32 = 28.0
var StepSize f32 = 0.01

// Derivative is the vector field, testDeriv of chaosrack.
func Derivative(x f32, y f32, z f32) (dx f32, dy f32, dz f32) { global Rho
	var a f64 = f32.f64(Rho)
	var big f64 = f32.f64(x)
	var low f32 = x - 1.0
	if low < 0.0 {
		low = -low
	}
	if low >= 1000.0 {
		dx = 0.0
		dy = 0.0
		dz = 0.0
		return
	}
	dx = -x*2.0 + f32.sin(y)
	dy = f64.f32(a * f64.cos(big))
	dz = (low + z/3.0) * 6.2831855
}
`
	if got := string(m.source()); got != want {
		t.Errorf("source:\n%s\nwant:\n%s", got, want)
	}
	wantField := `	float a = pa.x;
	float big = p.x;
	float low = p.x - 1.0;
	if (low < 0.0) {
		low = -low;
	}
	if (low >= 1000.0) {
		return vec3(0.0, 0.0, 0.0);
	}
	return vec3(-p.x*2.0 + sin(p.y), (a * cos(big)), (low + p.z/3.0) * 6.2831855);
`
	if m.field != wantField {
		t.Errorf("field:\n%s\nwant:\n%s", m.field, wantField)
	}
	if row := m.constants[0]; row != (constantRow{stepSizeName, "DT", "0.01", "0.0005", "0.02", 4}) {
		t.Errorf("the dt knob is %+v", row)
	}
	if row := m.constants[1]; row != (constantRow{"Rho", "RHO", "28.0", "1.0", "60.0", 1}) {
		t.Errorf("the ρ knob is %+v", row)
	}
}

func TestRefusals(t *testing.T) {
	for _, test := range []struct{ body, line, reason string }{
		{"\treturn x, y, float32(math.Hypot(float64(x), 1))", "33", "a call of math.Hypot"},
		{"\treturn x, y, float32(math.Exp(float64(x)))", "33", "a call of math.Exp"},
		{"\tx += y\n\treturn x, y, z", "33", "the assignment +="},
		{"\tx, y = y, x\n\treturn x, y, z", "33", "an assignment to several variables at once"},
		{"\ta, b := several(x)\n\treturn a, b, z", "33", "an assignment from a function of several results"},
		{"\tfor range 3 {\n\t}\n\treturn x, y, z", "33", "a loop"},
		{"\tg := func(v float32) float32 { return v }\n\treturn g(x), y, z", "33", "a function literal"},
		{"\tn := 3\n\t_ = n\n\treturn x, y, z", "33", "a constant of int"},
		{"\tif x < 0 {\n\t\tx = y\n\t} else {\n\t\tx = z\n\t}\n\treturn x, y, z", "33", "an if with"},
		{"\tif x < 0 && y < 0 {\n\t\tx = y\n\t}\n\treturn x, y, z", "33", "the operator &&"},
		{"\tif x < 0 {\n\t\tw := y\n\t\tx = w\n\t}\n\treturn x, y, z", "34", "a := in a block"},
		{"\tTestRho = x\n\treturn x, y, z", "33", "an assignment to the package variable TestRho"},
		{"\treturn x, y,\n\t\tHidden", "34", "Hidden is not a coordinate, a local or a knob"},
		{"\treturn x, y, TestDT", "32", "a field that reads its step size"},
		{"\tdx := x\n\treturn dx, y, z", "33", "the name dx has a meaning"},
		{"\tp := x\n\treturn p, y, z", "33", "the name p has a meaning"},
		{"\treturn several3()\n}\nfunc several3() (float32, float32, float32) {\n\treturn 1, 1, 1", "33", "a return of 1 values"},
	} {
		_, err := modelOf(t, withBody(test.body))
		refused, ok := errors.AsType[*refusal](err)
		if !ok {
			t.Errorf("%q: got %v, want a refusal", test.body, err)
			continue
		}
		if !strings.HasSuffix(refused.place, "test.go:"+test.line) || !strings.Contains(refused.reason, test.reason) {
			t.Errorf("%q: got %v, want line %s and %q", test.body, err, test.line, test.reason)
		}
	}
}

func TestKnobRefusals(t *testing.T) {
	source := withBody("\treturn x, y, z")
	for _, test := range []struct{ old, replaced, reason string }{
		{"TestRho, 28,", "TestRho, 27,", "the default of knob ρ is not its variable's value"},
		{`"ρ"`, `"é"`, "has no Latin form"},
		{`"ρ"`, `"dt"`, ""},
		{"60, 0.1}", "60, 0}", "a knob step of 0.0"},
		{`registerFlow("test", &TestDT, testDeriv)`, "for k := range params {\n\t\tregisterFlow(k, &TestDT, testDeriv)\n\t}", "a row of params that is not a literal"},
		{`registerFlow("test",`, `registerFlow(string([]byte("test")),`, "neither by a constant key nor over a table"},
	} {
		_, err := modelOf(t, strings.Replace(source, test.old, test.replaced, 1))
		if test.reason == "" {
			if err != nil {
				t.Errorf("%s: %v", test.replaced, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), test.reason) || !strings.Contains(err.Error(), "test.go:") {
			t.Errorf("%s: got %v, want %q", test.replaced, err, test.reason)
		}
	}
}

func TestCheck(t *testing.T) {
	root := t.TempDir()
	files := map[string][]byte{"a.cx": []byte(generatedLine + "\nvar A f32 = 1.0\n")}
	path := filepath.Join(root, "a.cx")
	if err := os.WriteFile(path, files["a.cx"], 0o600); err != nil {
		t.Fatal(err)
	}
	if err := filesCheck(root, files, nil); err != nil {
		t.Error(err)
	}
	if err := os.WriteFile(path, []byte(generatedLine+"\nvar A f32 = 1.5\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := filesCheck(root, files, nil); err == nil || !strings.Contains(err.Error(), "a.cx:2 differs") {
		t.Errorf("a changed constant gave %v", err)
	}
	leftover, err := filesLeftover(root, nil)
	if err != nil || len(leftover) != 1 {
		t.Errorf("a file no longer written gave %v, %v", leftover, err)
	}
}

func TestCheckOnlyWarnsOfAnOldList(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, portedName), []byte("8 of 97\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := filesCheck(root, map[string][]byte{portedName: []byte("8 of 98\n")}, nil); err != nil {
		t.Error(err)
	}
}
