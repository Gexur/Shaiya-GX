package platform

import (
	"runtime"
	"strings"
)

// RendererPreference selects which graphics API to initialize at startup.
type RendererPreference uint8

const (
	RendererAuto RendererPreference = iota
	RendererVulkan
	RendererOpenGL
	RendererDX11
)

func ParseRenderer(value string) (RendererPreference, bool) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "AUTO":
		return RendererAuto, true
	case "VULKAN":
		return RendererVulkan, true
	case "OPENGL":
		return RendererOpenGL, true
	case "DX11", "D3D11":
		if runtime.GOOS == "windows" {
			return RendererDX11, true
		}
		return RendererAuto, false
	default:
		return RendererAuto, false
	}
}

func (r RendererPreference) String() string {
	switch r {
	case RendererVulkan:
		return "VULKAN"
	case RendererOpenGL:
		return "OPENGL"
	case RendererDX11:
		return "DX11"
	default:
		return "AUTO"
	}
}

func (r RendererPreference) Label() string {
	switch r {
	case RendererVulkan:
		return "Vulkan 1.3"
	case RendererOpenGL:
		return "OpenGL 3.3"
	case RendererDX11:
		return "Direct3D 11"
	default:
		return "Auto"
	}
}

// RendererChoices returns the API choices available on this platform in menu order.
func RendererChoices() []RendererPreference {
	choices := []RendererPreference{RendererAuto, RendererVulkan, RendererOpenGL}
	if runtime.GOOS == "windows" {
		choices = append(choices, RendererDX11)
	}
	return choices
}

func (r RendererPreference) Next() RendererPreference {
	last := RendererOpenGL
	if runtime.GOOS == "windows" {
		last = RendererDX11
	}
	if r >= last {
		return RendererAuto
	}
	return r + 1
}
