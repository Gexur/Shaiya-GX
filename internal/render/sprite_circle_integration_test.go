//go:build integration

package render

import (
	"bytes"
	"os"
	"runtime"
	"testing"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// With the UI drawn in a shrunk virtual window the circle mask must follow UI
// units, not framebuffer pixels (low-resolution minimaps were cut wrongly).
func TestCircleMaskFollowsUIScale(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := platform.Open(platform.Config{Title: "circle scale", Width: 512, Height: 384, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	if err := Init(false); err != nil {
		t.Fatal(err)
	}
	s, err := NewSprites(64)
	if err != nil {
		t.Fatal(err)
	}
	white := Upload(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}})
	read := func(x, y int) byte {
		var px [4]byte
		gl.ReadPixels(int32(x), int32(384-1-y), 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&px[0]))
		return px[3]
	}
	for _, scale := range []float64{1, .5} {
		gl.Viewport(0, 0, 512, 384)
		gl.ClearColor(0, 0, 0, 0)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		SetUIScale(scale)
		w, h := int(512/scale), int(384/scale)
		s.Begin(w, h)
		// A 100-unit circle at UI (40,30): its centre is physical (90,65)*scale.
		s.DrawCircle(white, 40, 30, 100, 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
		s.Flush()
		cx, cy := int(90*scale), int(80*scale)
		corner := int(43 * scale) // inside the quad, outside the circle
		if read(cx, cy) < 250 {
			t.Fatalf("scale %v: circle centre is clipped away (%d)", scale, read(cx, cy))
		}
		if a := read(int(40*scale)+corner/8, int(30*scale)+corner/8); a > 10 {
			t.Fatalf("scale %v: corner of the quad stayed visible (%d)", scale, a)
		}
		if a := read(int(40*scale)+int(98*scale), cy); a < 250 && scale == 1 {
			t.Logf("scale %v: right edge alpha %d", scale, a)
		}
	}
	SetUIScale(1)
}

func TestCore33SpritesBatchTexturesInOrder(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := platform.Open(platform.Config{Title: "sprite batches", Width: 64, Height: 64, Hidden: true, OpenGL33: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	if err := InitWithOptions(InitOptions{Core33: true}); err != nil {
		t.Fatal(err)
	}
	s, err := NewSprites(24)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Delete()
	var textures [9]*Texture
	for i := range textures {
		textures[i] = Upload(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{uint8(26 * i), uint8(215 - 17*i), 120, 154}}})
		defer textures[i].Delete()
	}
	draw := func(batch bool) ([]byte, int) {
		gl.Viewport(0, 0, 64, 64)
		gl.ClearColor(.12, .2, .3, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		s.Begin(64, 64)
		ResetDrawCalls()
		for _, i := range []int{0, 1, 0, 2, 3, 4, 5, 6, 7, 8, 0} {
			s.DrawImage(textures[i], 0, 0)
			s.Draw(textures[i], float32(i), 0, 32, 32, 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
			if !batch {
				s.Flush()
			}
		}
		s.DrawMasked(textures[3], textures[6], 2, 3)
		s.End()
		pixels := make([]byte, 64*64*4)
		gl.ReadPixels(0, 0, 64, 64, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
		return pixels, DrawCalls()
	}
	want, before := draw(false)
	got, after := draw(true)
	if !bytes.Equal(want, got) || before != 12 || after != 3 {
		t.Fatalf("ordered sprite pixels match=%v, draw calls %d -> %d", bytes.Equal(want, got), before, after)
	}
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("GL error %#x", code)
	}
}
