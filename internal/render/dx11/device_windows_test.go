//go:build integration

package dx11

import (
	"image/color"
	"math"
	"runtime"
	"testing"
	"unsafe"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func TestPresentAndResize(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := glfw.Init(); err != nil {
		t.Fatal(err)
	}
	defer glfw.Terminate()

	glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
	glfw.WindowHint(glfw.Visible, glfw.False)
	window, err := glfw.CreateWindow(320, 240, "GX DX11 integration", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer window.Destroy()

	width, height := window.GetFramebufferSize()
	d, err := Open(unsafe.Pointer(window.GetWin32Window()), width, height)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if d.AdapterName() == "" {
		t.Fatal("DXGI returned an empty adapter name")
	}
	t.Logf("DXGI adapter: %s, readable back buffer: %t", d.AdapterName(), d.native.window_color != nil)

	checkBrightness := func(width, height, level int) {
		t.Helper()
		source := [3]uint8{32, 96, 192}
		if err := d.Clear([4]float32{float32(source[0]) / 255, float32(source[1]) / 255, float32(source[2]) / 255, 1}); err != nil {
			t.Fatal(err)
		}
		if err := d.ApplyBrightness(level); err != nil {
			t.Fatal(err)
		}
		frame, err := d.Capture()
		if err != nil {
			t.Fatal(err)
		}
		exponent := float64(shaders.BrightnessExponent(level))
		apply := func(input uint8) uint8 {
			return uint8(min(255, math.Floor(math.Pow(float64(input)/256, exponent)*255+10)))
		}
		want := color.RGBA{R: apply(source[0]), G: apply(source[1]), B: apply(source[2]), A: 255}
		for _, pixel := range [][2]int{{0, 0}, {width / 2, height / 2}, {width - 1, height - 1}} {
			if got := frame.RGBAAt(pixel[0], pixel[1]); got != want {
				t.Fatalf("brightness level %d at %v = %v, want %v", level, pixel, got, want)
			}
		}
	}
	checkBrightness(width, height, 0)
	checkBrightness(width, height, 4)

	checkGlow := func(width, height int) {
		t.Helper()
		for level, want := range []uint8{100, 107, 126} {
			if err := d.Clear([4]float32{100.0 / 255, 0, 0, 1}); err != nil {
				t.Fatal(err)
			}
			if err := d.ApplyGlow(level); err != nil {
				t.Fatal(err)
			}
			frame, err := d.Capture()
			if err != nil {
				t.Fatal(err)
			}
			if got := frame.RGBAAt(width/2, height/2); got != (color.RGBA{R: want, A: 255}) {
				t.Fatalf("glow level %d = %v, want red %d", level, got, want)
			}
			if depth, ok := d.DepthAt(width/2, height/2, width, height); !ok || depth != 1 {
				t.Fatalf("glow level %d changed depth to %v (valid=%t)", level, depth, ok)
			}
		}
	}
	checkGlow(width, height)
	var gpuMS float64
	for range 8 {
		gpuMS = max(gpuMS, d.BeginTiming())
		if err := d.Clear([4]float32{.3, .5, .7, 1}); err != nil {
			t.Fatal(err)
		}
		if err := d.ApplyGlow(2); err != nil {
			t.Fatal(err)
		}
		d.EndTiming()
		if err := d.Finish(); err != nil {
			t.Fatal(err)
		}
	}
	usage, capacity := d.VideoMemory()
	t.Logf("GPU timestamp %.3f ms, local VRAM usage %d bytes, capacity %d bytes", gpuMS, usage, capacity)
	if gpuMS <= 0 {
		t.Error("no GPU timestamp returned")
	}

	if err := d.Clear([4]float32{0.1, 0.2, 0.4, 1}); err != nil {
		t.Fatal(err)
	}
	texture, err := d.UploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{16, 192, 64, 255}}})
	if err != nil {
		t.Fatal(err)
	}
	defer texture.Close()
	triangle := []Vertex{
		{Position: [4]float32{-1, -1, 0, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [4]float32{1, -1, 0, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [4]float32{0, 1, 0, 1}, Color: [4]float32{1, 1, 1, 1}},
	}
	mesh, err := d.UploadMesh(triangle, []uint32{0, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	clipFromObject := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0.25, 1}
	if err := d.DrawMesh(mesh, texture, clipFromObject, MeshStyle{Tint: [4]float32{1, 1, 1, 1}}); err != nil {
		t.Fatal(err)
	}
	for i := range triangle {
		triangle[i].Position[2] = 0.75
		triangle[i].Color[1] = 0
	}
	if err := d.Draw(triangle, texture, true); err != nil {
		t.Fatal(err)
	}
	frame, err := d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	want := color.RGBA{R: 16, G: 192, B: 64, A: 255}
	if got := frame.RGBAAt(width/2, height/2); got != want {
		t.Fatalf("center pixel = %v, want %v after depth testing", got, want)
	}
	label := append([]Vertex(nil), triangle...)
	for i := range label {
		label[i].Color = [4]float32{1, 0, 0, 1}
		label[i].Flat, label[i].LabelDepth = 1, .75
	}
	checkOccludedLabel := func() {
		t.Helper()
		if err := d.DrawSprites(label, texture, nil, SpriteStyle{NameDepth: true}); err != nil {
			t.Fatal(err)
		}
		frame, err := d.Capture()
		if err != nil {
			t.Fatal(err)
		}
		if got := frame.RGBAAt(width/2, height/2); got != want {
			t.Fatalf("occluded label changed center pixel to %v from %v", got, want)
		}
	}
	// The source is a different size and uses inverted scene depth.
	d.SetReverseDepth(true)
	if err := d.BeginScene(width/2, height/2, 1); err != nil {
		t.Fatal(err)
	}
	if gotW, gotH := d.Size(); gotW != width/2 || gotH != height/2 {
		t.Fatalf("scaled scene dimensions = %dx%d", gotW, gotH)
	}
	clipFromObject[14] = .75
	if err := d.DrawMesh(mesh, texture, clipFromObject, MeshStyle{Scene: SceneStyle{ReverseDepth: true}, Tint: [4]float32{1, 1, 1, 1}}); err != nil {
		t.Fatal(err)
	}
	if err := d.EndScene(); err != nil {
		t.Fatal(err)
	}
	if gotW, gotH := d.Size(); gotW != width || gotH != height {
		t.Fatalf("restored window dimensions = %dx%d", gotW, gotH)
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/2, height/2); got != want {
		t.Fatalf("scaled scene center pixel = %v, want %v", got, want)
	}
	centerDepth, centerValid := d.DepthAt(width/2, height/2, width, height)
	backgroundDepth, backgroundValid := d.DepthAt(1, 1, width, height)
	if !centerValid || centerDepth != .25 || !backgroundValid || backgroundDepth != 1 {
		t.Fatalf("scaled scene depth center=%v/%t background=%v/%t, want .25 and 1", centerDepth, centerValid, backgroundDepth, backgroundValid)
	}
	if err := d.RequestHover(0, width/2, height/2); err != nil {
		t.Fatal(err)
	}
	checkOccludedLabel()
	if got, ready, err := d.PollHover(0); err != nil || !ready || got != .25 {
		t.Fatalf("scaled hover depth = %v, ready=%t, error=%v, want .25", got, ready, err)
	}
	samples := d.SceneSamples()
	t.Logf("preferred scene MSAA samples: %d", samples)
	if samples > 1 {
		for _, divisor := range []int{1, 2} {
			if err := d.BeginScene(width/divisor, height/divisor, samples); err != nil {
				t.Fatal(err)
			}
			if err := d.DrawMesh(mesh, texture, clipFromObject, MeshStyle{Scene: SceneStyle{ReverseDepth: true}, Tint: [4]float32{1, 1, 1, 1}}); err != nil {
				t.Fatal(err)
			}
			if err := d.EndScene(); err != nil {
				t.Fatal(err)
			}
			if depth, ok := d.DepthAt(width/2, height/2, width, height); !ok || depth != .25 {
				t.Fatalf("MSAA at 1/%d scale center depth %v/%t, want .25", divisor, depth, ok)
			}
			checkOccludedLabel()
			if divisor == 1 {
				frame, err := d.Capture()
				if err != nil {
					t.Fatal(err)
				}
				partial := 0
				for y := 0; y < height; y++ {
					for x := 0; x < width; x++ {
						if red := frame.RGBAAt(x, y).R; red > 0 && red < want.R {
							partial++
						}
					}
				}
				if partial == 0 {
					t.Fatal("MSAA produced no partially covered edge pixels at full resolution")
				}
			}
		}
	}
	d.SetReverseDepth(false)
	clipFromObject[14] = .25
	if err := d.Clear([4]float32{0.1, 0.2, 0.4, 1}); err != nil {
		t.Fatal(err)
	}
	if err := d.DrawMesh(mesh, texture, clipFromObject, MeshStyle{Tint: [4]float32{1, 1, 1, 1}}); err != nil {
		t.Fatal(err)
	}

	if err := d.RequestHover(0, width/2, height/2); err != nil {
		t.Fatal(err)
	}
	if got, ok := d.DepthAt(width/2, height/2, width, height); !ok || got != .25 {
		t.Fatalf("center depth = %v, valid=%t, want .25", got, ok)
	}
	if got, ready, err := d.PollHover(0); err != nil || !ready || got != .25 {
		t.Fatalf("hover depth = %v, ready=%t, error=%v, want .25", got, ready, err)
	}
	checkOccludedLabel()
	previewProjection := clipFromObject
	previewProjection[14] = .75
	var drawErr error
	err = d.InViewport(width/2-20, height/2-20, 40, 40, func() {
		drawErr = d.DrawMesh(mesh, nil, previewProjection, MeshStyle{Tint: [4]float32{1, 0, 0, 1}})
	})
	if err != nil {
		t.Fatal(err)
	}
	if drawErr != nil {
		t.Fatal(drawErr)
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/2, height/2); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("preview pixel = %v, want opaque red above world depth", got)
	}
	if got := frame.RGBAAt(width/2, height/2+30); got != want {
		t.Fatalf("preview overflowed its viewport: pixel = %v, want %v", got, want)
	}
	if got, ok := d.DepthAt(width/2, height/2, width, height); !ok || got != .25 {
		t.Fatalf("depth after preview = %v, valid=%t, want .25", got, ok)
	}
	if err := d.Clear([4]float32{0, 0, 0, 1}); err != nil {
		t.Fatal(err)
	}
	for i := range triangle {
		triangle[i].Position[0] -= 2
		triangle[i].Position[2] = 0.25
		triangle[i].Color[1] = 1
		triangle[i].Weights[0] = 1
	}
	skin, err := d.UploadMesh(triangle, []uint32{0, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	defer skin.Close()
	var palette [256][16]float32
	palette[0] = [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 2, 0, 0, 1}
	if err := d.SetSkinPalette(&palette); err != nil {
		t.Fatal(err)
	}
	if err := d.DrawMesh(skin, texture, clipFromObject, MeshStyle{Tint: [4]float32{1, 1, 1, 1}, BoneCount: 1}); err != nil {
		t.Fatal(err)
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/2, height/2); got != want {
		t.Fatalf("center pixel = %v, want %v after bone translation", got, want)
	}
	if err := d.Clear([4]float32{0, 0, 0, 1}); err != nil {
		t.Fatal(err)
	}
	add := MeshStyle{Tint: [4]float32{1, 1, 1, 1}, EffectBlend: true, EffectSource: 1, EffectDestination: 1}
	for range 2 {
		if err := d.DrawMesh(mesh, texture, clipFromObject, add); err != nil {
			t.Fatal(err)
		}
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/2, height/2); got != (color.RGBA{R: 32, G: 255, B: 128, A: 255}) {
		t.Fatalf("center pixel = %v after two additive draws", got)
	}
	if err := d.Clear([4]float32{0, 0, 0, 1}); err != nil {
		t.Fatal(err)
	}
	left := [16]float32{.25, 0, 0, 0, 0, .25, 0, 0, 0, 0, 1, 0, -.5, 0, .25, 1}
	right := left
	right[12] = .5
	instances := []Instance{
		{Transform: left, Tint: [4]float32{1, 0, 0, 1}},
		{Transform: right, Tint: [4]float32{0, 1, 0, 1}},
	}
	if err := d.DrawMesh(mesh, nil, clipFromObject, MeshStyle{Tint: [4]float32{1, 1, 1, 1}, Instances: instances}); err != nil {
		t.Fatal(err)
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/4, height/2); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("left instance pixel = %v, want opaque red", got)
	}
	if got := frame.RGBAAt(width*3/4, height/2); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("right instance pixel = %v, want opaque green", got)
	}
	if err := d.Clear([4]float32{0, 0, 0, 1}); err != nil {
		t.Fatal(err)
	}
	clockwise, err := d.UploadMesh([]Vertex{
		{Position: [4]float32{-1, -1, 0, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [4]float32{0, 1, 0, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [4]float32{1, -1, 0, 1}, Color: [4]float32{1, 1, 1, 1}},
	}, []uint32{0, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	defer clockwise.Close()
	raster := MeshStyle{Tint: [4]float32{1, 0, 0, 1}, CullBack: true}
	if err := d.DrawMesh(clockwise, nil, clipFromObject, raster); err != nil {
		t.Fatal(err)
	}
	behind := clipFromObject
	behind[14] = .1
	raster.Tint = [4]float32{0, 1, 0, 1}
	if err := d.DrawMesh(mesh, nil, behind, raster); err != nil {
		t.Fatal(err)
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/2, height/2); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("clockwise face pixel = %v, want opaque red", got)
	}
	d.SetReverseDepth(true)
	if err := d.Clear([4]float32{0, 0, 0, 1}); err != nil {
		t.Fatal(err)
	}
	reverseNear, reverseFar := clipFromObject, clipFromObject
	reverseNear[14], reverseFar[14] = .75, .25
	style := MeshStyle{Scene: SceneStyle{ReverseDepth: true}, Tint: [4]float32{0, 0, 1, 1}}
	if err := d.DrawMesh(mesh, nil, reverseNear, style); err != nil {
		t.Fatal(err)
	}
	style.Tint = [4]float32{1, 0, 0, 1}
	if err := d.DrawMesh(mesh, nil, reverseFar, style); err != nil {
		t.Fatal(err)
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/2, height/2); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("reversed-depth pixel = %v, want opaque blue", got)
	}
	if got, ok := d.DepthAt(width/2, height/2, width, height); !ok || got != .25 {
		t.Fatalf("conventional hit-test depth = %v, valid=%t, want .25", got, ok)
	}
	d.SetReverseDepth(false)
	if err := d.Clear([4]float32{0, 0, 0, 1}); err != nil {
		t.Fatal(err)
	}
	cutout, err := d.UploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{240, 64, 16, 96}}})
	if err != nil {
		t.Fatal(err)
	}
	defer cutout.Close()
	if err := d.DrawMesh(mesh, cutout, clipFromObject, MeshStyle{Tint: [4]float32{1, 1, 1, 1}, AlphaRef: .2}); err != nil {
		t.Fatal(err)
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/2, height/2); got != (color.RGBA{R: 240, G: 64, B: 16, A: 255}) {
		t.Fatalf("cutout pixel = %v, want source RGB with opaque frame alpha", got)
	}
	if err := d.Clear([4]float32{0, 0, 0, 1}); err != nil {
		t.Fatal(err)
	}
	geometry := append([]Vertex(nil), label...)
	for i := range geometry {
		geometry[i].Position[2] = 0
		geometry[i].Color = [4]float32{1, 1, 1, 1}
	}
	for i, instance := range instances {
		streamed, err := d.StreamMesh(geometry, []uint32{0, 1, 2})
		if err != nil {
			t.Fatal(err)
		}
		if err := d.DrawMesh(streamed, nil, instance.Transform, MeshStyle{Tint: instance.Tint}); err != nil {
			t.Fatal(err)
		}
		streamed.Close()
		geometry[2].Position[1] = .75
		if i == 0 {
			geometry[0].Position[0] -= .05
		}
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/4, height/2); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("first streamed mesh pixel = %v, want opaque red", got)
	}
	if got := frame.RGBAAt(width*3/4, height/2); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("second streamed mesh pixel = %v, want opaque green", got)
	}
	reflection, err := d.NewTarget(width/2, height/2)
	if err != nil {
		t.Fatal(err)
	}
	defer reflection.Close()
	if err := reflection.CaptureScene([4]float32{0, 0.75, 0, 1}, false, func() {}); err != nil {
		t.Fatal(err)
	}
	if err := d.Clear([4]float32{0, 0, 0, 1}); err != nil {
		t.Fatal(err)
	}
	water := MeshStyle{
		Tint: [4]float32{1, 1, 1, 1}, AlphaRef: -1, Reflection: reflection.Texture(), ReflectionWeight: 1,
	}
	if err := d.DrawMesh(mesh, nil, clipFromObject, water); err != nil {
		t.Fatal(err)
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/2, height/2); got != (color.RGBA{G: 191, A: 255}) {
		t.Fatalf("reflected pixel = %v, want the green reflection target", got)
	}
	normal, err := d.UploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{128, 128, 255, 255}}})
	if err != nil {
		t.Fatal(err)
	}
	defer normal.Close()
	checkRefraction := func(samples int) {
		t.Helper()
		if samples > 1 {
			if err := d.BeginScene(width, height, samples); err != nil {
				t.Fatal(err)
			}
		}
		if err := d.Clear([4]float32{1, 0, 0, 1}); err != nil {
			t.Fatal(err)
		}
		background := new(Texture)
		defer background.Close()
		if err := d.CopyColor(background, width/4, height/4, width/2, height/2); err != nil {
			t.Fatal(err)
		}
		water.WaterBackground, water.WaterNormals = background, [2]*Texture{normal, normal}
		water.Scene.ViewDepth[3] = 1
		if err := d.DrawMesh(mesh, nil, clipFromObject, water); err != nil {
			t.Fatal(err)
		}
		if samples > 1 {
			if err := d.EndScene(); err != nil {
				t.Fatal(err)
			}
		}
		frame, err := d.Capture()
		if err != nil {
			t.Fatal(err)
		}
		if got := frame.RGBAAt(width/2, height/2); got.R < 189 || got.R > 191 || got.G < 176 || got.G > 178 || got.B < 129 || got.B > 131 || got.A != 255 {
			t.Fatalf("water pixel with %d samples = %v, want the mixed reflection and refraction near {190 177 130 255}", samples, got)
		}
	}
	checkRefraction(1)
	if samples > 1 {
		checkRefraction(samples)
	}
	if err := d.Clear([4]float32{0, 0, 0, 1}); err != nil {
		t.Fatal(err)
	}
	secondBone := palette[0]
	secondBone[12] = 2.05
	if err := d.SetCrowdPalette([][16]float32{palette[0], secondBone}); err != nil {
		t.Fatal(err)
	}
	for i := range instances {
		instances[i].Palette = [4]int32{int32(i), 1}
	}
	if err := d.DrawMesh(skin, nil, clipFromObject, MeshStyle{
		Tint: [4]float32{1, 1, 1, 1}, Instances: instances, CrowdSkin: true,
	}); err != nil {
		t.Fatal(err)
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(width/4, height/2); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("left skinned instance pixel = %v, want opaque red", got)
	}
	if got := frame.RGBAAt(width*3/4, height/2); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("right skinned instance pixel = %v, want opaque green", got)
	}
	if err := d.Present(false); err != nil {
		t.Fatal(err)
	}
	checkGlow(width, height)

	window.SetSize(480, 270)
	glfw.PollEvents()
	resizedWidth, resizedHeight := window.GetFramebufferSize()
	if resizedWidth == width && resizedHeight == height {
		t.Fatal("window resize did not change framebuffer dimensions")
	}
	if err := d.Resize(resizedWidth, resizedHeight); err != nil {
		t.Fatal(err)
	}
	checkBrightness(resizedWidth, resizedHeight, 2)
	checkGlow(resizedWidth, resizedHeight)
	if err := d.Clear([4]float32{0.4, 0.2, 0.1, 1}); err != nil {
		t.Fatal(err)
	}
	for i := range triangle {
		triangle[i].Position[0] += 2
		triangle[i].Color = [4]float32{1, 1, 1, 1}
	}
	bc1, err := d.UploadTexture(img.Texture{DDS: &img.DDS{
		W: 4, H: 4, Format: img.FormatDXT1,
		Levels: [][]byte{
			{0x00, 0xf8, 0, 0, 0, 0, 0, 0},
			{0xe0, 0x07, 0, 0, 0, 0, 0, 0},
			{0x1f, 0x00, 0, 0, 0, 0, 0, 0},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer bc1.Close()
	if err := d.Draw(triangle, bc1, false); err != nil {
		t.Fatal(err)
	}
	frame, err = d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(resizedWidth/2, resizedHeight/2); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("BC1 center pixel = %v, want opaque red", got)
	}
	if err := d.Present(true); err != nil {
		t.Fatal(err)
	}

	if d.CanCompactMap() {
		var atlas MapAtlas
		defer atlas.Close()
		if err := d.AppendMapAtlas(&atlas, []MapVertex{
			{{-1, -1, 0, 0}, {}},
			{{1, -1, 0, 0}, {}},
			{{0, 1, 0, 0}, {}},
			{{0, 1, 2, 0}, {}},
			{{0, 2, 1, 0}, {}},
		}); err != nil {
			t.Fatal(err)
		}
		near, far := clipFromObject, clipFromObject
		near[14], far[14] = .25, .75
		placements := make([]Instance, d.MapPlacementLimit())
		for i := range placements {
			placements[i] = Instance{
				Transform: near, Palette: [4]int32{0, 0, 0, 3}, Tint: [4]float32{1, 3, float32(3 * i), 1},
			}
		}
		last := &placements[len(placements)-1]
		last.Transform, last.Palette[1], last.Palette[2], last.Palette[3], last.Tint[0] = far, MaxMapTextures-1, 2, 4, 0
		var materials [MaxMapTextures]*Texture
		for i := range materials {
			materials[i] = texture
		}
		materials[MaxMapTextures-1] = bc1

		for _, sample := range []struct {
			alphaRef float32
			flags    int32
			want     color.RGBA
		}{
			{1, 0, color.RGBA{R: 255, A: 255}},
			{0, 0, want},
			{0, 2, color.RGBA{R: 255, A: 255}},
		} {
			placements[0].Tint[0], placements[0].Palette[2] = sample.alphaRef, sample.flags
			if err := d.Clear([4]float32{0, 0, 0, 1}); err != nil {
				t.Fatal(err)
			}
			if err := d.DrawMapPlacements(&atlas, 3*len(placements), 3, MeshStyle{
				MapTextures: materials[:], Instances: placements,
			}); err != nil {
				t.Fatal(err)
			}
			frame, err := d.Capture()
			if err != nil {
				t.Fatal(err)
			}
			if got := frame.RGBAAt(resizedWidth/2, resizedHeight/2); got != sample.want {
				t.Fatalf("packed map pixel at alpha reference %v and flags %d = %v, want %v", sample.alphaRef, sample.flags, got, sample.want)
			}
		}
	} else {
		t.Log("GPU map compaction disabled for this backend")
	}

	d.Close()
	if err := d.Present(false); err == nil {
		t.Fatal("present after closing the device succeeded")
	}
}
