// Package dx11 owns the Windows Direct3D device and its presentation surface.
package dx11

/*
#cgo LDFLAGS: -ld3d11 -ldxgi -ldxguid
#include "device_windows.h"
*/
import "C"

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Device must be used and closed on the window thread.
type Device struct {
	native C.GXDX11
}

// Open creates a hardware device and a flip-model swap chain for a Win32 HWND.
func Open(window unsafe.Pointer, width, height int) (*Device, error) {
	if window == nil || !validSize(width, height) {
		return nil, fmt.Errorf("DX11 requires a window and a valid framebuffer size")
	}
	d := new(Device)
	if err := check("initialize device and swap chain", C.gx_dx11_open(&d.native, C.HWND(window), C.UINT(width), C.UINT(height))); err != nil {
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
	if d.native.swap == nil || !validSize(width, height) {
		return fmt.Errorf("DX11 resize requires an open device and a valid framebuffer size")
	}
	return check("resize buffers", C.gx_dx11_resize(&d.native, C.UINT(width), C.UINT(height)))
}

func (d *Device) Clear(color [4]float32) error {
	return check("clear back buffer", C.gx_dx11_clear(&d.native, C.float(color[0]), C.float(color[1]), C.float(color[2]), C.float(color[3])))
}

func (d *Device) Present(vsync bool) error {
	var interval C.UINT
	if vsync {
		interval = 1
	}
	return check("present", C.gx_dx11_present(&d.native, interval))
}

func (d *Device) Close() {
	C.gx_dx11_close(&d.native)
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
