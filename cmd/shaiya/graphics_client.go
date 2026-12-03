package main

import (
	"errors"
	"fmt"
	"image"
	"log"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

type clientGraphics interface {
	draw(*app.App, int, int, bool) (image.Image, error)
	drain()
	close()
}

// Only the startup path is retried. A graphics failure once a session is
// running is reported instead of opening a new client and discarding it.
type graphicsStartupError struct{ error }

func (e graphicsStartupError) Unwrap() error { return e.error }

func tryClientRenderer(preference platform.RendererPreference, run func(platform.RendererPreference) error) error {
	if !platform.RendererConfigurable {
		return run(platform.RendererVulkan)
	}
	if preference == platform.RendererVulkan || preference == platform.RendererDX11 {
		return run(preference)
	}
	err := run(platform.RendererVulkan)
	var startup graphicsStartupError
	if !errors.As(err, &startup) {
		return err
	}
	log.Printf("Vulkan 1.3 startup failed: %v. Trying Direct3D 11.", err)
	if fallback := run(platform.RendererDX11); fallback != nil {
		return errors.Join(fmt.Errorf("Vulkan 1.3: %w", err), fmt.Errorf("Direct3D 11: %w", fallback))
	}
	return nil
}
