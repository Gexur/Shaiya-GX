package dx11

/*
#cgo LDFLAGS: -ld3dcompiler
#include "device_windows.h"
*/
import "C"

import (
	_ "embed"
	"fmt"
	"unsafe"
)

//go:embed draw.hlsl
var drawShader string

// Vertex is in object space for DrawMesh and Direct3D clip space for Draw.
type Vertex struct {
	Position [4]float32
	UV       [2]float32
	Color    [4]float32
}

// Texture is an immutable shader resource owned by its caller.
type Texture struct {
	view *C.ID3D11ShaderResourceView
}

func (d *Device) initDraw() error {
	var diagnostics *C.ID3DBlob
	result := C.gx_dx11_init_draw(&d.native, (*C.char)(unsafe.Pointer(unsafe.StringData(drawShader))), C.size_t(len(drawShader)), &diagnostics)
	if diagnostics != nil {
		defer C.gx_dx11_release_blob(diagnostics)
	}
	err := check("initialize draw pipeline", result)
	if err != nil && diagnostics != nil {
		return fmt.Errorf("%w: %s", err, C.GoString(C.gx_dx11_blob_text(diagnostics)))
	}
	return err
}

func (d *Device) UploadRGBA(width, height int, pixels []byte) (*Texture, error) {
	if d.native.swap == nil || !validSize(width, height) || len(pixels) != width*height*4 {
		return nil, fmt.Errorf("DX11 upload requires an open device and tightly packed RGBA pixels")
	}
	texture := new(Texture)
	result := C.gx_dx11_texture(&d.native, C.UINT(width), C.UINT(height), unsafe.Pointer(&pixels[0]), &texture.view)
	if err := check("upload texture", result); err != nil {
		return nil, err
	}
	return texture, nil
}

func (t *Texture) Close() {
	if t.view != nil {
		C.gx_dx11_release_texture(t.view)
		t.view = nil
	}
}

// Draw submits textured triangles. Opaque geometry can enable depth testing;
// with depth disabled the draw is composited over the back buffer.
func (d *Device) Draw(vertices []Vertex, texture *Texture, depth bool) error {
	if len(vertices) == 0 {
		return nil
	}
	if len(vertices)%3 != 0 || len(vertices) > 1<<24 || texture == nil || texture.view == nil {
		return fmt.Errorf("DX11 draw requires complete triangles and an open texture")
	}
	var enableDepth C.BOOL
	if depth {
		enableDepth = 1
	}
	return check("draw triangles", C.gx_dx11_draw(&d.native, (*C.GXDX11Vertex)(unsafe.Pointer(&vertices[0])), C.UINT(len(vertices)), texture.view, enableDepth))
}

// Mesh keeps immutable indexed geometry on the device.
type Mesh struct {
	vertex, index *C.ID3D11Buffer
	count         C.UINT
}

func (d *Device) UploadMesh(vertices []Vertex, indices []uint32) (*Mesh, error) {
	if d.native.swap == nil || len(vertices) == 0 || len(vertices) > 1<<24 ||
		len(indices) == 0 || len(indices) > 1<<26 || len(indices)%3 != 0 {
		return nil, fmt.Errorf("DX11 mesh requires an open device and complete indexed triangles")
	}
	for _, index := range indices {
		if index >= uint32(len(vertices)) {
			return nil, fmt.Errorf("DX11 mesh index %d exceeds vertex count %d", index, len(vertices))
		}
	}
	mesh := &Mesh{count: C.UINT(len(indices))}
	result := C.gx_dx11_mesh(&d.native, (*C.GXDX11Vertex)(unsafe.Pointer(&vertices[0])), C.UINT(len(vertices)),
		(*C.UINT)(unsafe.Pointer(&indices[0])), mesh.count, &mesh.vertex, &mesh.index)
	if err := check("upload mesh", result); err != nil {
		return nil, err
	}
	return mesh, nil
}

func (m *Mesh) Close() {
	if m.vertex != nil {
		C.gx_dx11_release_buffer(m.vertex)
		C.gx_dx11_release_buffer(m.index)
		*m = Mesh{}
	}
}

// DrawMesh transforms object positions with a column-major matrix and depth-tests the result.
func (d *Device) DrawMesh(mesh *Mesh, texture *Texture, clipFromObject [16]float32) error {
	if mesh == nil || mesh.vertex == nil || texture == nil || texture.view == nil {
		return fmt.Errorf("DX11 indexed draw requires an open mesh and texture")
	}
	return check("draw indexed mesh", C.gx_dx11_draw_mesh(&d.native, mesh.vertex, mesh.index, mesh.count, texture.view, (*C.float)(unsafe.Pointer(&clipFromObject[0]))))
}
