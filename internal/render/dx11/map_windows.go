package dx11

/*
#include "device_windows.h"
*/
import "C"

import (
	"fmt"
	"unsafe"
)

const MaxMapIndices = 65536

// MapVertex stores position and normal, each with one texture coordinate.
type MapVertex [2][4]float32

type MapAtlas struct {
	view *C.ID3D11ShaderResourceView
}

func (a *MapAtlas) Close() {
	if a.view != nil {
		C.gx_dx11_release_texture(a.view)
		a.view = nil
	}
}

func (d *Device) UploadMapAtlas(a *MapAtlas, vertices []MapVertex) error {
	var view *C.ID3D11ShaderResourceView
	if err := check("upload map atlas", C.gx_dx11_map_atlas(&d.native,
		(*C.float)(unsafe.Pointer(&vertices[0])), C.UINT(len(vertices)), &view)); err != nil {
		return err
	}
	a.Close()
	a.view = view
	return nil
}

func (d *Device) DrawMapIndices(a *MapAtlas, indices []uint32, style MeshStyle) error {
	if a == nil || a.view == nil || len(indices) == 0 || len(indices) > MaxMapIndices {
		return fmt.Errorf("DX11 map draw requires resident vertices and valid indices")
	}
	if err := check("stream map indices", C.gx_dx11_stream_indices(&d.native,
		(*C.UINT)(unsafe.Pointer(&indices[0])), C.UINT(len(indices)))); err != nil {
		return err
	}
	style.MapAtlas = a
	mesh := Mesh{index: d.native.indices, count: C.UINT(len(indices)), borrowed: true}
	return d.DrawMesh(&mesh, nil, [16]float32{}, style)
}
