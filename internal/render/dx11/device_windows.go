// Package dx11 owns the Windows Direct3D device and its presentation surface.
package dx11

/*
#cgo LDFLAGS: -ld3d11 -ldxgi -ldxguid
#include <stdlib.h>
#include "device_windows.h"
*/
import "C"

import (
	"fmt"
	"image"
	"syscall"
	"unsafe"
)

// Device must be used and closed on the window thread.
type Device struct {
	native         *C.GXDX11
	ownedNative    bool
	terrainIndices []uint32
	sceneTarget    C.GXDX11Target
	sceneCapture   C.GXDX11Capture
	sceneSamples   int
	assetMemory    AssetMemory
}

// Open creates a hardware device and a flip-model swap chain for a Win32 HWND.
func Open(window unsafe.Pointer, width, height int) (*Device, error) {
	if window == nil || !validSize(width, height) {
		return nil, fmt.Errorf("DX11 requires a window and a valid framebuffer size")
	}
	// The COM state belongs to C. In particular, the cgo draw calls
	// need not scan a Go object's collection of native pointers.
	native := (*C.GXDX11)(C.calloc(1, C.size_t(C.sizeof_GXDX11)))
	if native == nil {
		return nil, fmt.Errorf("allocate DX11 device state")
	}
	d := &Device{native: native, ownedNative: true}
	if err := check("initialize device and swap chain", C.gx_dx11_open(d.native, C.HWND(window), C.UINT(width), C.UINT(height))); err != nil {
		C.free(unsafe.Pointer(native))
		return nil, err
	}
	if err := d.initDraw(); err != nil {
		d.Close()
		return nil, err
	}
	if err := d.initDepthReader(); err != nil {
		d.Close()
		return nil, err
	}
	d.sceneSamples = int(C.gx_dx11_scene_samples(d.native))
	if err := d.initPost(); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

// AdapterName reports the adapter selected by DXGI.
func (d *Device) AdapterName() string {
	name := make([]uint16, len(d.native.adapter.Description))
	for i, unit := range d.native.adapter.Description {
		name[i] = uint16(unit)
	}
	return syscall.UTF16ToString(name)
}

// Resize recreates the back buffer. Skip drawing and resizing while minimized.
func (d *Device) Resize(width, height int) error {
	if d.native.swap == nil || !validSize(width, height) || d.sceneCapture.target != nil {
		return fmt.Errorf("DX11 resize requires an open device, no active scene pass and a valid framebuffer size")
	}
	return check("resize buffers", C.gx_dx11_resize(d.native, C.UINT(width), C.UINT(height)))
}

func (d *Device) Clear(color [4]float32) error {
	d.native.scaled_depth_sample = nil
	return check("clear back buffer", C.gx_dx11_clear(d.native, C.float(color[0]), C.float(color[1]), C.float(color[2]), C.float(color[3])))
}

// ClearColor changes the background while preserving scene depth.
func (d *Device) ClearColor(color [4]float32) error {
	return check("clear color", C.gx_dx11_clear_color(d.native, C.float(color[0]), C.float(color[1]), C.float(color[2]), C.float(color[3])))
}

func (d *Device) Present(vsync bool) error {
	var interval C.UINT
	if vsync {
		interval = 1
	}
	return check("present", C.gx_dx11_present(d.native, interval))
}

// Capture reads the back buffer before presentation. It synchronizes with the GPU.
func (d *Device) Capture() (*image.RGBA, error) {
	if d.native.target == nil {
		return nil, fmt.Errorf("DX11 capture requires an open back buffer")
	}
	pixels := image.NewRGBA(image.Rect(0, 0, int(d.native.width), int(d.native.height)))
	if err := check("capture back buffer", C.gx_dx11_read(d.native, unsafe.Pointer(&pixels.Pix[0]))); err != nil {
		return nil, err
	}
	return pixels, nil
}

func (d *Device) Close() {
	if !d.ownedNative {
		return
	}
	if d.sceneCapture.target != nil {
		C.gx_dx11_end_capture(d.native, &d.sceneCapture)
		d.sceneCapture = C.GXDX11Capture{}
	}
	C.gx_dx11_free_target(&d.sceneTarget)
	C.gx_dx11_close(d.native)
	C.free(unsafe.Pointer(d.native))
	d.native = new(C.GXDX11)
	d.ownedNative = false
}

func validSize(width, height int) bool {
	return width > 0 && height > 0 && width <= 16384 && height <= 16384
}

func check(operation string, result C.HRESULT) error {
	if result < 0 {
		return fmt.Errorf("DX11 %s: HRESULT 0x%08X", operation, uint32(result))
	}
	return nil
}

// DepthAt synchronizes one scene depth sample for an explicit click.
func (d *Device) DepthAt(x, y, width, height int) (float32, bool) {
	if width != int(d.native.width) || height != int(d.native.height) || x < 0 || y < 0 || x >= width || y >= height {
		return 0, false
	}
	var value C.float
	hr := C.gx_dx11_depth_at(d.native, C.UINT(x), C.UINT(y), &value)
	return d.sceneDepth(float32(value)), hr >= 0
}

// InViewport draws a UI model with depth independent of the world.
func (d *Device) InViewport(x, y, width, height int, draw func()) error {
	result := C.gx_dx11_preview(d.native, C.float(x), C.float(y), C.float(width), C.float(height))
	if err := check("begin preview viewport", result); err != nil {
		return err
	}
	defer C.gx_dx11_end_preview(d.native)
	draw()
	return nil
}

func (d *Device) RequestHover(slot, x, y int) error {
	return check("request hover depth", C.gx_dx11_request_hover(d.native, C.UINT(slot), C.UINT(x), C.UINT(y)))
}

func (d *Device) PollHover(slot int) (value float32, ready bool, err error) {
	var sample C.float
	result := C.gx_dx11_poll_hover(d.native, C.UINT(slot), &sample)
	return d.sceneDepth(float32(sample)), result == C.S_OK, check("poll hover depth", result)
}

// Target owns reusable color and depth surfaces for offscreen passes.
type Target struct {
	device *Device
	native C.GXDX11Target
}

func (d *Device) NewTarget(width, height int) (*Target, error) {
	if d.native.target == nil || !validSize(width, height) {
		return nil, fmt.Errorf("DX11 offscreen target requires an open device and valid dimensions")
	}
	target := &Target{device: d}
	if err := check("allocate offscreen target", C.gx_dx11_new_target(d.native, C.UINT(width), C.UINT(height), &target.native)); err != nil {
		return nil, err
	}
	return target, nil
}

func (t *Target) Close() { C.gx_dx11_free_target(&t.native) }

// Texture returns a borrowed color view, valid while the target is open.
func (t *Target) Texture() *Texture { return &Texture{view: t.native.texture, borrowed: true} }

func (t *Target) Capture(draw func()) error {
	return t.CaptureScene([4]float32{0, 0, 0, 1}, false, draw)
}

func (t *Target) CaptureScene(clear [4]float32, reverse bool, draw func()) error {
	d := t.device
	if d.native.target == nil || d.native.preview_viewport.Width != 0 {
		return fmt.Errorf("DX11 capture requires an open device outside a preview viewport")
	}
	var capture C.GXDX11Capture
	var reversed C.BOOL
	if reverse {
		reversed = 1
	}
	color := [4]C.float{C.float(clear[0]), C.float(clear[1]), C.float(clear[2]), C.float(clear[3])}
	if err := check("begin texture capture", C.gx_dx11_begin_capture(d.native, &t.native, &capture, reversed, &color[0])); err != nil {
		return err
	}
	defer C.gx_dx11_end_capture(d.native, &capture)
	draw()
	return nil
}

// CaptureTexture draws once and transfers ownership of the color view.
func (d *Device) CaptureTexture(width, height int, draw func()) (*Texture, error) {
	target, err := d.NewTarget(width, height)
	if err != nil {
		return nil, err
	}
	defer target.Close()
	if err := target.Capture(draw); err != nil {
		return nil, err
	}
	texture := &Texture{view: target.native.texture}
	target.native.texture = nil
	return texture, nil
}

// SetReverseDepth sets the depth clear and readback convention of the main target.
func (d *Device) SetReverseDepth(enabled bool) {
	d.native.reverse_depth = 0
	if enabled {
		d.native.reverse_depth = 1
	}
}

func (d *Device) sceneDepth(value float32) float32 {
	if d.native.reverse_depth != 0 {
		return 1 - value
	}
	return value
}

// Size returns the dimensions of the active render target.
func (d *Device) Size() (int, int) { return int(d.native.width), int(d.native.height) }

// CopyColor copies a top-left pixel region into a same-sized shader texture.
func (d *Device) CopyColor(texture *Texture, x, y, width, height int) error {
	if texture == nil || texture.borrowed || x < 0 || y < 0 || width <= 0 || height <= 0 {
		return fmt.Errorf("DX11 color copy requires an owned texture and a valid region")
	}
	return check("copy scene color", C.gx_dx11_copy_color(d.native,
		C.UINT(x), C.UINT(y), C.UINT(width), C.UINT(height), &texture.view))
}

// Finish waits for submitted work without reading back a frame or presenting.
func (d *Device) Finish() error {
	return check("wait for GPU", C.gx_dx11_finish(d.native))
}
