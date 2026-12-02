package app

import (
	"runtime"

	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// Actor meshes and textures stay cached while any character uses them.
// Crowds that leave and previous maps release theirs here.
const actorSweepInterval = 30 // seconds between in-world checks

// sweepActorAssets releases what no living character holds. World transitions
// collect first so the previous scene's actors are already gone; in the
// world it waits for the runtime's own collections to avoid a stall.
func (a *App) sweepActorAssets(collect bool) {
	if a.assets == nil {
		return
	}
	if collect {
		runtime.GC()
	}
	if a.assets.SweepActorResources() > 0 && a.wv != nil && a.cfg.VulkanFrame == nil {
		// The packed crowd buffers index meshes by pointer; repack live ones.
		a.wv.crowdBatch.Delete()
		a.wv.crowdBatch = scene.CharacterBatch{}
	}
	a.nextActorSweep = a.clock + actorSweepInterval
}

func (a *App) updateActorSweep() {
	if a.assets == nil {
		return
	}
	if a.wv == nil || a.cfg.VulkanFrame == nil && (a.scene3d == nil || !a.scene3d.UsesCoreMapBatch()) {
		if a.clock >= a.nextActorSweep {
			a.sweepActorAssets(false)
		}
		return
	}
	if a.clock >= a.nextActorSweep {
		a.assets.ScheduleActorSweep()
		a.nextActorSweep = a.clock + actorSweepInterval
	}
	if a.assets.RetireActorResources() && a.cfg.VulkanFrame != nil {
		a.wv.crowdBatch.TrimVulkanGeometry()
	}
}
