// Package platform owns OS windows, graphics contexts and input. GLFW requires every call on the main thread: call LockMainThread
// from an init function of package main.
package platform

import (
	"fmt"
	"log"
	"runtime"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/platform/icon"
	"github.com/go-gl/glfw/v3.4/glfw"
)

// LockMainThread pins the calling goroutine (main) to the OS main thread.
func LockMainThread() { runtime.LockOSThread() }

type Window struct {
	*glfw.Window
	rememberSize bool
	normalSize   windowState
	maximized    bool

	screen               ScreenMode
	screenMode           DisplayMode // requested exclusive resolution
	windowedX, windowedY int
}

type Config struct {
	Title         string
	IconDir       string
	NoClientAPI   bool
	OpenGL33      bool
	Width, Height int
	Debug         bool // GL debug context
	VSync         bool
	Hidden        bool // offscreen checks (screenshots)
	RememberSize  bool // persist ordinary desktop windows only
	RestoreSize   bool // explicit command-line dimensions override saved size
}

// Open creates a GLFW window with a native surface or an OpenGL Core context.
func Open(c Config) (*Window, error) {
	prepareGPU() // driver selection must precede GLFW/context initialization
	var saved windowState
	if c.RememberSize && c.RestoreSize && !c.Hidden {
		var err error
		saved, err = loadWindowState()
		if err != nil {
			log.Printf("restore window size: %v", err)
		} else if saved.Width != 0 {
			c.Width, c.Height = saved.Width, saved.Height
		}
	}
	if err := glfw.Init(); err != nil {
		return nil, fmt.Errorf("initialize GLFW: %w", err)
	}
	glfw.DefaultWindowHints()
	major, minor := 4, 5
	if c.OpenGL33 {
		major, minor = 3, 3
	}
	if c.NoClientAPI {
		glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
	} else {
		glfw.WindowHint(glfw.ClientAPI, glfw.OpenGLAPI)
		glfw.WindowHint(glfw.ContextVersionMajor, major)
		glfw.WindowHint(glfw.ContextVersionMinor, minor)
		glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
		glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)
		if c.Debug {
			glfw.WindowHint(glfw.OpenGLDebugContext, glfw.True)
		}
	}
	glfw.WindowHint(glfw.Resizable, glfw.True)
	if c.Hidden {
		glfw.WindowHint(glfw.Visible, glfw.False)
	}
	contextAPI := "OpenGL"
	if glfw.GetPlatform() == glfw.PlatformWin32 {
		contextAPI = "WGL"
	}
	if !c.NoClientAPI {
		clientlog.Debugf("Creating %s context: OpenGL %d.%d Core forward-compatible, window=%dx%d debug=%t hidden=%t vsync=%t",
			contextAPI, major, minor, c.Width, c.Height, c.Debug, c.Hidden, c.VSync)
	}
	// Desktops match these to the shaiya-gx.desktop launcher for its icon
	// (Wayland toplevels cannot set one themselves).
	glfw.WindowHintString(glfw.WaylandAppID, "shaiya-gx")
	glfw.WindowHintString(glfw.X11ClassName, "shaiya-gx")
	glfw.WindowHintString(glfw.X11InstanceName, "shaiya-gx")
	w, err := createWindow(c.Width, c.Height, c.Title)
	if err != nil {
		glfw.Terminate()
		if c.NoClientAPI {
			return nil, fmt.Errorf("create native surface: %w", err)
		}
		return nil, fmt.Errorf("create %s context with OpenGL %d.%d Core: %w", contextAPI, major, minor, err)
	}
	// Wayland has no client window icons; the desktop entry supplies it.
	if c.IconDir != "" && glfw.GetPlatform() != glfw.PlatformWayland {
		if icons := icon.Images(c.IconDir); len(icons) != 0 {
			w.SetIcon(icons)
		}
	}
	if !c.NoClientAPI {
		w.MakeContextCurrent()
		if c.VSync {
			glfw.SwapInterval(1)
		} else {
			glfw.SwapInterval(0)
		}
	}
	win := &Window{Window: w, rememberSize: c.RememberSize && !c.Hidden,
		normalSize: windowState{Width: c.Width, Height: c.Height}}
	if win.rememberSize {
		w.SetSizeCallback(func(_ *glfw.Window, width, height int) {
			if win.screen == ScreenWindowed && w.GetMonitor() == nil && width >= 320 && height >= 240 && w.GetAttrib(glfw.Maximized) == glfw.False && w.GetAttrib(glfw.Iconified) == glfw.False {
				win.normalSize.Width, win.normalSize.Height = width, height
			}
		})
		w.SetMaximizeCallback(func(_ *glfw.Window, maximized bool) {
			if win.screen == ScreenWindowed {
				win.maximized = maximized
			}
		})
		if saved.Maximized {
			w.Maximize()
			win.maximized = true
		}
	}
	return win, nil
}

// SetVSync switches the swap interval of the window's current context.
// The GLFW binding panics for this driver error instead of returning it.
func createWindow(width, height int, title string) (window *glfw.Window, err error) {
	defer func() {
		if value := recover(); value != nil {
			if glfwError, ok := value.(*glfw.Error); ok && (glfwError.Code == glfw.FormatUnavailable || glfwError.Code == glfw.APIUnavailable || glfwError.Code == glfw.VersionUnavailable) {
				err = glfwError
				return
			}
			panic(value)
		}
	}()
	return glfw.CreateWindow(width, height, title, nil, nil)
}

func (w *Window) SetVSync(on bool) {
	if on {
		glfw.SwapInterval(1)
	} else {
		glfw.SwapInterval(0)
	}
}

func (w *Window) Close() {
	w.saveSize()
	w.Destroy()
	glfw.Terminate()
}

// Poll processes OS events; it returns false once the window should close.
func (w *Window) Poll() bool {
	glfw.PollEvents()
	return !w.ShouldClose()
}

func (w *Window) Minimized() bool { return w.GetAttrib(glfw.Iconified) != 0 }

// Time is seconds since GLFW initialization.
func Time() float64 { return glfw.GetTime() }

// OpenVulkanWindow opens a window without a client graphics API for a Vulkan
// swapchain.
func OpenVulkanWindow(c Config) (*Window, error) {
	c.NoClientAPI = true
	return Open(c)
}
