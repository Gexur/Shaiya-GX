package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/dx11"

type dx11HoverPoint struct {
	x, y, width, height int
}

type dx11HoverSlot struct {
	point    dx11HoverPoint
	sequence uint64
	epoch    uint64
}

type dx11HoverReadback struct {
	device          *dx11.Device
	slots           [3]dx11HoverSlot
	request         dx11HoverPoint
	pending         bool
	sequence, epoch uint64
	ready           dx11HoverSlot
	value           float32
}

func (h *dx11HoverReadback) lookup(x, y, width, height int) (float32, bool) {
	h.request = dx11HoverPoint{x, y, width, height}
	h.pending = x >= 0 && y >= 0 && x < width && y < height
	return h.value, h.pending && h.ready.sequence != 0 && h.ready.point == h.request
}

func (h *dx11HoverReadback) submit(width, height int) error {
	available := -1
	for i, slot := range h.slots {
		if slot.sequence != 0 {
			value, ready, err := h.device.PollHover(i)
			if err != nil {
				return err
			}
			if !ready {
				continue
			}
			if slot.epoch == h.epoch && slot.sequence > h.ready.sequence {
				h.ready, h.value = slot, value
			}
			h.slots[i] = dx11HoverSlot{}
		}
		available = i
	}
	if !h.pending {
		return nil
	}
	h.pending = false
	if available < 0 || h.request.width != width || h.request.height != height {
		return nil
	}
	if err := h.device.RequestHover(available, h.request.x, h.request.y); err != nil {
		return err
	}
	h.sequence++
	h.slots[available] = dx11HoverSlot{point: h.request, sequence: h.sequence, epoch: h.epoch}
	return nil
}

func (h *dx11HoverReadback) reset() {
	h.epoch++
	h.ready = dx11HoverSlot{}
	h.pending = false
}
