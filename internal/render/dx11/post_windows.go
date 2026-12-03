package dx11

/*
#include "device_windows.h"
*/
import "C"

import (
	_ "embed"
	"fmt"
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

// SceneSamples returns the preferred supported sample count for scene MSAA.
func (d *Device) SceneSamples() int {
	return d.sceneSamples
}

// BeginScene selects an offscreen color and depth target for scale or MSAA.
func (d *Device) BeginScene(width, height, samples int) error {
	if d.native.swap == nil || !validSize(width, height) || d.sceneCapture.target != nil || (samples != 1 && samples != d.SceneSamples()) {
		return fmt.Errorf("DX11 scene requires an open device, valid size and supported sample count")
	}
	d.native.scaled_depth_sample = nil
	w, h := C.UINT(width), C.UINT(height)
	if d.sceneTarget.width != w || d.sceneTarget.height != h || d.sceneTarget.samples != C.UINT(samples) {
		C.gx_dx11_free_target(&d.sceneTarget)
		if err := check("allocate scene target", C.gx_dx11_new_scene_target(&d.native, w, h, C.UINT(samples), &d.sceneTarget)); err != nil {
			return err
		}
	}
	clear := [4]C.float{0, 0, 0, 1}
	return check("begin scene", C.gx_dx11_begin_capture(&d.native, &d.sceneTarget, &d.sceneCapture, d.native.reverse_depth, &clear[0]))
}

// EndScene restores the window-sized target and resolves the world color.
// Nameplates and mouse hit tests sample the original scene depth.
func (d *Device) EndScene() error {
	if d.sceneCapture.target == nil {
		return fmt.Errorf("DX11 offscreen scene is not active")
	}
	C.gx_dx11_end_capture(&d.native, &d.sceneCapture)
	d.sceneCapture = C.GXDX11Capture{}
	return check("resolve scene", C.gx_dx11_resolve_scene(&d.native, &d.sceneTarget))
}
