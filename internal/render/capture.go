package render

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"os"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// SavePNG reads the default framebuffer (w x h) into a PNG file.
func SavePNG(path string, w, h int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return CapturePNG(f, w, h)
}

// CapturePNG writes the default framebuffer with standard PNG compression.
func CapturePNG(dst io.Writer, w, h int) error {
	frame, err := CaptureFramebuffer(w, h)
	if err != nil {
		return err
	}
	return png.Encode(dst, frame)
}

// CaptureFramebuffer reads the current GL target into a top-down opaque image.
func CaptureFramebuffer(w, h int) (*image.NRGBA, error) {
	if w <= 0 || h <= 0 || w > math.MaxInt32 || h > math.MaxInt32 || w > math.MaxInt/4/h {
		return nil, fmt.Errorf("invalid framebuffer size %dx%d", w, h)
	}
	px := make([]byte, w*h*4)
	var alignment int32
	gl.GetIntegerv(gl.PACK_ALIGNMENT, &alignment)
	gl.PixelStorei(gl.PACK_ALIGNMENT, 1)
	defer gl.PixelStorei(gl.PACK_ALIGNMENT, alignment)
	gl.ReadPixels(0, 0, int32(w), int32(h), gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&px[0]))
	return (&CapturedFrame{width: w, height: h, pixels: px}).image(), nil
}

type CapturedFrame struct {
	width, height int
	pixels        []byte
}

// WritePNG encodes the captured pixels and can run without the OpenGL context.
func (f *CapturedFrame) WritePNG(dst io.Writer) error {
	return png.Encode(dst, f.image())
}

func (f *CapturedFrame) image() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, f.width, f.height))
	stride := img.Stride
	for y := 0; y < f.height; y++ {
		source := (f.height - 1 - y) * stride
		copy(img.Pix[y*stride:(y+1)*stride], f.pixels[source:source+stride])
	}
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	return img
}
