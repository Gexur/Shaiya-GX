package dx11

/*
#include "device_windows.h"
*/
import "C"

import (
	"fmt"
	"unsafe"
)

const (
	MaxMapTextures      = 16
	MaxMapIndices       = 65536
	MaxSkinBatchIndices = 4 * MaxMapIndices
	MaxMapVertices      = 1 << 20
)

// MapVertex stores position and normal, each with one texture coordinate.
type MapVertex [2][4]float32

type MapAtlas struct {
	device          *Device
	view            *C.ID3D11ShaderResourceView
	count, capacity int
}

func (a *MapAtlas) Close() {
	if a.view != nil {
		C.gx_dx11_release_texture(a.view)
		a.device.assetMemory.MapAtlases -= uint64(a.capacity) * uint64(unsafe.Sizeof(MapVertex{}))
		*a = MapAtlas{}
	}
}

// AppendMapAtlas uploads only the newly discovered meshes. Resizing copies the
// resident prefix on the GPU and preserves all previously assigned offsets.
func (d *Device) AppendMapAtlas(a *MapAtlas, vertices []MapVertex) error {
	if len(vertices) == 0 {
		return nil
	}
	total := a.count + len(vertices)
	if total > MaxMapVertices {
		return fmt.Errorf("DX11 map atlas exceeds %d vertices", MaxMapVertices)
	}
	capacity := 0
	if total > a.capacity {
		capacity = max(a.capacity, 1024)
		for total > capacity {
			capacity *= 2
		}
	}
	if err := check("append map atlas", C.gx_dx11_map_atlas(d.native,
		(*C.float)(unsafe.Pointer(&vertices[0])), C.UINT(a.count), C.UINT(len(vertices)),
		C.UINT(capacity), &a.view)); err != nil {
		return err
	}
	if capacity != 0 {
		d.assetMemory.MapAtlases += uint64(capacity-a.capacity) * uint64(unsafe.Sizeof(MapVertex{}))
		a.device, a.capacity = d, capacity
	}
	a.count = total
	return nil
}

func (d *Device) DrawMapIndices(a *MapAtlas, indices []uint32, style MeshStyle) error {
	if a == nil || a.view == nil || len(indices) == 0 || len(indices) > MaxMapIndices {
		return fmt.Errorf("DX11 map draw requires resident vertices and valid indices")
	}
	if err := check("stream map indices", C.gx_dx11_stream_indices(d.native,
		(*C.UINT)(unsafe.Pointer(&indices[0])), C.UINT(len(indices)))); err != nil {
		return err
	}
	style.MapAtlas = a
	mesh := Mesh{index: d.native.indices, count: C.UINT(len(indices)), borrowed: true}
	return d.DrawMesh(&mesh, nil, [16]float32{}, style)
}

// MapPlacementLimit is the maximum number of placements drawn in one batch.
func (d *Device) MapPlacementLimit() int {
	if d.CanCompactMap() {
		return C.GX_DX11_MAX_MAP_PLACEMENTS
	}
	return MaxInstances
}

// CanCompactMap reports whether the device supports the GPU index path.
func (d *Device) CanCompactMap() bool { return d.native.map_compact != nil }

// DrawMapPlacements builds the ordered index list from resident mesh topology.
func (d *Device) DrawMapPlacements(a *MapAtlas, count, maxIndices int, style MeshStyle) error {
	limit := MaxMapIndices
	if style.MapSkin {
		limit = MaxSkinBatchIndices
	}
	if !d.CanCompactMap() || a == nil || a.view == nil || count <= 0 || count > limit || maxIndices <= 0 || maxIndices > count || len(style.MapTextures) == 0 {
		return fmt.Errorf("DX11 map placements require resident topology and valid index counts")
	}
	style.MapAtlas, style.MapMaxIndices = a, uint32(maxIndices)
	mesh := Mesh{count: C.UINT(count), borrowed: true}
	return d.DrawMesh(&mesh, nil, [16]float32{}, style)
}
