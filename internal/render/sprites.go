package render

import (
	"fmt"
	"slices"
	"strings"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Sprites batches textured quads in pixel coordinates (origin top-left),
// the space the original UI is laid out in. Blending is the D3D9 UI state
// SRCALPHA / INVSRCALPHA.
type Sprites struct {
	dx11Hover      func(int, int, int, int) (float32, bool)
	dx11QueueHover func(int, int) error
	dx11ResetHover func()
	dx11DepthAt    func(int, int, int, int) (float32, bool)
	dx11Draw       func([]spriteVertex, *Texture, *Texture, []*Texture, vulkan.SpriteOptions) error
	dx11Error      error

	clipRect                   [4]float32
	clipped                    bool
	prog                       uint32
	vao, vbo                   uint32
	uScreen, uMasked           int32
	uPixelScale                int32
	uCircle                    int32
	uGrayscale                 int32
	nameDepth                  float32
	depth                      *Texture
	depthValid                 bool
	depthReversed              bool
	depthReadValid             bool
	depthReadX, depthReadY     int
	depthReadValue             float32
	depthFrame                 uint64
	hoverDepth                 hoverDepthReadback
	verts                      []spriteVertex
	tex                        *Texture
	coreTextures               [8]*Texture
	coreTextureCount           int
	cap                        int
	vulkanFrame                *vulkan.Frame
	vulkanHoverPrevious        *vulkan.Frame
	vulkanHoverRequested       bool
	vulkanHoverX, vulkanHoverY int
	vulkanOptions              vulkan.SpriteOptions
	vulkanMask                 *Texture
}

type spriteVertex = vulkan.SpriteVertex

const spriteVertexBytes = int(unsafe.Sizeof(spriteVertex{}))

// NewVulkanSprites uses GX's usual sprite batching with a Vulkan frame target.
// The caller owns the target and any textures sent to it.
func (s *Sprites) SetVulkanFrame(frame *vulkan.Frame) {
	if frame != s.vulkanFrame {
		s.vulkanHoverPrevious = s.vulkanFrame
	}
	s.vulkanFrame = frame
}

func NewVulkanSprites(maxQuads int, frame *vulkan.Frame) *Sprites {
	return &Sprites{cap: maxQuads, nameDepth: -1, vulkanFrame: frame}
}

func NewSprites(maxQuads int) (*Sprites, error) {
	vertexSource, fragmentSource := shaders.SpriteVertex, shaders.SpriteFragment
	if gl.Core33 {
		const version = "#version 450 core"
		const header = version + "\n#define GX_GL33_SPRITE"
		vertexSource = strings.Replace(vertexSource, version, header, 1)
		fragmentSource = strings.Replace(fragmentSource, version, header, 1)
	}
	p, err := Program("UI sprites", vertexSource, fragmentSource)
	if err != nil {
		return nil, err
	}
	s := &Sprites{prog: p, uScreen: gl.GetUniformLocation(p, gl.Str("screen\x00")), uPixelScale: gl.GetUniformLocation(p, gl.Str("pixelScale\x00")), cap: maxQuads, nameDepth: -1}
	s.uMasked = gl.GetUniformLocation(p, gl.Str("masked\x00"))
	s.uCircle = gl.GetUniformLocation(p, gl.Str("circle\x00"))
	s.uGrayscale = gl.GetUniformLocation(p, gl.Str("grayscale\x00"))
	gl.CreateBuffers(1, &s.vbo)
	gl.NamedBufferStorage(s.vbo, maxQuads*6*spriteVertexBytes, nil, gl.DYNAMIC_STORAGE_BIT)
	addGPUBytes(uint64(maxQuads * 6 * spriteVertexBytes))
	gl.CreateVertexArrays(1, &s.vao)
	gl.VertexArrayVertexBuffer(s.vao, 0, s.vbo, 0, int32(spriteVertexBytes))
	var vertex spriteVertex
	offsets := [4]uintptr{unsafe.Offsetof(vertex.Position), unsafe.Offsetof(vertex.UV), unsafe.Offsetof(vertex.Color), unsafe.Offsetof(vertex.Label)}
	for i, n := range []int32{2, 2, 4, 2} {
		gl.EnableVertexArrayAttrib(s.vao, uint32(i))
		gl.VertexArrayAttribFormat(s.vao, uint32(i), n, gl.FLOAT, false, uint32(offsets[i]))
		gl.VertexArrayAttribBinding(s.vao, uint32(i), 0)
	}
	if gl.Core33 {
		gl.EnableVertexArrayAttrib(s.vao, 4)
		gl.VertexArrayAttribIFormat(s.vao, 4, 1, gl.UNSIGNED_INT, uint32(unsafe.Offsetof(vertex.TextureSlot)))
		gl.VertexArrayAttribBinding(s.vao, 4, 0)
		// Units 1 and 2 belong to the portrait mask and world depth.
		for slot := range s.coreTextures {
			name := fmt.Sprintf("spriteTextures[%d]\x00", slot)
			gl.ProgramUniform1i(p, gl.GetUniformLocation(p, gl.Str(name)), int32(coreSpriteUnit(slot)))
		}
	}
	return s, nil
}

func (s *Sprites) Delete() {
	if s == nil {
		return
	}
	if s.dx11Draw != nil || s.vulkanFrame != nil {
		*s = Sprites{}
		return
	}
	if s.prog == 0 {
		return
	}
	s.ResetHoverDepth()
	s.depth.Delete()
	gl.DeleteVertexArrays(1, &s.vao)
	gl.DeleteBuffers(1, &s.vbo)
	gl.DeleteProgram(s.prog)
	removeGPUBytes(uint64(s.cap * 6 * spriteVertexBytes))
	*s = Sprites{}
}

// Begin starts a frame of w x h pixels.
func (s *Sprites) Begin(w, h int) {
	s.clipped = false
	if s.dx11Draw != nil || s.vulkanFrame != nil {
		s.vulkanOptions = vulkan.SpriteOptions{Size: [2]float32{float32(w), float32(h)}, PixelScale: float32(uiPixelScale)}
		s.vulkanMask = nil
		return
	}
	gl.UseProgram(s.prog)
	gl.Uniform2f(s.uScreen, float32(w), float32(h))
	gl.Uniform1f(s.uPixelScale, float32(uiPixelScale))
	gl.BindVertexArray(s.vao)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	gl.Disable(gl.DEPTH_TEST)
}

// Draw queues a quad at (x,y) of size (w,h) with texture rect (u0,v0)-(u1,v1).
func (s *Sprites) Draw(t *Texture, x, y, w, h, u0, v0, u1, v1 float32, rgba [4]float32) {
	s.draw(t, x, y, w, h, u0, v0, u1, v1, rgba, 0)
}

// DrawFlat draws a solid quad without interrupting the active texture batch.
func (s *Sprites) DrawFlat(fallback *Texture, x, y, w, h float32, rgba [4]float32) {
	t := s.tex
	if t == nil {
		t = fallback
	}
	s.draw(t, x, y, w, h, 0, 0, 1, 1, rgba, 1)
}

func (s *Sprites) draw(t *Texture, x, y, w, h, u0, v0, u1, v1 float32, rgba [4]float32, flat float32) {
	if s.clipped {
		left, top := max(x, s.clipRect[0]), max(y, s.clipRect[1])
		right, bottom := min(x+w, s.clipRect[2]), min(y+h, s.clipRect[3])
		if right <= left || bottom <= top {
			return
		}
		du, dv := u1-u0, v1-v0
		u0, u1 = u0+du*(left-x)/w, u0+du*(right-x)/w
		v0, v1 = v0+dv*(top-y)/h, v0+dv*(bottom-y)/h
		x, y, w, h = left, top, right-left, bottom-top
	}
	slot := s.reserve(t, 6)
	v := func(px, py, u, vv float32) {
		s.verts = append(s.verts, spriteVertex{
			Position: [2]float32{px, py}, UV: [2]float32{u, vv}, Color: rgba, Label: [2]float32{s.nameDepth, flat}, TextureSlot: slot,
		})
	}
	v(x, y, u0, v0)
	v(x+w, y, u1, v0)
	v(x+w, y+h, u1, v1)
	v(x, y, u0, v0)
	v(x+w, y+h, u1, v1)
	v(x, y+h, u0, v1)
}

func (s *Sprites) reserve(t *Texture, vertices int) uint32 {
	dx11Batch := s.dx11Draw != nil && s.vulkanOptions.MaskMode == 0
	if (dx11Batch || gl.Core33 && s.vulkanFrame == nil && s.prog != 0) && t != nil {
		if len(s.verts)+vertices > s.cap*6 || s.tex == nil && len(s.verts) != 0 ||
			(dx11Batch && s.tex != nil && s.tex.repeat != t.repeat) {
			s.Flush()
		}
		slot := slices.Index(s.coreTextures[:s.coreTextureCount], t)
		if slot < 0 {
			if s.coreTextureCount == len(s.coreTextures) {
				s.Flush()
			}
			slot = s.coreTextureCount
			s.coreTextures[slot] = t
			s.coreTextureCount++
		}
		s.tex = t
		return uint32(slot)
	}
	if s.tex != t || len(s.verts)+vertices > s.cap*6 {
		s.Flush()
		s.tex = t
	}
	return 0
}

// DrawImage draws a whole texture at its pixel size.
func (s *Sprites) DrawImage(t *Texture, x, y float32) {
	s.Draw(t, x, y, float32(t.W), float32(t.H), 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
}

// DrawMasked draws a framebuffer snapshot through the original UI alpha mask.
func (s *Sprites) DrawMasked(t, mask *Texture, x, y float32) {
	s.Flush()
	s.setMask(1, mask)
	s.Draw(t, x, y, float32(mask.W), float32(mask.H), 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
	s.Flush()
	s.setMask(0, nil)
}

// DrawPortrait uses Phoenix's final 55x53 ellipse; the offscreen snapshot
// remains square. The original 64px mask includes unrelated rim padding.
func (s *Sprites) DrawPortrait(t *Texture, x, y, w, h float32) {
	s.Flush()
	s.setMask(2, nil)
	s.Draw(t, x, y, w, h, 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
	s.Flush()
	s.setMask(0, nil)
}

func (s *Sprites) setMask(mode int32, mask *Texture) {
	if s.dx11Draw != nil || s.vulkanFrame != nil {
		s.vulkanOptions.MaskMode, s.vulkanMask = mode, mask
		return
	}
	gl.Uniform1i(s.uMasked, mode)
	if mask != nil {
		gl.BindTextureUnit(1, mask.ID)
	}
}

func coreSpriteUnit(slot int) uint32 {
	if slot == 0 {
		return 0
	}
	return uint32(slot + 2)
}

func (s *Sprites) Flush() {
	if len(s.verts) == 0 || s.tex == nil {
		s.verts = s.verts[:0]
		return
	}
	if s.dx11Draw != nil {
		if s.dx11Error == nil {
			options := s.vulkanOptions
			options.Repeat = s.tex.repeat
			s.dx11Error = s.dx11Draw(s.verts, s.tex, s.vulkanMask, s.coreTextures[:s.coreTextureCount], options)
			if s.dx11Error == nil {
				drawCalls++
			}
		}
		clear(s.coreTextures[:s.coreTextureCount])
		s.coreTextureCount = 0
	} else if s.vulkanFrame != nil {
		options := s.vulkanOptions
		options.Repeat = s.tex.repeat
		if s.vulkanFrame.Add(s.verts, s.tex.vulkan, s.vulkanMask.vulkanSprite(), options) {
			drawCalls++
		}
	} else {
		gl.NamedBufferSubData(s.vbo, 0, len(s.verts)*spriteVertexBytes, unsafe.Pointer(&s.verts[0]))
		if gl.Core33 {
			var previous int32
			gl.GetIntegerv(gl.ACTIVE_TEXTURE, &previous)
			for slot, texture := range s.coreTextures[:s.coreTextureCount] {
				gl.ActiveTexture(gl.TEXTURE0 + coreSpriteUnit(slot))
				gl.BindTexture(gl.TEXTURE_2D, texture.ID)
			}
			gl.ActiveTexture(uint32(previous))
			clear(s.coreTextures[:s.coreTextureCount])
			s.coreTextureCount = 0
		} else {
			gl.BindTextureUnit(0, s.tex.ID)
		}
		gl.DrawArrays(gl.TRIANGLES, 0, int32(len(s.verts)))
		drawCalls++
	}
	s.verts = s.verts[:0]
}

// End flushes the remaining quads.
func (s *Sprites) End() { s.Flush() }

// AdditiveBlend scopes the native additive UI blend until AlphaBlend.
func (s *Sprites) AdditiveBlend(sourceAlpha bool) {
	s.Flush()
	if s.dx11Draw != nil || s.vulkanFrame != nil {
		s.vulkanOptions.Blend = vulkan.SpriteAdd
		if sourceAlpha {
			s.vulkanOptions.Blend = vulkan.SpriteAddAlpha
		}
		return
	}
	source := uint32(gl.ONE)
	if sourceAlpha {
		source = gl.SRC_ALPHA
	}
	gl.BlendFunc(source, gl.ONE)
}

func (s *Sprites) AlphaBlend() {
	s.Flush()
	if s.dx11Draw != nil || s.vulkanFrame != nil {
		s.vulkanOptions.Blend = vulkan.SpriteAlpha
		return
	}
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
}

// DrawGrayscale scopes desaturation to this quad and restores color batching.
func (s *Sprites) DrawGrayscale(t *Texture, x, y, w, h, u0, v0, u1, v1 float32, rgba [4]float32) {
	s.Flush()
	s.setGrayscale(true)
	s.Draw(t, x, y, w, h, u0, v0, u1, v1, rgba)
	s.Flush()
	s.setGrayscale(false)
}

func (s *Sprites) setGrayscale(enabled bool) {
	if s.dx11Draw != nil || s.vulkanFrame != nil {
		s.vulkanOptions.Grayscale = enabled
		return
	}
	var mode int32
	if enabled {
		mode = 1
	}
	gl.ProgramUniform1i(s.prog, s.uGrayscale, mode)
}

// DrawAdditive draws an additive sprite between ordered alpha batches.
func (s *Sprites) DrawAdditive(texture *Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32, useAlpha bool) {
	s.Flush()
	if s.dx11Draw != nil || s.vulkanFrame != nil {
		s.vulkanOptions.Blend = vulkan.SpriteAdd
		if useAlpha {
			s.vulkanOptions.Blend = vulkan.SpriteAddAlpha
		}
		s.Draw(texture, x, y, w, h, u0, v0, u1, v1, tint)
		s.Flush()
		s.vulkanOptions.Blend = vulkan.SpriteAlpha
		return
	}
	source := uint32(gl.ONE)
	if useAlpha {
		source = gl.SRC_ALPHA
	}
	gl.BlendFunc(source, gl.ONE)
	s.Draw(texture, x, y, w, h, u0, v0, u1, v1, tint)
	s.Flush()
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
}

func (s *Sprites) DX11Error() error { return s.dx11Error }
