package dx11

/*
#include "device_windows.h"
*/
import "C"

import (
	_ "embed"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
)

//go:embed post.hlsl
var postShader string

func (d *Device) initPost() error {
	var diagnostics *C.ID3DBlob
	result := C.gx_dx11_init_post(&d.native, (*C.char)(unsafe.Pointer(unsafe.StringData(postShader))), C.size_t(len(postShader)), &diagnostics)
	return shaderError("initialize post-processing", result, diagnostics)
}

// ApplyBrightness applies the shared windowed color curve to the composed frame.
func (d *Device) ApplyBrightness(level int) error {
	return check("apply brightness", C.gx_dx11_brightness(&d.native, C.float(shaders.BrightnessExponent(level))))
}

// ApplyGlow composites the half-resolution scene filter before UI drawing.
func (d *Device) ApplyGlow(level int) error {
	return check("apply scene glow", C.gx_dx11_glow(&d.native, C.UINT(max(0, level))))
}
