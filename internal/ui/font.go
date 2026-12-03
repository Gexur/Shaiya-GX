// Package ui is the client's 2D interface: the original windows rebuilt
// from their Game.exe constructors (docs/ui.md), drawn with render.Sprites
// in screen pixels like the D3D9 client.
package ui

import (
	"fmt"
	"image"
	"image/draw"
	"math"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// textBorderAlpha is the default opacity of the black border drawn around UI text (0 matches original D3DXFont).
const textBorderAlpha = 0

// Font uses a fast Latin-1 atlas and shaped Unicode fallback. Height follows D3DXCreateFont with a
// positive height: the cell (ascent + descent) is Height pixels.
type Font struct {
	uploadTexture func(img.Texture) (*render.Texture, error)
	tex           *render.Texture
	glyphs        [256]glyph
	unicode       *unicodeFont
	Ascent        int
	Height        int
	atlasW        float32
	atlasH        float32
	borderAlpha   float32
	// alpha keeps the CPU atlas; its lower half holds every glyph's soft
	// border baked for bakedBorder, so a border costs one quad, not eight.
	alpha       []byte
	bakedBorder float32
	borderReady bool
}

type glyph struct {
	x, y, w, h int // atlas rect
	bx, by     int // baked border rect (w+2 x h+2), or bx < 0 when absent
	ox, oy     int // offset from pen (x) and cell top (y)
	adv        int
}

// LoadFont loads data/fonts resources beside the game (or SHAIYA_DATA for fixtures).
func LoadFont(cellHeight int) (*Font, error) {
	source, err := externalFontSource()
	if err != nil {
		return nil, err
	}
	return source.Load(cellHeight)
}

func gdiCellPointSize(m font.Metrics, cellHeight int, pixelSize bool) float64 {
	if pixelSize {
		return float64(cellHeight)
	}
	cell := float64(m.Ascent+m.Descent) / 64
	size := math.Floor(100 * float64(cellHeight) / cell)
	if size > 1 && cell > 100 {
		size--
	}
	return max(1.0, size)
}

// openFontFace rasterizes TrueType fonts with bytecode hinting and falls back
// to opentype for CFF/OTF faces.
func openFontFace(data []byte, cellHeight int, pixelSize bool) (font.Face, float64, int, error) {
	if tt, err := truetype.Parse(data); err == nil {
		probe := truetype.NewFace(tt, &truetype.Options{Size: 100, DPI: 72, Hinting: font.HintingNone})
		size := gdiCellPointSize(probe.Metrics(), cellHeight, pixelSize)
		probe.Close()
		face := truetype.NewFace(tt, &truetype.Options{Size: size, DPI: 72, Hinting: font.HintingFull})
		height := cellHeight
		if pixelSize {
			height = (face.Metrics().Ascent + face.Metrics().Descent).Round()
		}
		return face, size, height, nil
	}
	ft, err := opentype.Parse(data)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("font: %w", err)
	}
	probe, err := opentype.NewFace(ft, &opentype.FaceOptions{Size: 100, DPI: 72})
	if err != nil {
		return nil, 0, 0, err
	}
	size := gdiCellPointSize(probe.Metrics(), cellHeight, pixelSize)
	probe.Close()
	face, err := opentype.NewFace(ft, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, 0, 0, err
	}
	height := cellHeight
	if pixelSize {
		height = (face.Metrics().Ascent + face.Metrics().Descent).Round()
	}
	return face, size, height, nil
}

func loadFontData(data []byte, cellHeight int, pixelSize bool, upload func(img.Texture) (*render.Texture, error)) (*Font, error) {
	const aw, ah = 512, 512
	const glyphRows = ah / 2 // lower half: baked borders

	var f *Font
	var emSize float32
	if glyphs, alpha, height, ascent, gdiEm, ok := rasterizeGDIFont(data, cellHeight, pixelSize); ok {
		f = &Font{Height: height, Ascent: ascent, glyphs: glyphs, alpha: alpha}
		emSize = gdiEm
	} else {
		face, size, height, err := openFontFace(data, cellHeight, pixelSize)
		if err != nil {
			return nil, err
		}
		defer face.Close()
		f = &Font{Height: height, Ascent: face.Metrics().Ascent.Round()}
		emSize = float32(size)
		atlas := image.NewAlpha(image.Rect(0, 0, aw, ah))
		px, py, rowH := 1, 1, 0
		for c := 32; c < 256; c++ {
			r := rune(c) // Latin-1
			dr, mask, mp, adv, ok := face.Glyph(fixed.P(0, f.Ascent), r)
			if !ok {
				continue
			}
			g := glyph{adv: adv.Round(), w: dr.Dx(), h: dr.Dy(), ox: dr.Min.X, oy: dr.Min.Y}
			if g.w > 0 && g.h > 0 {
				if px+g.w+1 > aw {
					px, py, rowH = 1, py+rowH+1, 0
				}
				if py+g.h+1 > glyphRows {
					return nil, fmt.Errorf("font atlas full")
				}
				draw.Draw(atlas, image.Rect(px, py, px+g.w, py+g.h), mask, mp, draw.Src)
				g.x, g.y = px, py
				px += g.w + 1
				rowH = max(rowH, g.h)
			}
			f.glyphs[c] = g
		}
		f.alpha = atlas.Pix
	}
	var err error
	f.unicode, err = newUnicodeFont(data, emSize, f.Height, f.Ascent)
	if err != nil {
		return nil, err
	}
	// Border cells keep a one-pixel gap so bilinear neighbours stay empty.
	bx, by, bRow, fits := 1, glyphRows+1, 0, true
	for c := range f.glyphs {
		g := &f.glyphs[c]
		g.bx = -1
		if g.w <= 0 || g.h <= 0 || !fits {
			continue
		}
		if bx+g.w+3 > aw {
			bx, by, bRow = 1, by+bRow+1, 0
		}
		if by+g.h+3 > ah {
			fits = false
			continue
		}
		g.bx, g.by = bx, by
		bx += g.w + 3
		bRow = max(bRow, g.h+2)
	}
	f.borderReady = fits
	f.atlasW, f.atlasH = aw, ah
	f.uploadTexture = upload
	f.unicode.upload = upload
	if err := f.upload(); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *Font) upload() error {
	aw, ah := int(f.atlasW), int(f.atlasH)
	rgba := &img.RGBA{W: aw, H: ah, Pix: make([]byte, aw*ah*4)}
	for i, a := range f.alpha {
		rgba.Pix[i*4], rgba.Pix[i*4+1], rgba.Pix[i*4+2], rgba.Pix[i*4+3] = 255, 255, 255, a
	}
	texture, err := f.uploadTexture(img.Texture{RGBA: rgba})
	if err != nil {
		return err
	}
	if f.tex != nil {
		f.tex.Delete()
	}
	f.tex = texture
	return nil
}

var borderOffsets = [8][2]int{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}}

// bakeBorder composites the eight one-pixel black copies exactly as blending
// them does: coverage = 1 - prod(1 - b*alpha(p-o)).
func (f *Font) bakeBorder(b float32) {
	f.bakeBorderPixels(b)
	f.upload()
}

func (f *Font) bakeBorderPixels(b float32) {
	aw := int(f.atlasW)
	for _, g := range f.glyphs {
		if g.bx < 0 {
			continue
		}
		for y := 0; y < g.h+2; y++ {
			for x := 0; x < g.w+2; x++ {
				keep := float32(1)
				for _, o := range borderOffsets {
					sx, sy := x-1-o[0], y-1-o[1]
					if sx >= 0 && sy >= 0 && sx < g.w && sy < g.h {
						keep *= 1 - b*float32(f.alpha[(g.y+sy)*aw+g.x+sx])/255
					}
				}
				f.alpha[(g.by+y)*aw+g.bx+x] = byte((1-keep)*255 + .5)
			}
		}
	}
	f.bakedBorder = b
}

// SetBorder sets the opacity of the black border drawn around the text (0 disables it).
// The border is baked here, outside any sprite batch, so no queued quad can
// reference a replaced atlas.
func (f *Font) SetBorder(alpha float32) {
	f.borderAlpha = alpha
	if alpha > 0 && f.borderReady && f.bakedBorder != alpha {
		f.bakeBorder(alpha)
	}
}

// Width is the advance of s in pixels.
func (f *Font) Width(s string) int {
	if f.unicode != nil && needsUnicode(s) {
		return f.unicode.layout(s).width
	}
	w := 0
	for _, r := range s {
		if r < 256 {
			w += f.glyphs[r].adv
		}
	}
	return w
}

// DrawOutlined follows Phoenix's black-outlined fixed-pixel nameplates.
func (f *Font) DrawOutlined(s render.QuadDrawer, text string, x, y int, tint [4]float32) {
	for _, offset := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		f.drawText(s, text, float32(x+offset[0]), float32(y+offset[1]), 1, [4]float32{0, 0, 0, tint[3]}, 0, false)
	}
	f.drawText(s, text, float32(x), float32(y), 1, tint, 0, false)
}

// DrawName uses the US EP4 single foreground and four one-pixel outline passes.
func (f *Font) DrawName(s render.QuadDrawer, text string, x, y int, tint [4]float32) {
	f.DrawOutlined(s, text, x, y, tint)
}

// Draw renders UTF-8 text with its cell top-left at (x, y), clipped to
// maxW pixels when maxW > 0.
func (f *Font) Draw(s render.QuadDrawer, text string, x, y int, rgba [4]float32, maxW int) {
	f.DrawScaled(s, text, float32(x), float32(y), 1, rgba, maxW)
}

// DrawScaled keeps tooltip text and frame together on small viewports.
func (f *Font) DrawScaled(s render.QuadDrawer, text string, x, y, scale float32, rgba [4]float32, maxW int) {
	if f.borderAlpha > 0 && (rgba[0] != 0 || rgba[1] != 0 || rgba[2] != 0) && rgba[3] > 0 {
		// One-pixel soft black border so every UI text stays readable on any plate.
		// Opaque Latin-1 text at 1:1 uses the baked border (same pixels, one quad).
		if rgba[3] == 1 && scale == 1 && f.borderReady && f.bakedBorder == f.borderAlpha && !(f.unicode != nil && needsUnicode(text)) {
			f.drawBakedBorder(s, text, x, y, maxW)
		} else {
			ink := [4]float32{0, 0, 0, rgba[3] * f.borderAlpha}
			for _, o := range borderOffsets {
				f.drawText(s, text, x+float32(o[0])*scale, y+float32(o[1])*scale, scale, ink, maxW, true)
			}
		}
	}
	f.drawText(s, text, x, y, scale, rgba, maxW, false)
}

func (f *Font) drawText(s render.QuadDrawer, text string, x, y, scale float32, rgba [4]float32, maxW int, monochromeOnly bool) {
	if scale == 1 {
		x = float32(math.Round(float64(x)))
		y = float32(math.Round(float64(y)))
	}
	if f.unicode != nil && needsUnicode(text) {
		f.unicode.draw(s, text, x, y, scale, rgba, maxW, monochromeOnly)
		return
	}
	pen := 0
	for _, r := range text {
		if r >= 256 {
			r = '?'
		}
		g := f.glyphs[r]
		if maxW > 0 && pen+g.adv > maxW {
			return
		}
		if g.w > 0 {
			s.Draw(f.tex, x+float32(pen+g.ox)*scale, y+float32(g.oy)*scale, float32(g.w)*scale, float32(g.h)*scale, float32(g.x)/f.atlasW, float32(g.y)/f.atlasH, float32(g.x+g.w)/f.atlasW, float32(g.y+g.h)/f.atlasH, rgba)
		}
		pen += g.adv
	}
}

func (f *Font) drawBakedBorder(s render.QuadDrawer, text string, x, y float32, maxW int) {
	ink := [4]float32{0, 0, 0, 1}
	pen := 0
	for _, r := range text {
		if r >= 256 {
			r = '?'
		}
		g := f.glyphs[r]
		if maxW > 0 && pen+g.adv > maxW {
			return
		}
		if g.bx >= 0 {
			s.Draw(f.tex, x+float32(pen+g.ox-1), y+float32(g.oy-1), float32(g.w+2), float32(g.h+2), float32(g.bx)/f.atlasW, float32(g.by)/f.atlasH, float32(g.bx+g.w+2)/f.atlasW, float32(g.by+g.h+2)/f.atlasH, ink)
		}
		pen += g.adv
	}
}

func (f *Font) Delete() {
	if f != nil && f.unicode != nil {
		f.unicode.delete()
	}
	if f != nil && f.tex != nil {
		f.tex.Delete()
		f.tex = nil
	}
}
