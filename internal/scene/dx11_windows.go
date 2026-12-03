package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
)

// NewDX11Assets routes static geometry and textures to the Direct3D device.
func NewDX11Assets(arc *archive.Archive, device *dx11.Device, mips img.MipReference) *Assets {
	assets := NewAssets(arc)
	policy := assetDevice{mips: mips}
	assets.alternate = &alternateAssetDevice{
		skin: func(vertices []render.SkinVertex, indices []uint32) (*render.SkinMesh, error) {
			return render.NewDX11SkinMesh(device, vertices, indices)
		},
		mesh: func(vertices []render.Vertex, indices []uint32) (*render.Mesh, error) {
			return render.NewDX11Mesh(device, vertices, indices)
		},
		texture: func(source img.Texture, world bool) (*render.Texture, error) {
			pixels := source
			if world {
				var err error
				pixels, err = policy.prepareWorldTexture(source)
				if err != nil {
					return nil, err
				}
			}
			return render.UploadDX11Texture(device, source, pixels, world)
		},
	}
	return assets
}
