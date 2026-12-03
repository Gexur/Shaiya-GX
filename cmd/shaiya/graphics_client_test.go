package main

import (
	"errors"
	"slices"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

func TestRendererStartupSelection(t *testing.T) {
	failure := errors.New("renderer unavailable")
	auto, vk, dx11 := platform.RendererAuto, platform.RendererVulkan, platform.RendererDX11
	fallback, fallbackError := []platform.RendererPreference{vk}, true
	explicitDX11 := []platform.RendererPreference{vk}
	if platform.RendererConfigurable {
		fallback, fallbackError = []platform.RendererPreference{vk, dx11}, false
		explicitDX11 = []platform.RendererPreference{dx11}
	}
	for _, tc := range []struct {
		name       string
		preference platform.RendererPreference
		vulkanErr  error
		want       []platform.RendererPreference
		wantErr    bool
	}{
		{"default prefers Vulkan", auto, nil, []platform.RendererPreference{vk}, false},
		{"fallback on Vulkan startup", auto, graphicsStartupError{failure}, fallback, fallbackError},
		{"session errors stay visible", auto, failure, []platform.RendererPreference{vk}, true},
		{"Vulkan-only reports its error", vk, graphicsStartupError{failure}, []platform.RendererPreference{vk}, true},
		{"DX11 override follows platform support", dx11, nil, explicitDX11, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var attempts []platform.RendererPreference
			err := tryClientRenderer(tc.preference, func(api platform.RendererPreference) error {
				attempts = append(attempts, api)
				if api == vk {
					return tc.vulkanErr
				}
				return nil
			})
			if !slices.Equal(attempts, tc.want) || (err != nil) != tc.wantErr {
				t.Fatalf("attempts %v, error %v; want %v, error=%t", attempts, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestRendererStartupReportsBothFailures(t *testing.T) {
	if !platform.RendererConfigurable {
		t.Skip("DX11 fallback is Windows-only")
	}
	vkErr, dxErr := errors.New("Vulkan unavailable"), errors.New("Direct3D unavailable")
	err := tryClientRenderer(platform.RendererAuto, func(api platform.RendererPreference) error {
		if api == platform.RendererVulkan {
			return graphicsStartupError{vkErr}
		}
		return graphicsStartupError{dxErr}
	})
	if !errors.Is(err, vkErr) || !errors.Is(err, dxErr) {
		t.Fatalf("startup error lost a renderer failure: %v", err)
	}
}
