package ui

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type recordedQuad struct {
	tex            *render.Texture
	x, y, w, h     float32
	u0, v0, u1, v1 float32
	tint           [4]float32
}

type quadRecorder struct {
	quads []recordedQuad
}

func (q *quadRecorder) Draw(tex *render.Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32) {
	q.quads = append(q.quads, recordedQuad{tex: tex, x: x, y: y, w: w, h: h, u0: u0, v0: v0, u1: u1, v1: v1, tint: tint})
}

func (q *quadRecorder) DrawImage(tex *render.Texture, x, y float32) {}

func (q *quadRecorder) Flush() {}

func testItemCountFont() *Font {
	f := &Font{
		tex:    &render.Texture{},
		Height: 13,
		atlasW: 64,
		atlasH: 64,
	}
	for c := range f.glyphs {
		f.glyphs[c].bx = -1
	}
	f.glyphs[' '] = glyph{bx: -1, adv: 3}
	for c := '0'; c <= '9'; c++ {
		f.glyphs[c] = glyph{x: 1, y: 1, w: 5, h: 9, bx: -1, adv: 6}
	}
	return f
}

func assertNineSlice(t *testing.T, quads []recordedQuad, tip *render.Texture, xs, ys [4]float32) {
	t.Helper()
	uv := [4]float32{0, .125, .875, 1}
	idx := 0
	for row := range 3 {
		for col := range 3 {
			want := recordedQuad{
				tex:  tip,
				x:    xs[col],
				y:    ys[row],
				w:    xs[col+1] - xs[col],
				h:    ys[row+1] - ys[row],
				u0:   uv[col],
				v0:   uv[row],
				u1:   uv[col+1],
				v1:   uv[row+1],
				tint: ItemCountFill,
			}
			if quads[idx] != want {
				t.Fatalf("slice (%d,%d) = %+v, want %+v", row, col, quads[idx], want)
			}
			idx++
		}
	}
}

func TestDrawItemCount(t *testing.T) {
	f := testItemCountFont()
	tip := &render.Texture{}

	t.Run("zero count or non-32 icon draws nothing", func(t *testing.T) {
		var rec quadRecorder
		DrawItemCount(&rec, f, tip, 10, 20, 32, 0)
		DrawItemCount(&rec, f, tip, 10, 20, 16, 25)
		if len(rec.quads) != 0 {
			t.Fatalf("got %d quads, want 0", len(rec.quads))
		}
	})

	t.Run("24x13 9-slice at (x+9, y+16) and %4d text", func(t *testing.T) {
		var rec quadRecorder
		DrawItemCount(&rec, f, tip, 10, 20, 32, 25)
		if len(rec.quads) != 11 {
			t.Fatalf("got %d quads, want 11", len(rec.quads))
		}
		assertNineSlice(t, rec.quads[:9], tip, [4]float32{19, 23, 39, 43}, [4]float32{36, 40, 45, 49})
		// "  25" at bx=19, by=36: 2 spaces (6px) -> '2' at 25, '5' at 31.
		if rec.quads[9].tex != f.tex || rec.quads[9].x != 25 || rec.quads[9].y != 36 || rec.quads[9].tint != white {
			t.Fatalf("first digit quad = %+v, want x=25 y=36 white", rec.quads[9])
		}
		if rec.quads[10].tex != f.tex || rec.quads[10].x != 31 || rec.quads[10].y != 36 || rec.quads[10].tint != white {
			t.Fatalf("second digit quad = %+v, want x=31 y=36 white", rec.quads[10])
		}
	})

	t.Run("max stack 255 fits inside fixed 24x13 box", func(t *testing.T) {
		var rec quadRecorder
		DrawItemCount(&rec, f, tip, 10, 20, 32, 255)
		if len(rec.quads) != 12 {
			t.Fatalf("got %d quads, want 12", len(rec.quads))
		}
		assertNineSlice(t, rec.quads[:9], tip, [4]float32{19, 23, 39, 43}, [4]float32{36, 40, 45, 49})
		// " 255" at bx=19, by=36: 1 space (3px) -> '2' at 22, '5' at 28, '5' at 34.
		for i, wantX := range []float32{22, 28, 34} {
			q := rec.quads[9+i]
			if q.tex != f.tex || q.x != wantX || q.y != 36 || q.tint != white {
				t.Fatalf("digit %d quad = %+v, want x=%v y=36 white", i, q, wantX)
			}
		}
	})

	t.Run("nil tip draws %4d text only", func(t *testing.T) {
		var rec quadRecorder
		DrawItemCount(&rec, f, nil, 10, 20, 32, 7)
		if len(rec.quads) != 1 {
			t.Fatalf("got %d quads, want 1", len(rec.quads))
		}
		// "   7" at bx=19, by=36: 3 spaces (9px) -> '7' at 28.
		if rec.quads[0].tex != f.tex || rec.quads[0].x != 28 || rec.quads[0].y != 36 || rec.quads[0].tint != white {
			t.Fatalf("digit quad = %+v, want tex=%p x=28 y=36 white", rec.quads[0], f.tex)
		}
	})
}
