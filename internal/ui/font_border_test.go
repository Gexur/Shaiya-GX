package ui

import (
	"math"
	"os"
	"runtime"
	"testing"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// The baked border must equal eight black copies blended one after another.
func TestBakedBorderMatchesEightPasses(t *testing.T) {
	const aw, ah = 32, 32
	f := &Font{atlasW: aw, atlasH: ah, alpha: make([]byte, aw*ah)}
	g := glyph{x: 1, y: 1, w: 3, h: 4, bx: 10, by: 10}
	coverage := []byte{0, 255, 40, 128, 255, 0, 7, 200, 90, 255, 255, 13}
	for i, a := range coverage {
		f.alpha[(g.y+i/g.w)*aw+g.x+i%g.w] = a
	}
	for c := range f.glyphs {
		f.glyphs[c].bx = -1
	}
	f.glyphs['a'] = g
	const b = .5
	f.bakeBorderPixels(b)
	for y := 0; y < g.h+2; y++ {
		for x := 0; x < g.w+2; x++ {
			dst := 1.0 // white background
			for _, o := range borderOffsets {
				sx, sy := x-1-o[0], y-1-o[1]
				if sx >= 0 && sy >= 0 && sx < g.w && sy < g.h {
					a := b * float64(f.alpha[(g.y+sy)*aw+g.x+sx]) / 255
					dst *= 1 - a
				}
			}
			baked := 1 - float64(f.alpha[(g.by+y)*aw+g.bx+x])/255
			if math.Abs(baked-dst) > 1.0/255 {
				t.Fatalf("pixel %d,%d: baked %.4f, passes %.4f", x, y, baked, dst)
			}
		}
	}
}

func TestDefaultFontBorderAndHintedLoad(t *testing.T) {
	if textBorderAlpha != 0 {
		t.Fatalf("textBorderAlpha = %v, want 0", textBorderAlpha)
	}
	var data []byte
	for _, candidate := range []string{"fonts/LiberationSans-Regular.ttf", "../../build/client/data/fonts/ui.ttf"} {
		if b, err := os.ReadFile(candidate); err == nil {
			data = b
			break
		}
	}
	if len(data) == 0 {
		t.Skip("no local TTF fixture available")
	}
	f, err := loadFontData(data, 13, false, func(img.Texture) (*render.Texture, error) {
		return &render.Texture{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	f.SetBorder(textBorderAlpha)
	if f.borderAlpha != 0 {
		t.Fatalf("borderAlpha = %v, want 0", f.borderAlpha)
	}
	if f.Height != 13 {
		t.Fatalf("Height = %d, want 13", f.Height)
	}
	if g := f.glyphs['A']; g.w <= 0 || g.adv <= 0 {
		t.Fatalf("invalid glyph metrics for 'A': %+v", g)
	}
}

func TestWindowsGDIArialMetricParity(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows GDI only")
	}
	data, _, ok := loadSystemArialFont()
	if !ok {
		t.Skip("system Arial font not readable")
	}
	f, err := loadFontData(data, 15, false, func(img.Texture) (*render.Texture, error) {
		return &render.Texture{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("GDI 15px: Height=%d Ascent=%d A=%d H=%d e=%d l=%d",
		f.Height, f.Ascent, f.glyphs['A'].adv, f.glyphs['H'].adv, f.glyphs['e'].adv, f.glyphs['l'].adv)
	if f.Height != 15 || f.Ascent != 12 {
		t.Fatalf("metrics = (%d, %d), want (15, 12)", f.Height, f.Ascent)
	}
	if got := f.glyphs['A'].adv; got != 7 {
		t.Fatalf("'A' adv = %d, want 7", got)
	}
	if got := f.glyphs['H'].adv; got != 9 {
		t.Fatalf("'H' adv = %d, want 9", got)
	}
	if got := f.glyphs['e'].adv; got != 7 {
		t.Fatalf("'e' adv = %d, want 7", got)
	}
	if got := f.glyphs['l'].adv; got != 3 {
		t.Fatalf("'l' adv = %d, want 3", got)
	}
}
