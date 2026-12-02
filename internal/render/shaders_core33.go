package render

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

type shaderSampler struct {
	name       string
	unit, size int
}

var samplerBinding = regexp.MustCompile(`layout\(binding\s*=\s*([0-9]+)\)\s+(uniform [iu]?sampler\w* (\w+)(?:\[([0-9]+)\])?;)`)

var interstageOutput = regexp.MustCompile(`layout\(location\s*=\s*[0-9]+\)\s+((?:flat\s+)?out\s+)`)
var interstageInput = regexp.MustCompile(`layout\(location\s*=\s*[0-9]+\)\s+((?:flat\s+)?in\s+)`)

func core33Shaders(name, vertex, fragment string) (string, string, []shaderSampler) {
	var samplers []shaderSampler
	for _, match := range samplerBinding.FindAllStringSubmatch(vertex+"\n"+fragment, -1) {
		unit, _ := strconv.Atoi(match[1])
		size, _ := strconv.Atoi(match[4])
		samplers = append(samplers, shaderSampler{match[3], unit, size})
	}
	lower := strings.NewReplacer(
		"#version 450 core", "#version 330 core\n#define fma(a,b,c) (((a)*(b))+(c))",
		"std140, binding=0", "std140",
		"precise gl_Position;", "invariant gl_Position;",
		"precise ", "",
	)
	vertex = lower.Replace(samplerBinding.ReplaceAllString(vertex, "$2"))
	fragment = lower.Replace(samplerBinding.ReplaceAllString(fragment, "$2"))
	vertex = interstageOutput.ReplaceAllString(vertex, "$1")
	fragment = interstageInput.ReplaceAllString(fragment, "$1")
	if nativeClipDepth {
		return vertex, fragment, samplers
	}
	// Restore the original 3.3 path for drivers without ARB_clip_control.
	// For world passes, preserve reverse-depth precision at long distances.
	var depth string
	switch name {
	case "3D scene", "skinned meshes", "personal terrain light", "packed map", "packed translucent map", "character shadow", "debug lines":
		depth = "gxNativeDepth = gl_Position.zw;"
		header, body, _ := strings.Cut(vertex, "\n")
		vertex = header + "\nout vec2 gxNativeDepth;\n" + body
		header, body, _ = strings.Cut(fragment, "\n")
		fragment = header + "\nin vec2 gxNativeDepth;\n#define main gxFragmentMain\n" + body + `
#undef main
void main() {
	gxFragmentMain();
	float depth = gxNativeDepth.x / gxNativeDepth.y;
	gl_FragDepth = depth < 0.5 ? depth : gl_FragCoord.z;
}
`
	}
	header, body, _ := strings.Cut(vertex, "\n")
	vertex = header + "\n#define main gxVertexMain\n" + body + `
#undef main
void main() {
	gxVertexMain();
	` + depth + `
	gl_Position.z = 2.0 * gl_Position.z - gl_Position.w;
}
`
	return vertex, fragment, samplers
}

func bindShaderSamplers(program uint32, samplers []shaderSampler) {
	if len(samplers) == 0 {
		return
	}
	var previous int32
	gl.GetIntegerv(gl.CURRENT_PROGRAM, &previous)
	gl.UseProgram(program)
	for _, sampler := range samplers {
		if sampler.size == 0 {
			gl.Uniform1i(gl.GetUniformLocation(program, gl.Str(sampler.name+"\x00")), int32(sampler.unit))
			continue
		}
		for i := range sampler.size {
			name := fmt.Sprintf("%s[%d]\x00", sampler.name, i)
			gl.Uniform1i(gl.GetUniformLocation(program, gl.Str(name)), int32(sampler.unit+i))
		}
	}
	gl.UseProgram(uint32(previous))
}
