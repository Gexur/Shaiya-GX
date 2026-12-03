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
	switch preference {
	case platform.RendererOpenGL, platform.RendererVulkan, platform.RendererDX11:
		return run(preference)
	}
	err := run(platform.RendererVulkan)
	var startup graphicsStartupError
	if !errors.As(err, &startup) {
		return err
	}
	log.Printf("Vulkan 1.3 startup failed: %v. Trying OpenGL 3.3.", err)
	if fallback := run(platform.RendererOpenGL); fallback != nil {
		return errors.Join(fmt.Errorf("Vulkan 1.3: %w", err), fmt.Errorf("OpenGL 3.3: %w", fallback))
	}
	return nil
}
