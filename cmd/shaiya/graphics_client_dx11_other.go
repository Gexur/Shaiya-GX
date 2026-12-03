//go:build !windows

package main

import (
	"errors"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

func openDX11Client(platform.Config, *app.Config) (*platform.Window, clientGraphics, error) {
	return nil, nil, errors.New("Direct3D 11 requires Windows")
}
