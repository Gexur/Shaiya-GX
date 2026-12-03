package app

import (
	"fmt"
	"math"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type deviceGPUFrame struct {
	Milliseconds    float64
	Frame           uint32
	Draws           int
	Bytes, Capacity uint64
}

type performanceHUD struct {
	nextDeviceMemoryPoll          time.Time
	native                        *vulkan.Frame
	meter                         *render.FrameMeter
	updateCPU, drawCPU            time.Duration
	elapsed, cpuTotal             float64
	frames, callsTotal            int
	fps, frameMS, cpuMS, gpuMS    float64
	gpuSamples                    int
	ram, vram                     uint64
	ramTotal, vramTotal           uint64
	calls                         int
	system                        []systemInfoItem
	systemIcons                   [systemIconCount]*render.Texture
	adapter                       systemInfoItem
	device                        deviceGPUFrame
	hasDevice, hasDeviceGPUTiming bool
	lastDeviceGPUFrame            uint32
	deviceGPUTotal                float64
	deviceGPUSamples              int
}

func (p *performanceHUD) sample(dt float64) {
	p.sampleCalls(dt, render.DrawCalls())
}
func (p *performanceHUD) sampleDevice(dt float64, stats deviceGPUFrame) {
	p.device, p.hasDevice = stats, true
	if stats.Milliseconds > 0 && (!p.hasDeviceGPUTiming || p.lastDeviceGPUFrame != stats.Frame) {
		p.lastDeviceGPUFrame, p.hasDeviceGPUTiming = stats.Frame, true
		p.deviceGPUTotal += stats.Milliseconds
		p.deviceGPUSamples++
	}
	p.sampleCalls(dt, stats.Draws)
}

func (p *performanceHUD) sampleCalls(dt float64, calls int) {
	if dt <= 0 {
		return
	}
	p.elapsed += dt
	p.frames++
	p.cpuTotal += float64(p.updateCPU+p.drawCPU) / float64(time.Millisecond)
	p.callsTotal += calls
	if p.elapsed < .25 {
		return
	}
	p.fps = float64(p.frames) / p.elapsed
	p.frameMS = p.elapsed * 1000 / float64(p.frames)
	p.cpuMS = p.cpuTotal / float64(p.frames)
	var gpuTotal float64
	var gpuSamples int
	if p.native != nil {
		gpuTotal, gpuSamples = p.native.TakeTimingSamples()
	} else if p.hasDevice {
		gpuTotal, gpuSamples = p.deviceGPUTotal, p.deviceGPUSamples
		p.deviceGPUTotal, p.deviceGPUSamples = 0, 0
	} else {
		gpuTotal, gpuSamples = p.meter.TakeTimingSamples()
	}
	p.gpuMS, p.gpuSamples = 0, gpuSamples
	if gpuSamples > 0 {
		p.gpuMS = gpuTotal / float64(gpuSamples)
	}
	p.ram, _ = platform.ResidentBytes()
	if p.native != nil {
		p.vram, p.vramTotal = p.native.Device().GPUMemory()
	} else if p.hasDevice {
		p.vram, p.vramTotal = p.device.Bytes, p.device.Capacity
	} else {
		p.vram, p.vramTotal = render.GPUBytes(), render.GPUCapacity()
	}
	if p.ramTotal == 0 {
		p.ramTotal, _ = platform.TotalMemoryBytes()
	}
	p.calls = (p.callsTotal + p.frames/2) / p.frames
	p.elapsed, p.cpuTotal, p.frames, p.callsTotal = 0, 0, 0, 0
}
func (a *App) graphicsAPI() string {
	if a.deviceAPI != "" {
		return a.deviceAPI
	}
	return render.GraphicsAPILabel()
}

func (a *App) drawPerformance(w int) {
	p := &a.performance
	fps := "--"
	if p.fps > 0 {
		fps = fmt.Sprintf("%.0f", p.fps)
	}
	gpu := "--"
	if p.gpuSamples > 0 {
		gpu = fmt.Sprintf("%.1f", p.gpuMS)
	}
	ram := "--"
	if p.ram > 0 {
		ram = fmt.Sprintf("%.0f", float64(p.ram)/1048576)
	}
	vram := fmt.Sprintf("%.0f", float64(p.vram)/1048576)
	if p.hasDevice && p.vram == 0 {
		vram = "--"
	}
	spans := []performanceSpan{
		{fps, performanceFPSColor(p.fps)}, {" FPS | ", performanceNeutral},
		{fmt.Sprintf("%.1f", p.frameMS), performanceTimeColor(p.frameMS)}, {" ms | CPU ", performanceNeutral},
		{fmt.Sprintf("%.1f", p.cpuMS), performanceTimeColor(p.cpuMS)}, {" / GPU ", performanceNeutral},
		{gpu, performanceTimeColor(p.gpuMS)}, {" ms | RAM ", performanceNeutral},
		{ram, performanceMemoryColor(p.ram, p.ramTotal)}, {" / VRAM~", performanceNeutral},
		{vram, performanceMemoryColor(p.vram, p.vramTotal)}, {" MiB | DC ", performanceNeutral},
		{fmt.Sprint(p.calls), performanceCallsColor(p.calls)},
	}
	width := 0
	for _, span := range spans {
		width += a.font.Width(span.text)
	}
	x := max(2, (w-width)/2)
	for _, span := range spans {
		a.font.DrawOutlined(a.sprites, span.text, x, 3, span.color)
		x += a.font.Width(span.text)
	}
	a.drawSystemInfo(w, 3+15)
}

type performanceSpan struct {
	text  string
	color [4]float32
}

var (
	performanceNeutral = [4]float32{.80, .84, .80, .85}
	performanceGood    = [4]float32{.21, .91, .47, .95}
	performanceFair    = [4]float32{1, .89, .20, .95}
	performanceWarn    = [4]float32{1, .62, .13, .95}
	performanceBad     = [4]float32{1, .23, .21, .95}
)

// Budget reference: 60 FPS (16.67ms). Counts are an explicit diagnostic heuristic.
func performanceFPSColor(fps float64) [4]float32 {
	if fps <= 0 || math.IsNaN(fps) {
		return performanceNeutral
	}
	switch {
	case fps >= 60:
		return performanceGood
	case fps >= 40:
		return performanceFair
	case fps >= 30:
		return performanceWarn
	default:
		return performanceBad
	}
}
func performanceTimeColor(ms float64) [4]float32 {
	if ms <= 0 || math.IsNaN(ms) {
		return performanceNeutral
	}
	switch {
	case ms <= 1000.0/60:
		return performanceGood
	case ms <= 25:
		return performanceFair
	case ms <= 1000.0/30:
		return performanceWarn
	default:
		return performanceBad
	}
}
func performanceMemoryColor(used, total uint64) [4]float32 {
	if used == 0 || total == 0 {
		return performanceNeutral
	}
	ratio := float64(used) / float64(total)
	switch {
	case ratio <= .5:
		return performanceGood
	case ratio <= .7:
		return performanceFair
	case ratio <= .85:
		return performanceWarn
	default:
		return performanceBad
	}
}
func performanceCallsColor(calls int) [4]float32 {
	switch {
	case calls <= 0:
		return performanceNeutral
	case calls <= 2000:
		return performanceGood
	case calls <= 5000:
		return performanceFair
	case calls <= 10000:
		return performanceWarn
	default:
		return performanceBad
	}
}
