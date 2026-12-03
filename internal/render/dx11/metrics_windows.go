package dx11

/*
#include "device_windows.h"
*/
import "C"

func (d *Device) BeginTiming() float64 { return float64(C.gx_dx11_begin_timing(d.native)) }
func (d *Device) EndTiming()           { C.gx_dx11_end_timing(d.native) }

func (d *Device) VideoMemory() (usage, capacity uint64) {
	return uint64(C.gx_dx11_memory(d.native)), uint64(d.native.adapter.DedicatedVideoMemory)
}

// AssetMemory counts requested bytes for DX11 resources owned by GX. DXGI
// usage also includes driver heaps, render targets and transient resources.
type AssetMemory struct {
	Textures, Meshes, TerrainSelections, MapAtlases uint64
}

func (d *Device) AssetMemory() AssetMemory { return d.assetMemory }
