package main

import (
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func runVulkanScreenshot(dataDir string, cfg app.Config, width, height int, output, screen string, validation bool) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("invalid screenshot size %dx%d", width, height)
	}
	arc, err := archive.OpenDirectory(dataDir)
	if err != nil {
		return err
	}
	defer arc.Close()
	device, err := vulkan.Open(validation)
	if err != nil {
		return graphicsStartupError{err}
	}
	defer device.Close()
	device.EnableTextureBatches()
	frame, err := device.NewFrame(uint32(width), uint32(height), false)
	if err != nil {
		return graphicsStartupError{err}
	}
	defer frame.Close()
	cfg.Volume = 0
	cfg.VulkanFrame = frame
	client, err := app.New(cfg, arc)
	if err != nil {
		return graphicsStartupError{fmt.Errorf("initialize client resources: %w", err)}
	}
	defer client.Close()
	if err := client.Preview(screen); err != nil {
		return err
	}
	for i := 0; !client.SceneReady(); i++ {
		if i >= 240 {
			return fmt.Errorf("preview scene did not finish streaming")
		}
		client.Update(&platform.Input{}, width, height, 0)
		client.Draw(width, height)
		if err := frame.Render(vulkanClear); err != nil {
			return graphicsStartupError{err}
		}
	}
	for i := range 3 {
		client.Update(&platform.Input{}, width, height, .25)
		client.Draw(width, height)
		if i < 2 {
			if err := frame.Render(vulkanClear); err != nil {
				return graphicsStartupError{err}
			}
		}
	}
	image, err := frame.Capture(vulkanClear)
	if err != nil {
		return graphicsStartupError{err}
	}
	if err := saveCapturePNG(output, image); err != nil {
		return err
	}
	fmt.Println("saved", output)
	return nil
}

var vulkanClear = [4]float32{0, 0, 0, 1}

func saveCapturePNG(output string, image image.Image) error {
	f, err := os.Create(output)
	if err != nil {
		return err
	}
	if err := png.Encode(f, image); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return nil
}
