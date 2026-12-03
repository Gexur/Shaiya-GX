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
	_ // Retired OpenGL preference value in older settings.
	RendererDX11
)

const RendererConfigurable = runtime.GOOS == "windows"

func ParseRenderer(value string) (RendererPreference, bool) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "AUTO":
		return RendererAuto, true
	case "VULKAN":
		return RendererVulkan, true
	case "DX11", "D3D11":
		if RendererConfigurable {
			return RendererDX11, true
		}
	}
	return RendererAuto, false
}

func (r RendererPreference) String() string {
	switch r {
	case RendererVulkan:
		return "VULKAN"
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
	case RendererDX11:
		return "Direct3D 11"
	default:
		return "Auto"
	}
}

// RendererChoices returns the API choices available on this platform in menu order.
func RendererChoices() []RendererPreference {
	if RendererConfigurable {
		return []RendererPreference{RendererAuto, RendererVulkan, RendererDX11}
	}
	return []RendererPreference{RendererVulkan}
}
