package render

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// The compatibility shaders address rows with a shift of ten bits.
const vertexTextureWidth = 1 << 10
const vertexTexelSize = 4 * 4

type vertexTexels struct {
	id   uint32
	rows int
}

func vertexTexelRows(texels int) int {
	return (texels + vertexTextureWidth - 1) / vertexTextureWidth
}

// upload stores complete rows and a partial last row without padding the
// caller's data. Some 3.3 contexts fail to sample the equivalent buffer texture.
func (t *vertexTexels) upload(integer bool, texels int, data unsafe.Pointer) {
	internal, format, kind := int32(gl.RGBA32F), uint32(gl.RGBA), uint32(gl.FLOAT)
	if integer {
		internal, format, kind = gl.RGBA32I, gl.RGBA_INTEGER, gl.INT
	}
	if t.id == 0 {
		gl.GenTextures(1, &t.id)
		gl.BindTexture(gl.TEXTURE_2D, t.id)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	} else {
		gl.BindTexture(gl.TEXTURE_2D, t.id)
	}
	rows := vertexTexelRows(texels)
	if rows > t.rows {
		gl.TexImage2D(gl.TEXTURE_2D, 0, internal, vertexTextureWidth, int32(rows), 0, format, kind, nil)
		removeGPUBytes(uint64(t.rows * vertexTextureWidth * vertexTexelSize))
		addGPUBytes(uint64(rows * vertexTextureWidth * vertexTexelSize))
		t.rows = rows
	}
	full, tail := texels/vertexTextureWidth, texels%vertexTextureWidth
	if full != 0 {
		gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, 0, vertexTextureWidth, int32(full), format, kind, data)
	}
	if tail != 0 {
		gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, int32(full), int32(tail), 1, format, kind,
			unsafe.Add(data, full*vertexTextureWidth*vertexTexelSize))
	}
}

// uploadFloatRange rewrites a set of resident float texels without touching the
// rest of the atlas. The caller binds the atlas and owns its allocation.
func (t *vertexTexels) uploadFloatRange(first, count int, data unsafe.Pointer) {
	for count > 0 {
		row, col := first/vertexTextureWidth, first%vertexTextureWidth
		width := min(count, vertexTextureWidth-col)
		rows := 1
		if width == vertexTextureWidth {
			rows = count / vertexTextureWidth
		}
		gl.TexSubImage2D(gl.TEXTURE_2D, 0, int32(col), int32(row), int32(width), int32(rows), gl.RGBA, gl.FLOAT, data)
		written := width * rows
		first += written
		count -= written
		if count > 0 {
			data = unsafe.Add(data, written*vertexTexelSize)
		}
	}
}

func (t *vertexTexels) delete() {
	if t.id != 0 {
		gl.DeleteTextures(1, &t.id)
		removeGPUBytes(uint64(t.rows * vertexTextureWidth * vertexTexelSize))
	}
	*t = vertexTexels{}
}
