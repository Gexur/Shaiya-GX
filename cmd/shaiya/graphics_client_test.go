package main

import (
	"errors"
	"slices"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

func TestRendererStartupSelection(t *testing.T) {
	failure := errors.New("renderer unavailable")
	auto, vk, gl, dx11 := platform.RendererAuto, platform.RendererVulkan, platform.RendererOpenGL, platform.RendererDX11
	for _, tc := range []struct {
		name       string
		preference platform.RendererPreference
		vulkanErr  error
		want       []platform.RendererPreference
		wantErr    bool
	}{
		{"default prefers Vulkan", auto, nil, []platform.RendererPreference{vk}, false},
		{"fallback on Vulkan startup", auto, graphicsStartupError{failure}, []platform.RendererPreference{vk, gl}, false},
		{"session errors stay visible", auto, failure, []platform.RendererPreference{vk}, true},
		{"OpenGL never opens Vulkan", gl, graphicsStartupError{failure}, []platform.RendererPreference{gl}, false},
		{"Vulkan-only reports its error", vk, graphicsStartupError{failure}, []platform.RendererPreference{vk}, true},
		{"DX11 runs only when requested", dx11, nil, []platform.RendererPreference{dx11}, false},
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
