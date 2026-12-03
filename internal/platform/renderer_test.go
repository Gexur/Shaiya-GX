package platform

import (
	"runtime"
	"slices"
	"testing"
)

func TestRendererChoicesRoundTrip(t *testing.T) {
	choices := RendererChoices()
	hasDX11 := runtime.GOOS == "windows"
	if slices.Contains(choices, RendererDX11) != hasDX11 {
		t.Fatalf("DX11 availability on %s: %v", runtime.GOOS, choices)
	}
	for _, choice := range choices {
		if parsed, ok := ParseRenderer(choice.String()); !ok || parsed != choice {
			t.Fatalf("%v round trip returned %v, valid=%v", choice, parsed, ok)
		}
	}
	if !hasDX11 && !slices.Equal(choices, []RendererPreference{RendererVulkan}) {
		t.Fatalf("Linux should only expose Vulkan, got %v", choices)
	}
	if _, ok := ParseRenderer("OPENGL"); ok {
		t.Fatal("retired renderer still selectable")
	}
	if _, ok := ParseRenderer("DX11"); ok != hasDX11 {
		t.Fatalf("DX11 parsing on %s: valid=%v", runtime.GOOS, ok)
	}
}
