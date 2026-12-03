package render

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// DrawCircle clips one minimap texture to a screen-space circle, like the
// Phoenix MinimapHud MAP_SHADER. UVs remain in the source map's coordinate space.
func (s *Sprites) DrawCircle(t *Texture, x, y, diameter, u0, v0, u1, v1 float32, tint [4]float32) {
	s.Flush()
	radius := diameter / 2
	s.setCircle(x+radius, y+radius, radius)
	s.Draw(t, x, y, diameter, diameter, u0, v0, u1, v1, tint)
	s.Flush()
	s.setCircle(0, 0, 0)
}

func (s *Sprites) setCircle(x, y, radius float32) {
	if s.dx11Draw != nil || s.vulkanFrame != nil {
		s.vulkanOptions.Circle = [3]float32{x, y, radius}
		return
	}
	gl.Uniform3f(s.uCircle, x, y, radius)
}

// DrawRotated rotates an ordinary atlas quad clockwise around its screen centre.
func (s *Sprites) DrawRotated(t *Texture, cx, cy, w, h, angle, u0, v0, u1, v1 float32, tint [4]float32) {
	s.Draw(t, cx-w/2, cy-h/2, w, h, u0, v0, u1, v1, tint)
	sine, cosine := math.Sincos(float64(angle))
	sn, cs := float32(sine), float32(cosine)
	for i := len(s.verts) - 6; i < len(s.verts); i++ {
		v := &s.verts[i]
		x, y := v.Position[0]-cx, v.Position[1]-cy
		v.Position[0], v.Position[1] = cx+x*cs-y*sn, cy+x*sn+y*cs
	}
}
