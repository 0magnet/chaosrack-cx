package main

import (
	"fmt"
	"strings"
)

// catalogConstants is catalog/constants.cx: the knobs of chaosrack's
// constants for every model.
func catalogConstants(models []*model) []byte {
	var out strings.Builder
	out.WriteString(generatedLine + "\n\npackage catalog\n\n")
	var variables []string
	for _, m := range models {
		out.WriteString("import \"" + m.name + "\"\n")
		for _, row := range m.constants {
			variables = append(variables, m.name+"."+row.name)
		}
	}
	global := " global " + strings.Join(variables, ", ")

	out.WriteString("\n// constantCount is how many constants of chaosrack model has, a flow's step\n// size among them.\n")
	out.WriteString("func constantCount(model i32) (count i32) {\n")
	chainWrite(&out, 1, "model", len(models), func(i int) string { return models[i].typeName() }, func(i int) {
		fmt.Fprintf(&out, "\t\tcount = %d\n", len(models[i].constants))
	})
	out.WriteString("}\n")

	each := func(comment, signature, global string, write func(m *model, row constantRow)) {
		out.WriteString("\n" + comment + "\nfunc " + signature + " {" + global + "\n")
		chainWrite(&out, 1, "model", len(models), func(i int) string { return models[i].typeName() }, func(i int) {
			rows := models[i].constants
			chainWrite(&out, 2, "index", len(rows), func(j int) string { return fmt.Sprint(j) }, func(j int) { write(models[i], rows[j]) })
		})
		out.WriteString("}\n")
	}
	each("// constantRow is the label, least and greatest value and the decimals shown of\n// constant index of model, as chaosrack's params.go has them.",
		"constantRow(model i32, index i32) (label str, low f32, high f32, decimals i32)", "",
		func(_ *model, row constantRow) {
			fmt.Fprintf(&out, "\t\t\tlabel = %q\n\t\t\tlow = %s\n\t\t\thigh = %s\n\t\t\tdecimals = %d\n", row.label, row.low, row.high, row.decimals)
		})
	each("// constantValue is the value of constant index of model.",
		"constantValue(model i32, index i32) (value f32)", global,
		func(m *model, row constantRow) { fmt.Fprintf(&out, "\t\t\tvalue = %s.%s\n", m.name, row.name) })
	each("// constantSet sets constant index of model to value.",
		"constantSet(model i32, index i32, value f32)", global,
		func(m *model, row constantRow) { fmt.Fprintf(&out, "\t\t\t%s.%s = value\n", m.name, row.name) })
	return []byte(out.String())
}

// chainWrite writes an if and else if for each of count values of variable.
func chainWrite(out *strings.Builder, depth int, variable string, count int, value func(int) string, body func(int)) {
	indent := strings.Repeat("\t", depth)
	out.WriteString(indent)
	for i := range count {
		out.WriteString("if " + variable + " == " + value(i) + " {\n")
		body(i)
		out.WriteString(indent + "}")
		if i < count-1 {
			out.WriteString(" else ")
		}
	}
	out.WriteString("\n")
}

// gpuField is gpuflow/field.cx: the flows' fields in GLSL and the uniforms
// their constants are read from.
func gpuField(models []*model) []byte {
	var out strings.Builder
	var flows []*model
	for _, m := range models {
		if !m.planeMap {
			flows = append(flows, m)
		}
	}
	out.WriteString(generatedLine + "\n\npackage gpuflow\n\nimport \"sys/gl\"\nimport \"flow\"\n")
	var variables []string
	for _, m := range flows {
		out.WriteString("import \"" + m.name + "\"\n")
		for _, name := range m.parameters() {
			variables = append(variables, m.name+"."+name)
		}
	}
	out.WriteString("\n// fieldSource is the GLSL of the fields in f32. MODEL is the flow's number in\n// package flow. pa and pb are its parameters in the order of its package.\n")
	out.WriteString("const fieldSource str = `\nuniform vec4 pa;\nuniform vec4 pb;\nvec3 field(vec3 p) {\n")
	for i, m := range flows {
		word := "#elif"
		if i == 0 {
			word = "#if"
		}
		fmt.Fprintf(&out, "%s MODEL == %d\n%s", word, i, m.field)
	}
	out.WriteString("#endif\n}\n`\n")
	out.WriteString("\n// parametersSet sets the step size and the parameters of model in the\n// passes of program.\n")
	out.WriteString("func parametersSet(program i32, model i32) { global " + strings.Join(variables, ", ") + "\n")
	out.WriteString("\tgl.Uniform1f(gl.GetUniformLocation(program, \"dt\"), flow.StepSize(model))\n")
	out.WriteString("\tvar pa i32 = gl.GetUniformLocation(program, \"pa\")\n\tvar pb i32 = gl.GetUniformLocation(program, \"pb\")\n")
	chainWrite(&out, 1, "model", len(flows), func(i int) string { return "flow." + flows[i].typeName() }, func(i int) {
		values := []string{"0.0", "0.0", "0.0", "0.0", "0.0", "0.0", "0.0", "0.0"}
		names := flows[i].parameters()
		for j, name := range names {
			values[j] = flows[i].name + "." + name
		}
		out.WriteString("\t\tgl.Uniform4f(pa, " + strings.Join(values[:4], ", ") + ")\n")
		if len(names) > 4 {
			out.WriteString("\t\tgl.Uniform4f(pb, " + strings.Join(values[4:], ", ") + ")\n")
		}
	})
	out.WriteString("}\n")
	return []byte(out.String())
}
