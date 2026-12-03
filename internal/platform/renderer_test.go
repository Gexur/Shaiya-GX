package platform

import (
	"runtime"
	"slices"
	"testing"
)

func TestRendererChoicesRoundTripAndCycle(t *testing.T) {
	choices := RendererChoices()
	hasDX11 := runtime.GOOS == "windows"
	if slices.Contains(choices, RendererDX11) != hasDX11 {
		t.Fatalf("DX11 availability on %s: %v", runtime.GOOS, choices)
	}
	for i, choice := range choices {
		if parsed, ok := ParseRenderer(choice.String()); !ok || parsed != choice {
			t.Fatalf("%v round trip returned %v, valid=%v", choice, parsed, ok)
		}
		if next := choice.Next(); next != choices[(i+1)%len(choices)] {
			t.Fatalf("%v cycles to %v", choice, next)
		}
	}
	if _, ok := ParseRenderer("DX11"); ok != hasDX11 {
		t.Fatalf("DX11 parsing on %s: valid=%v", runtime.GOOS, ok)
	}
}
