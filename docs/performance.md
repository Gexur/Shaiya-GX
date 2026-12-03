# On-screen performance metrics

The small colored line centered at the top of the client is a development diagnostic. It reports frame timing and resource usage for the running client.

Typical layout:

```text
FPS | frame ms | CPU ms / GPU ms | RAM / VRAM~ MiB | DC | Vulkan
```

| Field | Meaning | Scope |
|---|---|---|
| FPS | Frames per second over the sampling interval | Scene and frame-limit dependent |
| Frame ms | Average elapsed time per frame | Includes frame pacing/waits; not just CPU or GPU work |
| CPU | Measured client update plus draw-submission time, in milliseconds | Not processor utilization, thread-wide profiling or a percentage |
| GPU | GPU duration reported by the active renderer, in milliseconds | Asynchronous results can lag; unavailable timing shows `--` |
| RAM | Resident memory of the client process, in MiB | Not total system usage or all virtual/reserved memory |
| VRAM~ | Estimated GPU image/buffer storage tracked by GX, in MiB | Excludes driver overhead and the window-system framebuffer; not exact device-wide VRAM usage |
| DC | Average draw calls per frame during the sampling interval | A rendering workload indicator, not a count of visible objects or triangles |
| Graphics API | Active graphics API (Vulkan 1.3 in the game client) | Matches the API recorded at startup |

Displayed values refresh approximately every 250 ms. FPS, frame time and CPU time use the frames in that interval. GPU time averages the timestamp results that became available during the interval and shows `--` if none arrived. Memory counters are sampled when the display refreshes. GPU timestamps are read only when available, avoiding a forced GPU wait. CPU and GPU overlap, so adding their times does not give total frame time.

## Colors

Colors are diagnostic heuristics, not pass/fail certification:

| Measurement | Green | Yellow | Orange | Red |
|---|---|---|---|---|
| FPS | 60 or more | 40–59 | 30–39 | Below 30 |
| Frame/CPU/GPU time | Up to 16.67 ms | Above 16.67 to 25 ms | Above 25 to 33.33 ms | Above 33.33 ms |
| RAM/estimated VRAM | Up to 50% of reported capacity | Above 50% to 70% | Above 70% to 85% | Above 85% |
| Draw calls | Up to 2,000 | 2,001–5,000 | 5,001–10,000 | Above 10,000 |

Unavailable or zero timing/capacity values use a neutral color. The memory ratio compares client usage with the reported machine/device capacity; it does not account for other applications' usage.

## Comparing performance

Use the same scene, camera, resolution, graphics settings, frame cap/VSync, data version and hardware/driver. Let loading settle before comparing. A frame cap can keep FPS fixed while CPU/GPU work changes; inspect timings too. Memory depends on cached resources and where the client has already traveled. A single gallery capture is an illustration, not a controlled benchmark or a guarantee for other machines.

Implementation: [HUD sampling and colors](../internal/app/performance.go), [GPU timestamps and counters](../internal/render/metrics.go), [platform memory reporting](../internal/platform). For optimization contributions, include reproducible before/after measurements and preserve original behavior and appearance.

## Local rendering optimizations

Current local work preserves original graphics, animation timing, visibility
margins and material ordering. Linux remains the development platform. These
changes are not yet published in the linked release packages.

- **Prepare static work when residency changes.** Resolve model/animation
  references, static bounding spheres and stable material groups when streamed
  cells load or unload. Per-frame rendering avoids asset-path hashing, repeated
  static transforms and sorting model groups. Animated rotors retain current
  transforms and bounds; native MAni/ordinary alpha thresholds stay separate.
- **Reuse matrix upload memory.** World and skin renderers keep upload arrays
  instead of allocating three arrays per part through CGO. Identical world/view/
  projection uniforms are not uploaded again. New scene passes invalidate that
  cache, and changed cameras/projections are compared explicitly.
- **Reuse identical terrain masks.** The conservative occlusion mask is reused
  only when view, projection, eye and streamed terrain revision are unchanged.
  Movement, rotation or residency changes rebuild it. Incomplete streaming and
  unsupported cameras continue to fail open. This is not previous-frame
  visibility prediction.

### Measured scope

A real-asset Linux OpenGL benchmark (`BenchmarkDefaultGlowOriginalMapWith`, map 1,
640×360, frozen camera/time, original glow enabled) measured:

| Metric | Before | After |
| --- | ---: | ---: |
| Time per benchmark frame | 1.421 ms | 0.653 ms |
| Heap allocations per frame | 377 | 41 |
| Allocated bytes per frame | 40,255 | 11,159 |
| Draw calls per frame | 159 | 159 |

Hardware: NVIDIA RTX 3050, driver 615.78.08. These are local benchmark results,
not universal FPS or isolated GPU timings. The benchmark includes a final
`glFinish`; CPU profiles include asset setup, while the benchmark timer excludes
initialization. A stationary-camera mask benefits from exact reuse; moving
cameras still rebuild it. CPU/heap profiles and logs are private in
`work/optimization-before.*` and `work/optimization-after.*`.

Validation covers real-map pixel comparisons, stable equal-depth material
ordering, terrain streaming routes, MAni/VANI, actor/weapon animation, shadows,
reflection/water state restoration, UI and isolated N2 gameplay. The VANI
residency test now advances using the resource's actual authored interval rather
than assuming every file has a 100 ms interval. No quality reduction or shader
replacement was used to obtain these measurements.


## Subsequent sector/streaming/LOD work

See [streaming and LOD](streaming-lod.md) for visibility sectors, asynchronous
CPU loading, bounded GPU work, conservative object LOD and later measurements.
Initial compressed-mipmap uploads can still exceed the soft frame budget.

## GPU preference in the OpenGL reference

The client requests a dedicated GPU before GLFW creates its OpenGL context.
Linux discovers accessible PCI render devices through DRM/sysfs, recognizes
NVIDIA/nouveau and discrete AMDGPU adapters, and uses reported VRAM as a
secondary preference. AMD's kernel FUSION flag distinguishes an APU from a
discrete card; shared memory size alone is not sufficient. Unknown devices keep
the driver default when no recognized dedicated adapter is available. A single
GPU needs no offload override. This is a startup preference, not a performance
benchmark or a guarantee of the fastest adapter on every multi-GPU machine.

Mesa selection uses the explicit PCI form of [DRI_PRIME](https://docs.mesa3d.org/envvars.html#dri-prime).
Proprietary NVIDIA additionally uses its documented [PRIME offload variables](https://download.nvidia.com/XFree86/Linux-x86_64/545.29.06/README/primerenderoffload.html).
Existing PRIME, GLX/EGL vendor and software-rendering overrides are respected,
including `DRI_PRIME=0` to retain the system default. The startup OpenGL log
reports the renderer actually selected by the driver.

Windows source exports the high-performance requests documented by
[NVIDIA](https://developer.download.nvidia.com/devzone/devcenter/gamegraphics/files/OptimusRenderingPolicies.pdf)
and [AMD](https://gpuopen.com/learn/amdpowerxpressrequesthighperformance/).
System/user graphics preferences still take precedence. This local patch has
Linux policy tests and a native single-GPU smoke test; physical hybrid hardware
and the Windows exports have not been validated at runtime.


## Compact geometry indices

Immutable static, animated-topology and skinned meshes use unsigned 16-bit GPU
indices when every referenced vertex fits. Larger index ranges keep 32 bits;
dynamic triangle streams keep their existing format. Direct, instanced, terrain
indirect and offset draws use the stored element type and byte width. Topology,
vertex data, UVs, textures, collisions and draw order are unchanged.

On the checked 640x360 map 1 scene, resident GPU storage dropped from 138,869,468
to 133,606,844 bytes (5,262,624 bytes saved), with identical rendered pixels. The
full-frame benchmark kept 159 draws and measured 0.566 versus 0.522 ms in this
run; this is local evidence, not a promised FPS gain. Benchmark warmup now waits
for initial residency to finish. Index buffers shrink by 50% where eligible,
not total VRAM by 50%. The real-asset audit found no exact duplicated SMOD
vertices to remove, so it does not justify lossy model or texture changes.


## Map 1 populated-scene bottleneck

A desktop-resolution reproduction at `(996.458, 12.76, 787.152)`, using a private
disposable database replica, the equipped character and nearby server entities,
measured 47–49 ms per frame across four headings. The CPU profile attributed
about 79% to projecting character/NPC shadows onto nearby scene objects: each
shadow repeatedly transformed and tested entire building meshes. A scenery-only
fixture with frozen/empty actor state did not expose this cost.

The requested scope is now the local character shadow only, on terrain/dungeon
floor geometry. Object receiver projection and all other actor shadow captures
were removed. The same populated-scene probe measured 4.25–5.64 ms per frame.
This is the result of removing that feature's work, not an appearance-identical
benchmark of the previous all-actor shadow system. Desktop/GPU contention and
actual camera/input can affect user FPS. GPU timestamp intervals can include
periods waiting for CPU submissions; a large interval alone does not establish
that shaders or asset geometry are the bottleneck.


## Dungeon visibility and fog

DUN worlds use authored WLD fog when available. The stock placeholder keeps fog
disabled while retaining the WLD distance for the projection far plane. Field
and underwater rendering retain their existing settings.

The old eager dungeon path submitted every DG fragment and every MAni/SMOD/VAni
placement. It now rejects off-camera bounds and uses a conservative CPU depth
mask from actual opaque DG/static-model triangles. Alpha coverage must be complete
at every authored mip, including DXT alpha modes; doors, grates and unknown alpha
remain openings. Collision hulls and room-sized solid boxes are not occluders.
Moving rotors and vertex animations do not contribute occluders.

The dungeon mask is 426×240 and uses spatial bins with a budget of about 8192
nearby triangles per camera update. Cells are sampled at their centres, so a wall
made of many triangles has no seams, and triangles crossing the camera plane are
clipped. Up to four workers fill private masks. Fields use a 256×144 mask with a
lowered terrain surface within 400 units and opaque static objects within 80 units
of the camera. It is reused only for an identical view/projection. It has no GPU readback,
blocking occlusion query or previous-frame visibility. Clipped reflection and
shadow passes do not reuse the main-view mask. Bounds cover full animated frames.
Consecutive single-material model instances share draws without changing native
material order. DG merges are likewise limited to consecutive matching spatial
materials; multipart object order is preserved. Dungeon GPU meshes are released
when their world closes.

The current mask was measured with 200 actors, an orbiting camera and 1920×1080
offscreen frames on an RTX 3050 (earlier mask → current mask, medians):

| Scene | Vulkan draws | Vulkan frame p50 | Vulkan frame p95 |
|---|---:|---:|---:|
| Map 1 | 135 → 122 | 5.59 → 5.41 ms | 6.96 → 6.76 ms |
| Map 2 | 206 → 157 | 7.24 → 6.16 ms | 8.58 → 7.24 ms |
| Map 19 | 147 → 136 | 4.92 → 5.05 ms | 7.17 → 6.62 ms |
| Map 3 dungeon | 456 → 211 | 2.90 → 3.07 ms | 5.50 → 4.05 ms |
| Map 15 dungeon | 395 → 124 | 3.89 → 3.75 ms | 7.66 → 5.45 ms |

Forty Vulkan captures matched a frame without occlusion. Direct3D 11 through DXVK
matched in sixteen captures of maps 2 and 15. In the dungeon pixel test one of the
views changes 18 pixels (maximum channel difference 21) at a hairline gap between
meshes; the test allows at most 64 channels and a difference of 32. Wine's own
Direct3D translation differs in batched foliage with and without occlusion.
Native Windows remains unmeasured.

The following comparison measured the earlier mask. A real-assets GL comparison covers seven dungeons, 176 camera views, animation,
three aspect ratios and a map-3 arrival position. The optimized and complete
reference traversals produced byte-identical pixels in those views. These are
world-geometry draw calls, excluding UI/entities/effects outside that traversal;
they are not whole-frame FPS claims.

| Dungeon map | Previous draws | Mean optimized draws | Mean reduction |
|---|---:|---:|---:|
| 3 | 2332 | 308.9 | 86.8% |
| 4 | 450 | 70.8 | 84.3% |
| 5 | 1236 | 153.6 | 87.6% |
| 6 | 545 | 83.2 | 84.7% |
| 7 | 1541 | 158.3 | 89.7% |
| 8 | 545 | 83.2 | 84.7% |
| 9 | 1891 | 218.9 | 88.4% |

Regression checks also cover the ordinary field batching/terrain mask, the login
MAni backdrop, the character's dungeon shadow, alpha mip handling, an open doorway
and camera changes. Evidence is kept locally under `work/dungeon-render/` and
`work/dungeon-*-gl.log`; these resources and captures are not distribution assets.


## Stable lighting on coincident world surfaces

Some SMOD assets author front and back surfaces at the same position with
opposite normals and different triangle diagonals. Drawing both sheets into the
float depth buffer makes subpixel camera movement alternate between their
lighting. The map 1 market wood walls are a reproducible example.

Static model preparation now identifies opposite coplanar coverage, checking
vertices, edge midpoints and triangle centers. These faces use clockwise
back-face culling. Unpaired surfaces retain two-sided coverage, including
cutout foliage and thin decorations. Mixed material parts split into compact
vertex/index buffers; UVs, normals, textures, collisions and authored files stay
unchanged. Async streaming performs this classification on its CPU workers,
before GL upload, and LOD meshes retain the resulting surface contract.

The rendering change applies to streamed and eager world objects and instanced
copies. It does not depend on an asset filename or an anti-aliasing option and
uses no depth bias. Mixed parts may add a draw call; no general FPS improvement
is claimed. A float-depth map 1 regression checks camera motion from eight views
in normal and reverse depth. Separate GL tests check both sides, cutout holes,
unpaired foliage and raster-state cleanup; field/dungeon batching comparisons
use the same surface contract.

## Dungeon cursor and stationary mob queries

Cursor hover uses a three-slot, one-pixel PBO readback ring with zero-timeout
fences. CPU reads occur only after a transfer completes; an unavailable sample
keeps the cursor neutral. Samples match cursor coordinates, viewport and depth
convention, and expire after three captured frames. Hover feedback can therefore
lag briefly; actual clicks still validate the captured scene depth synchronously
with the original tolerance. Resize, map changes and shutdown discard pending
samples and release their buffers. Off-target fallback candidates are rejected
before requesting depth.

Each mob caches its visual grounding result while its interpolated XYZ, world,
height-authority flag and position-reset serial remain identical. Movement,
a changed server height, respawn/teleport or a new map recomputes the result.
Replacing an entity also replaces its actor/cache. Network positions, original
support queries and different-floor handling remain unchanged; animations and
effects continue updating for stationary mobs.

Local three-run median measurements on Ryzen 5700G / RTX 3050, NVIDIA 615.78.08:

| Isolated operation | Before | After |
| --- | ---: | ---: |
| 1280×720 depth copy plus cursor hover | 1.685 ms | 0.148 ms |
| Ground queries for 256 stationary mobs, original dungeon map 15 | 0.583 ms | 0.00102 ms |

These benchmarks isolate the reported costs; they do not establish whole-scene
FPS or eliminate the need for live dungeon validation. GPU benchmark cases each
own a current context on their locked OS thread. Real-asset regressions cover
hover/click occlusion, standard/reversed depth, map/resize invalidation and
matching visual heights on dungeon floors and outdoor terrain.

## Reproducible CPU/render baseline

Use the [client measurement harness](client-measurement.md) for repeated real-asset
scenes, verified visible water, dungeons, 200/400-actor stress and synthetic packet
pumping. It separates update/draw submission, explicit GPU queue wait and distinct
GPU timestamp samples, with p50/p95/p99, captures and isolated profiles. Hidden
throughput is not presented FPS; shared-GPU runs are explicitly classified.

## Client baseline without a competing game (2026-11-16)

A separate quiet-desktop run of the [measurement harness](client-measurement.md)
used Linux, Ryzen 7 5700G, RTX 3050, NVIDIA 615.78.08 and Go 1.27.4 at 1280×720.
WoW was closed and absent from the recorded GPU process snapshots. Eleven scenes
ran three times with 900 frames each (29,700 unprofiled frames); two additional
3,000-frame CPU profiles were kept separate. These are hidden-window submission
timings with bounded GPU queue depth, not presented FPS or a player-capacity claim.

| Scene | CPU submission p50 ms | p95 ms | p99 ms |
|---|---:|---:|---:|
| world-stream | 0.831 | 0.966 | 1.070 |
| water-visible | 5.328 | 6.586 | 7.597 |
| crowd-200 | 6.519 | 7.481 | 8.438 |
| crowd-400 | 13.018 | 14.659 | 16.305 |
| crowd-effects | 7.866 | 8.519 | 9.745 |
| crowd-network | 6.693 | 7.610 | 8.744 |
| dungeon | 13.529 | 14.960 | 16.015 |

The follow-up priorities are actor pose/bounds preparation for crowds, and
effect submission/buffer streaming for the visible map-15 dungeon. Preserve
visible animation, shadow/reflection participation and transparent draw order;
validate each change independently before introducing general parallelism or
changing glow. No renderer optimization was included in this measurement update.
Machine contention, camera/workload and timing mode must match for comparisons.

## Pose sampling and identical inverse-bind palettes (2026-11-16)

The client now reuses actor-owned final-matrix storage, decomposes immutable ANI
rest transforms once when loading the shared clip, and evaluates one palette for
parts whose complete inverse-bind arrays match exactly. Different bind arrays
retain independent palettes. Animation sampling times, matrix multiplication
order, bounds, reflection and shadow visibility remain unchanged.

A focused Linux/OpenGL comparison used the original baseline binary and the new
binary, four scenes, three shuffled repetitions per binary and 300 frames per run
(7,200 measured frames). These are short before/after batches, not an alternating
binary experiment; normal desktop noise remains. All GPU samples were valid and
all expected assets/actors loaded. Median CPU submission wall times:

| Scene | Before ms | After ms | Reduction |
|---|---:|---:|---:|
| 200 actors | 6.319 | 5.161 | 18.3% |
| 400 actors | 12.915 | 10.099 | 21.8% |
| Field | 0.729 | 0.729 | unchanged |
| Visible water | 5.068 | 4.708 | 7.1% observed |

The water change is not attributed to this pose optimization: scene/driver noise
can affect it. Do not extrapolate presented FPS or universal performance gains.
Allocated Go bytes per frame fell from about 631 KB to 12 KB for 200 actors and
1,259 KB to 22 KB for 400 actors; allocation counts fell by one per actor/frame.

Unit tests cover storage reuse, actor isolation, different inverse binds, outfit
replacement, clip growth/shrinkage, identity fallback and exact bounds. The native
GL test also compares original player/monster/vehicle part matrices against
independent per-part evaluation with uncached rest decomposition. Existing twelve
mixed camera/clip-plane views and 144 shadow placements preserve culling pixels.
The harness captures themselves differ between processes because of animated
scene content; no whole-scene pixel equality is claimed for those captures.
Private measurements and captures: `work/client-measure/pose-before/` and
`work/client-measure/pose-after/`. Conservative pre-pose rejection and dungeon
effect improvements are documented in the follow-up sections below.

## Consecutive map effects share scene setup (2026-11-16)

Map effects now enter and leave the scene shader pass once per camera, retaining
placement/emitter/particle order and independent draws. Standalone effect callers
keep their existing setup/restore behavior. No textures, blending, particle counts
or camera visibility rules changed. Real-map traversal and synthetic mixed
single/instanced 3DE effects preserve pixels, including clipping and a following
ordinary mesh draw. Original mirrored lamps and zero-life emitters also pass.

Focused short measurements use the same three repetitions of 300 frames per case
and binary. See private `work/client-measure/effects-before/` and `effects-after/`.
Dungeon median CPU submission was 13.069 → 12.607 ms (3.5% observed), with
per-run medians of 12.858–13.319 and 12.262–12.890 ms. Crowd-effects was
6.707 → 6.340 ms (5.5% observed), with overlapping per-run ranges.
Do not attribute all timing variation to this small state-call reduction: desktop
noise and wide ranges remain. No streaming/storage strategy changed in this step.

A subsequent experiment retained streamed mesh indices when consecutive topology
arrays were identical, while still orphaning/updating vertex storage. It was
**not retained**: three 300-frame repetitions produced overlapping dungeon
medians and no consistent improvement; the crowd-effects case was slower.
Private experiment output is `work/client-measure/stream-after/`; the retained
comparison is `effects-after/`. Existing streaming/orphaning remains in place.

## Conservative actor rejection before pose sampling (2026-11-16)

`Character.Visible` first tests an enclosing box that needs no current pose. It
falls through to the unchanged exact `WorldBounds` test whenever that box is
visible or unavailable. Each clip stores a per-bone bound on global rotation
stretch and translation reach, built in the sampler's parent order. Translation
interpolation stays inside its endpoint hull; normalized interior quaternion
interpolation preserves length. Raw endpoint norm error, float32 arithmetic and
outward box rounding receive conservative margins. Equipment and inverse-bind
boxes contribute to the actor envelope. Affine world transforms account for
nonuniform scale, shear and reflection.

The actor cache tracks clip, part identities, equipment transforms and mounted
state; asset geometry/bind data remain immutable. Cloth, unknown geometry,
non-affine/nonfinite or overflow-risk matrices, uncertain quaternion/key data and unsupported
large keyframe indices retain exact culling. A rejection is evaluated separately
for each camera/clip plane; it never suppresses shadow fitting. Name anchors
sample their crown binds on demand when the body palette is stale, preserving
labels without preparing every skin part.

Focused Linux/OpenGL comparison: three 300-frame repetitions per scene and
binary, 18 runs / 5,400 measured frames. All GPU samples were valid and no assets
were missing. CPU submission wall times (not presented FPS):

| Scene | Before p50 / p99 ms | After p50 / p99 ms |
|---|---:|---:|
| 200 actors | 5.052 / 6.866 | 4.681 / 6.474 |
| 400 actors | 9.918 / 11.839 | 9.920 / 12.179 |
| Visible water | 4.596 / 6.082 | 4.655 / 6.689 |

The 200-actor median fell 7.3%; per-run medians were 5.014–5.089 before and
4.644–4.761 after. The 400-actor median was unchanged. Water and tail timings
fluctuated; no improvement is claimed for them. These are short sequential
before/after batches on a normal desktop, not exclusive hardware measurements.
A subsequent final-binary check showed desktop drift, so an additional adjacent
old/new pair was run: 200 actors 4.684 → 4.509 ms (3.7% observed), and 400 actors
9.335 → 9.333 ms (unchanged). The initial 7.3% is therefore not a guaranteed gain.
These checks add six runs / 1,800 frames (7,200 frames overall); private outputs
are `precull-final-check/` and `precull-paired-{before,after}/`. Reused binaries
are identified by their hashes; the paired old binary is the same original
`effects-after.test`, despite the runner also recording current checkout source.
Benefit depends on how many actors can be rejected by the coarse envelope;
visible actors still use exact poses and bounds.

Validation includes 500 random affine-world/time comparisons against exact
animated/equipment boxes, camera switching, clip planes, mount/outfit/clip
invalidation, uncertain-data fallback and current crown sampling after skipped
body poses. Original player, monster and vehicle bounds are also checked. Twelve
main/reflected views and 144 shadow placements preserve pixels; original NPC
nameplate, picking and lazy name-depth tests pass. Unit/vet, integration vet,
scene race tests and native Linux build pass. Private artifacts:
`work/client-measure/precull-before/`, `precull-after/`, `precull-install/`.

## Shared instance upload for effects

The renderer packs instance matrices and tint colors into one OpenGL buffer
upload. The VAO reads the matrix prefix and the shader reads the colors at
the end of the buffer. This removes one buffer upload per colored batch
while retaining the particle order, blending and draw count. Ground item
batches use the same path.

An interleaved Linux/OpenGL comparison on the RTX 3050 at 1280×720 used three
repetitions of 360 frames per scene and binary. The table reports the median
of the three per-run submission medians. Submission wall time includes the
driver, and the hidden window does not present frames.

| Scene | Separate uploads | Shared upload |
|---|---:|---:|
| Map 15 dungeon | 12.671 ms | 12.096 ms |
| 200 actors and combat effects | 6.406 ms | 6.413 ms |
| Visible water | 5.080 ms | 5.077 ms |
| Field | 0.747 ms | 0.735 ms |

All three dungeon pairings improved. Whole-loop time fell from 12.715 to
12.219 ms per frame in that scene. The other scenes did not show a material
submission change. A third binary also grouped adjacent compatible quads.
It produced no consistent improvement over the shared upload and was
discarded. The experiment recorded 12,960 valid GPU timestamp samples
with no missing assets. Existing OpenGL comparisons cover blend modes,
animated 3DE frames, clip planes, water and subsequent draws.

## Affine pose products and shared world transforms

Skeletal composition, inverse-bind palettes and skinned bounds use the affine
matrix product where applicable. Projective or nonfinite inputs retain the
full matrix product. During each bounds calculation, parts with identical
inverse-bind palettes share bone-to-world transforms for the bones they use.
Each mesh keeps its own bounds, and animation sampling and draw order are
unchanged.

The same Linux/OpenGL fixture at 1280×720 ran three interleaved repetitions
of 360 frames per scene and binary. Values are medians of the per-run
submission p50 or p99 and whole-loop averages, in milliseconds per frame.

| Scene | Submission p50 before → after | Submission p99 before → after | Whole loop before → after |
|---|---:|---:|---:|
| 200 actors | 5.156 → 4.475 | 6.887 → 6.227 | 5.293 → 4.576 |
| 400 actors | 10.649 → 8.985 | 12.768 → 10.896 | 10.812 → 9.095 |
| Field | 0.770 → 0.738 | 1.117 → 0.922 | 0.891 → 0.856 |
| Visible water | 5.231 → 5.188 | 6.683 → 6.454 | 5.299 → 5.198 |

Each crowd pairing improved at p50. Tail times varied; one optimized
400-actor run had a higher p99 than its baseline. Field and water differences
were small. The isolated 64-bone pose benchmark fell from 11.30 µs to 8.34 µs
per operation, with zero steady-state allocations in both versions.
Submission includes driver work, and the fixture runs without presentation.
In separate 3,000-frame profiles of the 400-actor case, direct matrix
product samples fell from 8.65 s to 3.97 s, counting the affine and full
products together in the optimized profile.

Tests compare the affine product with the full product, including fallback
inputs, and compare real character, monster and vehicle palettes with an
independent full-product reference. OpenGL checks cover main and reflected
views, shadows, cloth and nameplates.

## Player crowd rendering with native cloth

Character rendering sends the world and camera matrices once per actor and
reuses a palette across consecutive parts with identical inverse binds.
Visible player and bot capes are prepared on up to four CPU threads in large
crowds. This uses the same per-actor solver and substeps. OpenGL mesh uploads
and ordered draws remain on the render thread.

The seeded 300-bot fixture used map 1 at 1280×720, with weapons and cloth
equipped and skill effects disabled. Three alternating runs of 240 frames
per version returned the following medians of per-run statistics.

| Version | Submission p50 | Submission p99 | Whole loop | Draws/frame |
|---|---:|---:|---:|---:|
| Baseline | 34.566 ms | 37.272 ms | 34.738 ms | 3,293 |
| Shared world matrices and palette uploads | 34.055 ms | 41.785 ms | 34.509 ms | 3,293 |
| Shared uploads and parallel cloth | 20.322 ms | 22.983 ms | 20.529 ms | 3,293 |

In the separate baseline CPU profile, cloth preparation accounted for 51.1%
of samples and the local bot simulation accounted for 1.2%. The parallel
pass improves frame submission time. It retains the cloth simulation work.
Precomputing additional cloth coefficients did not consistently improve
submission in a follow-up comparison and was discarded.

Phoenix groups bot instances by preset and shared pose and batches the
mesh draws. GX retains each actor's animation clock and cloth state.
The remaining draw count makes instancing with independent palette offsets
a separate candidate. See [Phoenix's bot renderer](https://github.com/Spelunkern/Phoenix-Engine/blob/f1ba55122de7def1e3c49f69eaaccf6922f89a1a/src/character/bot_manager.h#L849-L893).

## Instanced PvP characters and projected cloth detail

In large crowds with skill effects disabled, GX groups compatible skinned
parts and rigid equipment. The skin shader reads a separate bone palette,
camera transform, and corpse fade value for each instance. Mesh, texture,
cutout and lighting state remain part of the group key. Concealed characters,
blended attachments, and shadow captures use the serial path. Mount draws
keep their order. The body-only clip envelope also rejects off-camera
cloaked characters when it can enclose their original skinned bounds.

Small projected capes use staggered refresh times and a shorter simulation
budget. Large capes keep their full solver. The sampled cape mesh follows the
actor between updates, and clipped captures use the full cloth path.

A seeded, interleaved 300-bot comparison with skill effects off and a shared
desktop GPU used 240 frames in each of three runs per version at 1280×720.
The following values are medians of the corresponding per-run statistics.

| Version | Submission p50 | Submission p99 | Whole loop | Full-frame draws |
|---|---:|---:|---:|---:|
| Previous parallel cloth | 19.854 ms | 22.437 ms | 20.005 ms | 3,293 |
| Instancing, body rejection and cloth detail | 14.343 ms | 16.553 ms | 14.463 ms | 1,278 |

The final main-camera bot pass had 300 skinned batches, 33 rigid equipment
batches and 288 cape draws. The full-frame counts also include the map,
overlays and secondary passes. A wider 600-bot view measured 24.308 ms per
frame for the whole loop and 1,703 full-frame draws in one run. These
measurements do not establish presented FPS.

A controlled OpenGL fixture with 24 independent animation phases, a
fading corpse and original equipment produced identical pixels in two
camera passes while reducing draws from 216 to 32. Tests also cover nearby
full cloth, reduced distant cadence, fallback in clipped passes, and
rejection before preparing poses for cloaked actors.

## Instanced cloth and depth-tested nameplates

Opaque capes share draws by mesh and material. Each instance reads its own
deformed positions from a resident storage buffer. A changed pose uploads
one packed list of position ranges and a compute pass copies it to the
resident slots. A fully unchanged pose sends only the current instance
transform. A growing or heavily changed buffer uses a full position upload.
Cloth uses the authored UVs and its existing unlit shader. The CPU no longer
reconstructs normals for that unlit surface.

Nameplates carry depth per quad, and solid health bars share the active glyph
batch. This preserves their draw order and per-label depth test with fewer
sprite submissions. Capes below roughly 24 projected actor pixels use a
12 Hz refresh with a smaller solver budget. Larger capes retain the previous
quality tiers, and near, clipped and shadow passes retain the full solver.

Three interleaved Linux runs of 240 frames per variant used the seeded
600-bot scene at 1280×720 with skill effects disabled.

| Variant | Whole loop ms/frame | Full-frame draws |
|---|---:|---:|
| Before | 24.295 | 1,703 |
| Instanced capes, dirty uploads and no normal rebuild | 22.701 | 1,166 |
| Also batch nameplates | 22.484 | 576 |

In three additional 180-frame paired tests, the far tier reduced whole-loop
time from 22.260 to 20.921 ms. This is an isolated comparison with the prior
tier. In the 600-bot scene, cloak draws fell from 585 to 47 and UI draws fell
from 624 to 38. The position stream averaged 580 kB per frame when the
instanced path uploaded the entire buffer. Dirty-range uploads averaged
203 kB, or 162 kB with the far tier. The total excludes instance transforms.
In matched 900-frame profiles, CPU samples fell from 30.94 s to 25.19 s.
Cloth preparation and bounds still account for about 37% each in the final
profile, with pose work included in the bounds count.

Native OpenGL tests compare serial and instanced cloak pixels in two cameras,
test moving unchanged meshes and one changed range, and verify label depth
across mixed depths and solid quads. The maximum bot count also exercises
buffer release.

## Parallel crowd visibility and cheaper skin poses

Remote players and local PvP bots prepare frustum and clip visibility with
up to four workers. Each worker owns its actor's pose, so submission follows
the original order and the GL thread still does all drawing. The same
animated bounds, terrain occlusion and mount ordering apply.

Skin palette preparation computes only the bones weighted by the pieces
that share an inverse-bind palette. Crowd uploads omit trailing unused
matrices while retaining the authored bone indices. Unknown weights use
the full palette. Attachment and cloth pin joints still use the complete
skeleton. Cloth reuses a spring force when the native graph repeats the
same spring in reverse. Both contributions retain their original order,
and each cloth keeps its own position and velocity.

Three interleaved 240-frame runs per variant used the seeded 600-bot scene
with skill effects disabled, at 1280×720 on a shared desktop. These are
medians of the individual run statistics.

| Variant | Whole loop ms/frame | Submission p50 / p99 ms | Full-frame draws |
|---|---:|---:|---:|
| Previous build | 21.307 | 21.117 / 24.797 | 576 |
| Parallel visibility and sparse palettes | 12.286 | 12.194 / 14.469 | 576 |
| Also reuse reverse spring forces | 11.991 | 11.713 / 14.657 | 576 |

At this camera the final frame submitted 5.80 MB of skinning matrices in
300 skinned batches. The timings are from a hidden window without presentation.
Separate 900-frame profiles collected 25.49 s, 22.24 s and 20.34 s of CPU
samples for the three variants. In the final profile, posed bounds and cloth
preparation took 7.43 s and 6.75 s respectively. The bounds count includes
pose preparation. Two paired 300-bot runs measured 13.170 → 8.010 ms for
the whole loop. Two paired scenes with 200 remote players, 120 monsters and
80 NPCs measured 9.021 → 6.973 ms.

## Crowd preparation scaling and skinned multi-draw

This section records measurements from the earlier OpenGL 4.5 implementation.

The crowd distributes camera visibility, cloth preparation and per-actor draw
preparation across scheduler threads. The worker count grows with both
`GOMAXPROCS` and the number of characters in the pass, keeping at least 24
candidate actors per worker on average. Workers read the finished terrain
mask. The render thread owns OpenGL, submission order and occlusion counters.

If the clip envelope sits entirely inside the camera, the crowd accepts it
without posed bounds. A bound intersecting a plane is refined with the posed
geometry. A point known to lie inside the body bounds can also rule out
terrain occlusion before visiting each posed part. Uncertain cases use the
full animated bounds and terrain test.

Skinned geometry is packed into bounded GPU buffers per crowd. A multi-draw
combines consecutive groups that share the same index width and back-face
culling state. Every command keeps its texture, alpha cutoff, lighting and
palette offsets. Texture views reuse the authored mip storage and preserve
wrapping. This path uses `GL_ARB_bindless_texture` and
`GL_ARB_shader_draw_parameters`. When either extension is unavailable, the
renderer uses ordinary instancing. [Khronos bindless texture extension](https://registry.khronos.org/OpenGL/extensions/ARB/ARB_bindless_texture.txt),
[Khronos shader draw parameters extension](https://registry.khronos.org/OpenGL/extensions/ARB/ARB_shader_draw_parameters.txt).

Three interleaved 240-frame runs per variant used the seeded 600-bot scene
with skill effects disabled at 1280×720. These medians measure a hidden
window on a shared Ryzen 7 5700G and RTX 3050 desktop.

| Variant | Whole loop ms/frame | Submission p50 / p99 ms | Full-frame GL calls |
|---|---:|---:|---:|
| Previous build | 11.335 | 11.205 / 13.821 | 576 |
| Scaled workers and conservative visibility | 9.055 | 8.696 / 10.650 | 576 |
| Also submit skinned groups with multi-draw | 8.176 | 8.059 / 9.807 | 370 |

The 300 skin groups occupied 94 GL submissions. The packed skin cache
added about 9.45 MB of renderer-owned storage in this scene. A separate
three-run comparison of the final binary at `GOMAXPROCS` 4, 8 and 16 measured
10.404, 8.617 and 8.141 ms for the whole loop. These timings exclude display
presentation.

In matched 900-frame profiles at `GOMAXPROCS=16`, posed bounds fell from
7.55 to 3.82 seconds of CPU samples. Across all threads the profile increased
from 20.99 to 23.31 CPU seconds. A trial capping only cloth at eight workers
increased the whole loop from 7.864 to 8.275 ms in two paired runs. The
automatic worker count keeps the lower frame time. A smaller 300-bot case
measured 7.840 → 5.731 ms. Two paired 400-actor scenes with skill effects off
measured 5.419 → 5.118 ms and 606 → 511 GL submissions.

## Reduced simulation grids for distant capes

Crowd capes switch to a reduced simulation grid below 38 projected actor
pixels. The grid keeps the original columns and the top, bottom and pinned
rows, simulating every other unpinned row. The renderer interpolates movement
across the existing vertices and retains the authored rest shape, triangles and
UVs. Each character owns its positions and velocities. A cloak stays on the
small grid until it reaches 44 projected pixels, then resumes the full grid
from the displayed surface. Nearby characters and clipped or shadow passes
use the original grid.

Five interleaved runs at 1280×720 in the seeded 600-bot fight with skill
effects disabled measured 7.649 → 7.390 ms for the whole loop, with submission
p99 at 9.177 → 8.672 ms. Draw submissions and cloth position upload size
remained at about 370 calls and 162 kB per frame, respectively. The simulation
reduction preserves the GPU mesh. Measurements were made in a hidden window
on a shared desktop.

The 600-bot diagnostic counted roughly 21,300 live simulation points out of
36,200 authored vertices. In separate 900-frame profiles, the cloth update
fell from 9.89 to 5.74 seconds of CPU samples and total CPU samples went from
23.18 to 20.07 seconds. Two 300-bot pairs measured 5.603 → 5.336 ms for the
whole loop. An exact animation-phase diagnostic found a potential duplicate
for about 6% of visible actors, so this change adds no pose cache.

## PvP effects with ordered parallel preparation

Crowd character geometry stays batched with skill effects enabled. Weapon
transparency follows opaque geometry and uses its completed depth buffer.
Within each transparent pass, actor, emitter, particle and blend order are
preserved. Workers advance independent effect instances and prepare their
placements, materials and animation samples. Effects following a 3DE path
read the birth vertex directly from immutable keys. The GL thread performs
resource creation, uploads, blend changes and submission.

Original 3DE topology and authored position/UV keys stay in bounded GPU
storage. Each particle supplies its original key pair and interpolation
factor. Particles at different animation phases can share an instanced draw.
The transparent pass shares one instance upload per bounded range and joins
consecutive draws with identical geometry, texture, wrap and blend state.
Geometry that exceeds the resident budget uses CPU sampling. Draw calls for
opaque crowds use the existing instancing path. Shadow and ordinary UI passes
retain their original path. Particle counts, lifetime, cadence and material
definitions are kept.

The seeded 600-bot case at 1280×720 with skill effects enabled measured the
following on Linux and RTX 3050 in a hidden shared-desktop window. Each row
is the median of three 180-frame runs. The two rows use the same fixture in
separate interleaved stage comparisons.

| Version | Whole loop ms/frame | Submission p99 ms | GL calls/frame |
|---|---:|---:|---:|
| Before the effects work | 52.248 | 58.677 | 9,860 |
| Complete effects path | 17.700 | 20.063 | 2,167 |

GPU key sampling, with opaque batching and parallel preparation, reached
28.865 ms before the shared upload and adjacent draw merges. At the final
revision one trial each with `GOMAXPROCS=4` and `=8` measured 20.866 and
18.788 ms. The 16-thread trial set above measured 17.700 ms. Real-asset GL
comparisons cover glows, enchantments, reflections, map effects and cooldowns.
The animated 3DE fixture checks sampled UVs and colors pixel-for-pixel against
CPU sampling with mixed blend modes and a clip plane.

Separate 900-frame profiles collected 61.28 → 32.98 CPU seconds. One 300-bot
effects-on comparison measured 31.578 → 12.529 ms. The map-15 dungeon control
measured 11.792 → 8.236 ms. The measurements exclude display presentation.

## Ordered multi-draw for combat effects

This section records measurements from the earlier OpenGL 4.5 implementation.

Consecutive effect draws with the same blend factors and index format share
an indirect OpenGL submission. A bounded scene cache packs immutable mesh
topology and the original 3DE position and UV keys. Each command selects its
own geometry, texture and wrap mode. The GL thread submits commands in their
original order and keeps depth testing active with depth writes disabled.
Drivers without bindless textures use the compact instanced path. Animated
geometry beyond the resident cache can still use CPU sampling, and small
passes use ordinary instancing.

Effects are unlit and unfogged. The compact shader needs only a projected
matrix, tint and 3DE key selection, reducing the main-camera instance upload
from 224 to 96 bytes. The clipped reflection pass also supplies the original
world matrix. Workers use the current camera's read-only terrain mask to
discard fully hidden groups of billboard particles and compact the surviving
placements in order. Simulation and particle lifetimes continue normally.

Three interleaved 180-frame pairs per case on Ryzen 7 5700G and RTX 3050,
at 1280×720 in a hidden window on a shared desktop with effects enabled.

| Local PvP fixture | Whole loop ms/frame before → after | Submission p99 ms before → after | GL calls/frame before → after |
|---|---:|---:|---:|
| 300 bots | 12.428 → 7.764 | 14.562 → 9.500 | 1,437 → 624 |
| 600 bots | 17.753 → 10.791 | 19.947 → 12.255 | 2,167 → 851 |

A single 600-bot run per intermediate stage measured 16.968 ms with compact
uploads and 14.264 ms with worker-side occlusion added. Single control pairs
measured 7.342 → 7.237 ms with 600 bots and skill effects disabled, and
8.256 → 4.537 ms in the map-15 dungeon. Renderer-owned memory for the 600-bot
effects run rose by about 4.8 MiB. The controlled pixel comparison covers mixed
textures, wrap modes, 3DE keyframes, alpha and additive blending, opaque depth,
reverse depth, temporal jitter and a reflection clip plane.

## Cheaper particle transforms

The compact effect queue uses affine model-view multiplication and skips
zero terms in the native perspective projection. Camera-relative translation
still subtracts the eye before rotation in double precision. Temporal jitter
and reverse depth use the existing projection coefficients. Other projection
layouts use general multiplication.

Each EFT particle stores the two coefficients of its initial tilt at birth.
The renderer composes the animated spin with that tilt in the authored order
for meshes and billboards. This also preserves the falling meteor's axis.

In interleaved 240-frame trials at 1280×720 with effects enabled, the
whole loop measured 7.833 → 7.193 ms for 300 local PvP bots (three pairs)
and 11.032 → 10.178 ms for 600 bots (four pairs). The 600-bot projection-only
variant measured 10.251 ms. The draws remained near 630 and 867 per frame.
The measurements use a hidden Linux window on a shared desktop with an
RTX 3050 and Ryzen 7 5700G and exclude display presentation.

## Map geometry, terrain streaming and reflections

This section records measurements from the earlier OpenGL 4.5 implementation.

Static map geometry stays in a bounded GPU cache with its placement
transforms. On drivers with bindless textures and shader draw parameters,
each camera uploads the visible placement IDs, materials and indirect
commands. The renderer preserves native draw order and groups compatible
commands. Drivers missing these extensions retain ordinary and instanced
draws. Visibility workers test cached dungeon bounds and field placements.
Animated map models retain their original animation and draw paths.

Terrain workers prepare fixed four-by-four blocks. A block remains resident
while any of its cells is needed, and the render thread submits the visible
ranges. Terrain overlays keep the original framebuffer blending and use one
indirect submission per block when supported. Masks whose authored alpha
levels all fall below the original threshold can be skipped after the base
layer. Water reflection rendering uses a conservative viewport region padded
for normal-map displacement and filtering. A receiver near the camera or
uncertain coverage uses the full reflection target.

Three 420-frame runs per case at 1280×720, with fixed cameras on the RTX 3050
and Ryzen 7 5700G shared Linux desktop. CPU times are median submission times
including driver waits. GPU figures are mean timestamp intervals.

| Fixture | CPU ms before → after | GPU ms before → after | GL draws/frame before → after |
|---|---:|---:|---:|
| Dungeon map 15 | 4.580 → 1.840 | 4.658 → 1.885 | 1,501 → 418 |
| Map 1 coast with reflections | 4.738 → 2.450 | 4.788 → 2.457 | 816 → 198 |
| Map 1 coast with reflections disabled | 2.884 → 1.383 | 2.907 → 1.408 | 412 → 117 |
| Map 1 field | 0.605 → 0.541 | 0.736 → 0.690 | 165 → 71 |

Renderer-owned GPU memory rose by 5–9 MiB in these scenes. Real map draw
comparisons test dungeon alpha and lightmaps, field terrain and placements,
and the final water composite with full and cropped reflections. The packed
field path differed by up to two channels per captured frame, each by one
8-bit level. Asynchronous route tests cover movement and terrain residency.

## Native Vulkan and large-PvP audit

On a Ryzen 7 5700G with an RTX 3050, the following benchmarks isolate work that
repeats with each visible actor or recipient. Values are medians of three runs.

| Operation | Before | After |
| --- | ---: | ---: |
| Record 200 cloak poses | 554 ms | 0.067 ms |
| Transform 200 world packet payloads of 40 bytes | 1.95 ms | 0.0098 ms |
| Allocations for those 200 packet payloads | 400 | 200 |

Cloaks and their emblems now use the existing frame geometry stream. It retains
each pose until submission and avoids creating a GPU buffer and waiting for
an upload per actor. The benchmark excludes cloth physics, presentation and
the rest of the scene. Run it with
`GX_VULKAN_TEST=1 go test -tags 'vulkan integration' ./internal/render -run '^$' -bench BenchmarkVulkanCloakSubmission -benchmem`.

An offline 1280×720 replay placed 200 cloaked characters in the same view
and rendered 24 measured frames after warmup. Median update and recording
time went from 524.6 ms to 4.85 ms. With synchronous offscreen rendering
included, median frame time fell from 532.0 ms to 12.7 ms, with p95 falling
from 556.5 ms to 14.8 ms. Both runs recorded 254 draws on the last frame.
This replay uses original assets and a fixed camera.

The pointer hover pass copies a small depth neighborhood with the scene command
buffer and reads completed samples. Clicks retain synchronous depth validation.
Blob shadows use texture alpha and leave scene depth read-only. Translucent
foliage blends adjacent mip levels, and multipart placements keep their
back-to-front part order.

The world packet path reuses the protocol's fixed XOR prefix and writes directly
into the outgoing frame. Payloads beyond that prefix retain the original
expansion. The benchmark excludes serialization, socket writes and combat rules.
Run it with `go test ./server/internal/crypto -run '^$' -bench BenchmarkWorldFrameTransforms -benchmem`.

The audit also measured cached chat, quest-map lookup, pose preparation, map
effect range checks and shadow receiver geometry. The four lookup and geometry paths
and unchanged chat had no measured heap allocations. The Lua idle callback
still allocates 664 bytes per call in the fixture. Raid and combat tests verify
behavior. Server tick latency and presented frame percentiles under a large
connected raid still require a load test.

### Follow-up at 300 actors

The same offline fixture at 1280×720 used 300 cloaked characters and three
alternating runs per revision. Each run measured 24 frames after warmup.

| Frame measurement | Before | After |
| --- | ---: | ---: |
| Median | 16.19 ms | 15.35 ms |
| Median of run p95 values | 18.61 ms | 17.59 ms |
| Draw calls on the last frame | 354 | 354 |

Transient cloak draws reuse immutable index data across poses. They retain their
own vertex positions and draw order. A separate experiment combined cloaks on
the CPU and cut the count to 55–69 draws. It was dropped after its frame
times failed to improve consistently.

World visibility checks now find character IDs in the existing map buckets.
In the 300-lookup benchmark the change removed 2,100 allocations and about
2.8 MB of temporary memory per iteration. Combat broadcasts and bot updates
also share encoded frames across eligible recipients. Eligibility and party
position redaction are evaluated for each recipient.

Two local combat sessions at 1280×720 used a disposable server running
`/bots 300`. Each run sampled 120 frames after warmup. Bot gear and combat
varied between runs. Grouping opaque skinned draws by culling mode reduced
draw calls without adding CPU-side mesh assembly.

| Combat measurement | Before grouping | After grouping |
| --- | ---: | ---: |
| Median draw calls per frame | 764 | 653 |
| p95 draw calls per frame | 847 | 733 |
| Skinned draw calls in the sampled frame | 162 | 54 |
| Median frame time | 19.19 ms | 18.38 ms |
| p95 frame time | 31.64 ms | 25.86 ms |

#### Isolating cape cost

On the RTX 3050, the same fixed 300-character scene at 1280×720 was run
with three cape settings. Each setting took three alternating runs with
24 samples per run after warmup. Times are medians of the run medians.

| Cape setting | Total draws | Cape draws | Frame time | Update and draw recording |
| --- | ---: | ---: | ---: | ---: |
| Equipped and rendered | 354 | 300 | 10.56 ms | 5.09 ms |
| Equipped, cape draw skipped | 54 | 0 | 9.64 ms | 4.89 ms |
| Unequipped | 53 | 0 | 6.20 ms | 1.72 ms |

Skipping cape submission while keeping its preparation recovers 0.91 ms
per frame in this fixture. Removing the cape equipment also removes the
cloth preparation path and recovers another 3.45 ms. The submission delta
includes vertex upload and rasterization. The equipment delta includes
associated character preparation in addition to the solver. In the mixed
300-bot combat run above, the batched cloth pass recorded 84 draws in the
sampled frame.

The solver follow-up compacted the spring list, excluded links between
two fixed pins, and reused the wind force within each substep. Cape
interpolation now reuses a conservative envelope between solver updates.
In three alternating runs per revision with the same 300 equipped
actors, the frame median went from 10.78 to 10.54 ms and the median
update and draw recording time went from 5.10 to 4.87 ms. The renderer
recorded 354 draws in both revisions.

#### Vulkan cape instancing

Opaque crowd capes with the same mesh and texture share an indexed draw.
The vertex shader reads each actor's deformed positions from a frame
buffer and shares the authored UVs and indices. Blended capes and capes
with emblem decals retain their ordered rendering path.

On the 300-cape fixture at 1280×720, three alternating runs per revision
measured the following medians of run percentiles.

| Measurement | Streamed individually | Instanced |
| --- | ---: | ---: |
| Cape draws | 300 | 1 |
| Total draw calls | 354 | 55 |
| Median frame time | 14.26 ms | 13.52 ms |
| p95 frame time | 16.48 ms | 15.77 ms |

The Vulkan parity test compares streamed and instanced output pixel for
pixel with distinct deformations, transforms and materials, alpha cutouts
and a clip plane.

In one local `/bots 300` combat session, the two modes alternated within
the same fight and supplied 120 frames each after warmup. The viewport
was 1280×720. The mixed capes and their existing render pass boundaries
left less opportunity for instancing.

| Measurement | Streamed individually | Instanced |
| --- | ---: | ---: |
| Median cape draw calls in the crowd pass | 83 | 81 |
| Median total draw calls | 679 | 679 |
| p95 total draw calls | 720 | 718 |
| Median frame time | 17.94 ms | 17.98 ms |
| p95 frame time | 31.34 ms | 27.12 ms |

#### Multi-draw for mixed capes

The Vulkan crowd path queues opaque capes across one camera pass and
uses an indirect submission for up to 16 mesh and texture groups on
devices that support map batches. Each subdraw retains its geometry,
texture and per-instance position offsets. Ordinary instancing is used
when the device lacks the required features or geometry cannot be packed.
Emblems and blended actors retain their ordered draws.

In a single interleaved `/bots 300` run at 1280×720, each mode recorded
120 frames with the same cloth solver and camera. Counters below count
Vulkan submission calls. The GPU still executes the individual subdraws.

| Measurement | Individual groups | Multi-draw |
| --- | ---: | ---: |
| Median cape calls in the crowd pass | 82 | 6 |
| Median scene calls | 665 | 589 |
| p95 scene calls | 708 | 634 |
| Median frame time | 18.00 ms | 17.81 ms |
| p95 frame time | 29.88 ms | 29.86 ms |

The parallel cloth preparation also uses fewer solver rows and refreshes
over-budget reduced capes at 15 Hz, down from 20 Hz. It interpolates the
full authored mesh between updates. The nearest full-detail capes keep
their cadence. The fixed 300-cape scene measured 13.88 to 13.79 ms
median and 5.52 to 5.41 ms of update and draw recording. In that scene
all capes already shared one draw.

#### Draw-call attribution with all graphics effects enabled

Two local sessions on map 1 at 1920×1006 used fixed elevated cameras 90°
apart, a disposable server, and 100 measured frames per state. Before
spawning 300 bots, a second measurement removed scene entities to isolate
the environment. The base UI and local character remained visible in
that measurement. The map-only count below excludes those two items.
Water reflections were outside both views. Counts use the game's HUD
convention, which counts an indirect submission once and excludes
Vulkan's internal post-processing passes.

| HUD draw calls | Camera A | Camera B |
| --- | ---: | ---: |
| Environment only | 46 | 99 |
| Gameplay frame without bots (median) | 110 | 189 |
| Gameplay with 300 bots (median) | 792 | 866 |
| Gameplay with 300 bots (p95) | 848 | 948 |

Camera B's mean of 880.97 calls in combat breaks down as follows. Environment
and NPC counts matched its measurement before adding the bots.

| Source | Mean calls per frame |
| --- | ---: |
| Resolved skill effects, including projectiles and impacts | 213.22 |
| Weapons and shields | 169.34 |
| Other actors' shadows | 155.00 |
| Bot skin batches | 123.00 |
| Map environment | 99.00 |
| NPCs | 45.00 |
| UI | 40.00 |
| Bot capes | 16.00 |
| Skill casting effects | 7.41 |
| Weapon enchant effects | 7.00 |
| Local character | 6.00 |

The environment's 99 calls include 16 terrain, 35 other opaque map geometry,
31 translucent animated objects, 14 map effects and 3 sky calls. The other
actor shadow counter includes silhouette captures and their projection.
Blob shadows are already streamed together as one draw when present.

#### Combat effect batching and camera culling

Vulkan merges consecutive effects that share geometry, material and
blend state. Other effects keep their original submission order. Effect
workers reject particles whose conservative bounds are outside the
camera, including the authored keyframe interpolation and extrapolation.
Projectile model batching was tested separately and dropped after the
measured call count stayed flat.

The modes alternated in a single 300-bot session on map 1 at 1920×1006
with the same camera as camera B above. Each mode measured 120 frames.

| Source | Before (mean calls) | After (mean calls) |
| --- | ---: | ---: |
| Resolved skills, projectiles and impacts | 224.4 | 222.2 |
| Weapons and shields | 168.4 | 168.3 |
| Other actors' shadows | 155.8 | 155.8 |
| Bot skin batches | 123.4 | 123.4 |
| Map environment | 99.0 | 94.0 |
| NPCs | 45.0 | 45.0 |
| UI | 40.0 | 40.0 |
| Bot capes | 16.0 | 16.0 |
| Skill casting effects | 7.0 | 6.6 |
| Weapon enchant effects | 6.0 | 3.0 |
| Local character | 6.0 | 6.0 |
| Total | 891.0 | 880.3 |

Scene call medians were 884 and 875, with p95 values of 945 and 927.
Median frame time changed from 32.39 to 32.12 ms, and p95 changed
from 34.83 to 35.11 ms. The effect pass still has frequent blend
state or geometry transitions. The map-only count was 99 before
and 94 after, with 189 and 184 calls for the gameplay frame without bots.

#### Headroom for batching animated combat effects

A diagnostic run alternated 200 rendered frames and 200 frames with only
the resolved EFT draw commands suppressed. Both modes recorded the same
scene and ran the effects simulation, preparation and resource uploads.
Physical projectile models remained visible. The camera, map, RTX 3050
and resolution (1920×1006) matched the previous 300-bot combat fixture.

| GPU frame timestamp | Full scene | Resolved EFT draws suppressed |
| --- | ---: | ---: |
| Median | 17.73 ms | 15.88 ms |
| p95 | 18.35 ms | 16.87 ms |

While recording the full scene, the resolved effects pass averaged
185.3 Vulkan calls and 322.9 indexed draw or subdraw commands. It
included 66.0 animated submissions and no streamed-geometry submissions.
Physical projectiles made another 18.9 calls outside that pass.

Preserving command order and splitting only at blend or raster state
changes left an average of 85.4 runs. Limiting each indirect submission
to 16 subdraws gives an estimated 90.2 calls if one pipeline and shared
keyframe storage can handle both static and animated effect geometry.
That is potential savings of about 95 API calls per frame, or 11% of
the 862.5 total calls in this capture. The GPU timestamp difference
measures the cost of removing the draws entirely. Indirect batching
continues to render the same geometry and fragments.

#### Mixed static and animated EFT submissions

The implemented path places authored animation keys in a shared Vulkan
buffer and submits static and animated effects together within ordered
blend-state runs. A draw outside a batch and devices without suitable
indirect or texture indexing support use direct draws. Packed geometry
and keys have bounded allocations and fall back to the ordered direct
path if the cache cannot hold them.

The previous and new implementations alternated over 200 frames each in
the same 300-bot fight, on map 1 at 1920×1006.

| Measurement | Previous | Mixed indirect |
| --- | ---: | ---: |
| Mean resolved EFT calls, excluding physical projectiles | 191.2 | 83.6 |
| Mean physical projectile calls | 20.8 | 20.7 |
| Mean total scene and UI calls | 867.6 | 756.6 |
| Mean resolved EFT draws and indirect subdraws | 317.0 | 316.3 |
| Median GPU time | 17.80 ms | 17.79 ms |
| Median offscreen frame time | 33.03 ms | 32.66 ms |
| p95 offscreen frame time | 40.07 ms | 41.76 ms |

The ordered blending fixture verifies that a mixed indirect batch
matches direct submissions pixel for pixel, including distinct keyframe
tables, a growing key buffer and a change of blend state.

#### Opaque weapons and shields

The Vulkan crowd pass uses ordered multi-draw for up to 16 equipment groups
per submission. Each subdraw retains its texture and original alpha-test
threshold. It also retains Gouraud lighting, fog, depth writes, clipping
and clockwise front-face culling. Blended attachments continue through
their existing ordered path.

The two modes alternated for 200 measured frames each in one map 1
fight with 300 bots at 1920×1006.

| Measurement | Individual groups | Multi-draw |
| --- | ---: | ---: |
| Mean weapon and shield calls | 163.38 | 11.00 |
| Mean total scene and UI calls | 749.16 | 596.63 |
| Median GPU time | 8.13 ms | 8.11 ms |
| Median offscreen frame time | 20.17 ms | 19.84 ms |
| p95 offscreen frame time | 24.50 ms | 24.06 ms |

The pixel parity fixture covers distinct meshes, textures and alpha-test
thresholds. The savings are primarily in API submissions.

#### Detailed actor shadows

Detailed remote silhouettes now batch consecutive compatible skin parts
inside each original capture. The path preserves alpha-tested textures,
skin poses, face culling, capture placement and independent projection.
The local character's dedicated shadow and the remote blob draw retain
their prior paths.

In one interleaved map 1 fight with 300 bots at 1920×1006, each mode
sampled 200 frames.

| Measurement | Individual skin parts | Batched skin parts |
| --- | ---: | ---: |
| Mean silhouette capture calls | 138.87 | 64.87 |
| Mean silhouette projection calls | 15.00 | 15.00 |
| Mean other-actor shadow calls | 154.87 | 80.87 |
| Mean total frame calls | 594.86 | 520.58 |
| Median GPU time | 17.99 ms | 17.89 ms |
| Median offscreen frame time | 32.59 ms | 32.74 ms |
| p95 offscreen frame time | 38.72 ms | 41.13 ms |

#### Sixteen texture slots for skinned bodies

Vulkan skin batches use all 16 texture slots. The per-group alpha
threshold remains a float, and a bit in the per-instance material index
selects full ambient lighting for unlit parts. Ordinary parts still
use the actor's ambient value. Batch order and face culling are unchanged.

With the detailed shadow optimization active, modes alternated for
200 frames each in a new 300-bot fight on map 1 at 1920×1006.

| Measurement | 8 slots | 16 slots |
| --- | ---: | ---: |
| Mean body calls | 120.99 | 60.98 |
| Mean total frame calls | 525.97 | 466.09 |
| Median GPU time | 13.64 ms | 13.58 ms |
| Median offscreen frame time | 27.85 ms | 27.82 ms |
| p95 offscreen frame time | 33.35 ms | 33.84 ms |

The 16-slot fixture matches direct submissions pixel for pixel and
exercises lit and unlit parts, distinct textures and per-part cutoffs.

#### UI texture batching

The Vulkan sprite stream can use up to eight color textures in an
ordered draw while keeping the original blending, clipping and depth
state. Portrait masks and inserted 3D viewports retain their required
batch boundaries. The shader selects from constant sampler indices,
so it needs no nonuniform texture-indexing feature.

On map 1 at 1920×1006, the same renderer alternated between individual
texture submissions and batching. Each mode recorded 120 frames per
scenario. Both modes used the same sprite shader.

| Mean calls per frame | Individual textures | Batched textures |
| --- | ---: | ---: |
| UI without bots | 38 | 6 |
| UI with 300 bots | 40 | 7 |
| Total without bots | 184 | 152 |
| Total with 300 bots | 461.08 | 428.08 |

In combat, median offscreen frame time was 30.92 ms and 31.09 ms,
respectively. The p95 was 37.81 ms and 39.31 ms. This capture shows fewer
API calls without a clear improvement in total frame time.

#### NPCs in ordinary exploration

Visible NPC models reuse the ordered skin batches for groups of two or
more, including small groups in towns. Quest indicators are submitted
after NPC depth writes and use the ordered effect path.

An isolated server with its normal map 1 NPCs and no bots measured
120 interleaved frames per mode and camera at 1920×1006.

| Measurement | Individual NPCs | Batched NPCs |
| --- | ---: | ---: |
| Camera A, NPC calls | 19 | 2 |
| Camera A, total calls | 75 | 58 |
| Camera B, NPC calls | 45 | 3 |
| Camera B, total calls | 152 | 110 |
| Camera B, median offscreen frame time | 4.42 ms | 4.37 ms |

Camera A stayed near 3.01 ms. Both views reduced API calls substantially
with little change in total frame time.
The isolated NPC render in Camera B matched the original path pixel for
pixel at the same camera and animation state.

#### GPU cost by combat effect category

At 1920×1006, the map 1 fight with 300 bots alternated 100 frames per
mode. Effects were still prepared in every mode. The audit split
resolved effect submissions by category, so its counts can differ
from the normal combined pass. Physical projectile models were left on.

| Resolved EFT GPU experiment | Median frame | p95 frame |
| --- | ---: | ---: |
| All visual effects | 8.011 ms | 9.102 ms |
| Area and release effects omitted | 7.897 ms | 8.883 ms |
| Visual projectiles omitted | 7.985 ms | 9.061 ms |
| Impacts omitted | 7.844 ms | 8.516 ms |
| All resolved EFT draws omitted | 7.728 ms | 8.321 ms |

The omissions do not change the simulated fight and the deltas are
not additive. Impacts were the largest measured category in this run,
at approximately 40 recorded calls per frame. The available GPU saving
varied substantially from the earlier headroom audit.

The production effect preparation skips particles whose quantized alpha
is zero only when the authored blend equation makes them invisible.
The diagnostic reported about 224 such particles per frame. Keeping
them increased the audit's mean resolved calls from 70.5 to 74.6 and
changed median GPU time from 8.011 to 8.035 ms.

#### GPU cost of detailed remote shadows

A separate 300-bot fight used 100 interleaved frames per mode in the
same camera. This timestamp starts before child captures, so the shadow
table measures more of the GPU frame than the effect-category table.
The test still prepared all 15 silhouettes, queued their projections
and rendered the shared blob draw.

| Detailed remote shadow GPU experiment | Median frame | p95 frame |
| --- | ---: | ---: |
| Captures and projections | 17.987 ms | 18.613 ms |
| Captures only | 17.856 ms | 18.735 ms |
| Neither capture nor projection submitted | 16.076 ms | 16.496 ms |

The full detailed shadow pass accounted for a median GPU difference of
1.91 ms in this run. Suppressing captures on top of already suppressed
projections accounted for 1.78 ms.

#### Terrain, water and reflection cost

The map 1 fixture at 1920×1006 sampled 90 frames per camera setting
after the terrain stream became ready. All render passes, including
reflection texture captures, were within the GPU timestamp.

| View | Main terrain calls | Mean reflection calls | Captures per 90 frames | Median GPU | Median frame |
| --- | ---: | ---: | ---: | ---: | ---: |
| Inland | 8 | 0 | 0 | 2.51 ms | 3.92 ms |
| Coast, basic water | 12 | 0 | 0 | 3.25 ms | 5.75 ms |
| Coast, reflections and fixed camera | 12 | 47.5 | 45 | 3.69 ms | 7.45 ms |
| Coast, reflections and moving camera | 12 | 97.8 | 90 | 5.30 ms | 9.13 ms |

The coastal reflection's terrain contributes 12 calls per new capture.
The rest comes from other reflected scene draws. The moving-camera
sample changed the target slightly each frame at the same coastal position.

Wet cells are now rejected in row groups where possible. The exact water
visibility and reflection region are also cached until the camera or
resident terrain changes. For a fixed coastal view, the coverage query
measured 5.58 µs with the previous flat scan, 5.16 µs with row rejection
and 0.03 µs on cache hits. The reflection pass timing above is a separate
measurement and does not represent a frame-time gain from this cache.

#### Map asset batches with shared texture slots

Vulkan's ordered map batch reuses a sampler slot when multiple subdraws
sample the same texture. It retains per-command alpha cutoffs and lighting
without a pipeline change. Blend and face-culling boundaries still split
batches, and translucent objects retain their back-to-front command order.

Map 1 used 100 interleaved frames per mode, at 1920×1006 with water
reflections disabled. Terrain is reported separately from map assets.

| Mean calls per frame | Inland before | Inland after | Coast before | Coast after |
| --- | ---: | ---: | ---: | ---: |
| Opaque assets | 9 | 9 | 5 | 4 |
| Translucent assets | 5 | 1 | 20 | 2 |
| Terrain | 8 | 8 | 12 | 12 |
| Total frame | 46 | 42 | 56 | 37 |

The coastal median GPU time was 3.11 ms before and 3.12 ms afterward.
Median frame time was 5.25 and 5.23 ms. The test shows reduced submission
count with little change in total render time.

#### Field residency during camera orbits

The camera can cross a cell boundary while the field residency plan stays
anchored. The plan covers up to 16 extra world units per axis so ordinary
orbits can reuse loaded terrain and assets. Water visibility uses the same
resident margin.

An offscreen Vulkan test on map 1 at 1920×1006 measured 150 warmed frames
per case. The two rotation speeds were 5° and 18° per frame. Each pair used
the same camera path and settings.

| Camera path | Residency changes before / after | Frame p95 before / after |
| --- | ---: | ---: |
| Fixed | 0 / 0 | 4.51 / 4.54 ms |
| Moderate orbit at cell boundary | 8 / 0 | 33.05 / 10.81 ms |
| Fast orbit at cell boundary | 28 / 0 | 78.77 / 10.49 ms |
| Moderate orbit inside cell | 0 / 0 | 11.62 / 11.66 ms |

At the boundary, residency cleanup previously reached 68 ms. During the
moderate orbit inside the cell, GPU p95 ranged from 5.66 to 5.76 ms, and
terrain occlusion preparation took up to 0.65 ms at p95. The offscreen
test measures render work and residency changes independently of the
window's input and presentation timing.

### Vulkan resource lifetime audit

The client checks for unused character resources on a timer as well as on
world transitions. Terrain and sky textures shared by several worlds are
released after the last owner closes. Loading artwork lives only for its
loading screen. Menu scenes are released on entry to gameplay, and world
reflection targets, shadow targets and map effect resources are released
when their settings are turned off.

`TestVulkanClientMemoryChurn` measures live Go heap after collection,
process RSS and Vulkan device-local allocations as separate values. On
Linux with an RTX 3050 at 960×540, three waves of 300 actors and their skill
effects used 220–225 MiB of device-local memory. After the scheduled sweep,
the three samples returned to 176.6–176.8 MiB and the live heap returned
to 175.7–176.8 MiB. The same test revisited fields and a dungeon, cycled
through character selection and login, and replaced loading artwork.
Selection stayed at 147.4 MiB and login at 150.0 MiB across all three visits.
Three resize cycles returned from 184.2 MiB at 1440×900 to 147.6 MiB at
960×540. The app and frame closed with zero tracked device-local bytes.
Vulkan validation also covered native window presentation and pending
texture uploads in separate tests.

Use the loose game data directory to reproduce the churn test.

```sh
GX_MEASURE_MEMORY=1 GX_VULKAN_TEST=1 SHAIYA_DATA=/path/to/data \
  go test -tags 'integration vulkan' ./internal/app \
  -run '^TestVulkanClientMemoryChurn$' -v -count=1
```

Driver allocations, retained Go heap spans and shared caches affect process
RSS. The samples compare repeated states after warm-up. Device-local bytes
are the allocations tracked by GX and exclude driver-managed swapchain
memory.

### Crowd reflections, field streaming and combat distribution

The crowded reflection pass uses the same remote cape detail budget as the
main camera. Detailed shadow captures retain their own path. Single-character
draws compute posed occlusion bounds only when the active camera has an
occlusion mask and the available witness cannot establish visibility.

Streamed fields keep reusable vertex and index allocations. Each field owns
its pool, with a hard idle limit of 32 MiB and 1,024 buffers. Once streaming
settles, excess idle buffers retire one per frame toward 12 MiB and 384 buffers.
Closing the field closes the pool, including buffers returned later by pending
draws. Growing packed geometry keeps the old allocation until its last possible
presentation fence and avoids waiting for the whole queue during the draw.

Client samples are medians of three runs on Linux with an RTX 3050. The
300-actor test used 150 warmed frames per run, with capes, water reflections
and recurring attacks. The separate 240-frame route used native presentation
on map 1 with asynchronous streaming and advanced 3.5 world units per frame
to stress cell transitions.

| Client time | Before | After |
| --- | ---: | ---: |
| 300 actors, update and draw preparation p99 | 8.74 ms | 5.91 ms |
| 300 actors, full offscreen frame p99 | 20.41 ms | 18.52 ms |
| 300 actors, GPU p95 | 4.18 ms | 4.19 ms |
| Map 1 route, presented frame p95 | 19.57 ms | 13.69 ms |
| Map 1 route, presented frame p99 | 67.81 ms | 24.03 ms |

GX Server reuses the encoded frame for viewers that can receive the same
bytes. Each viewer still gets its own visibility and redaction checks and
outbound budget. The writer queues shared frames by reference, copies mutable input, and
uses vectored TCP writes to drain up to 16 queued buffers. The byte budget
still includes the buffers being written.

| Server benchmark | Before | After |
| --- | ---: | ---: |
| Movement to 299 viewers, time and allocations per event | 56.6 µs, 300 | 36.3 µs, 2 |
| Attack result to 300 players, time per event | 53.7 µs | 46.6 µs |
| Enqueue one 24-byte packet, time and allocations | 55.2 ns, 1 | 33.7 ns, 0 |

The fan-out benchmark uses registered players and a discard socket to isolate
server work. The queue benchmark isolates packet ownership and enqueue cost.

A loopback test also connected 300 authenticated clients to one area on a
disposable server. An incoming client receives neighboring character snapshots
in groups of up to 32 protocol frames. The writer queues each group as one
ordered write with the same byte budget. With the default output queue limits,
all 300 clients received their first attack result. Across the five-second
sample they received about 270,000 attack packets and 13.2 MB of framed
traffic in total, with zero outbound queue overflows. First attack result
latency was 115–116 ms at p99 across two runs, including simulation cadence
and transport. The instrumented run sampled 26,841 player ticks during
entry and combat, with 99.8% of the calls completing within 10 ms.

### Stable Vulkan geometry for streamed fields

Streamed fields store packed vertices and indices in fixed pages. A cell
transition keeps surviving meshes at the same offsets. A freed range becomes
available after the frames that recorded it reset. A new page adds capacity
without copying the previous pages. Packing admits at most 256 KiB per frame
and stops admitting new meshes once packing reaches 1 ms. Meshes that still
need packing use their original buffers and keep their draw order.

On Linux with an RTX 3050, native Wayland presentation, VSync off and
4× MSAA, each configuration ran four 240-frame laps per map. The camera
advanced 3.5 world units per frame before turning back. The p99 is the median
of the four laps. The worst frame is the maximum across them.

| Map | Frame p99 before → after | Worst frame before → after |
| --- | ---: | ---: |
| 1 | 8.34 → 6.92 ms | 26.40 → 16.78 ms |
| 2 | 7.08 → 6.74 ms | 23.18 → 9.30 ms |
| 18 | 4.37 → 4.61 ms | 8.27 → 8.41 ms |
| 19 | 6.87 → 6.06 ms | 11.55 → 10.99 ms |

The worst CPU draw preparation fell from 17.81 to 2.19 ms on map 1 and
from 19.77 to 3.62 ms on map 2. The remaining worst frame on map 1 spent
most of its time preparing streamed assets. With VSync enabled, the worst
frames on maps 1 and 2 fell from 27.94 to 16.40 ms and from 23.40 to
10.73 ms, respectively. Across four maps, 32 before-and-after captures
matched pixel for pixel on the first draw and after warming the cache.

### Temporary Go allocations in crowded Vulkan scenes

Each frame slot reuses its scene descriptor sets and rewrites only bindings
whose material or backing buffers changed. Characters with the same body
share parsed ALT action tables. Small effect lists run inline and skip
allocating synchronization state.

The test used 300 characters with capes, water reflections and repeated
attacks in an offscreen 1280×720 scene. The figures are the medians of
three alternating runs of 600 measured frames after 30 warm-up frames on
Linux with an RTX 3050.

| Metric | Before | After |
| --- | ---: | ---: |
| Go bytes allocated per frame | 78,369 | 46,181 |
| Go allocations per frame | 723 | 464 |
| Full-frame p95 | 13.94 ms | 14.09 ms |
| Full-frame p99 | 14.63 ms | 15.74 ms |

Allocation volume fell by 41% and allocation count by 36%. Frame times
varied between runs. The p99 ranges overlapped at 14.11–19.02 ms before
and 14.60–17.44 ms after. Each run recorded one GC cycle with less than
0.11 ms of total stop-the-world pause.

### Block allocation of Vulkan memory

Buffers and images share 16 MiB device allocations, kept in separate pools per
memory type for buffers and images. Resources above 8 MiB have an allocation of
their own, host-visible blocks stay mapped, and each pool keeps at most one
empty block. Many Windows drivers advertise a limit of 4,096 live allocations.

Linux, RTX 3050, offscreen 1920x1080 with default settings:

| Scene | Resources | Allocations before → after | Resource / reserved MiB |
| --- | ---: | ---: | ---: |
| Field, map 1 | 4,367 | 4,367 → 20 | 300 / 321 |
| Field with 200 actors | 4,812 | 4,812 → 24 | 352 / 377 |
| Dungeon, map 15 | 2,612 | 2,612 → 17 | 247 / 273 |

GPU and CPU frame times matched the previous allocator within run-to-run noise.
Offscreen captures of login, character selection, field, inventory and graphics
options matched byte for byte. Three round trips between maps 1 and 15 returned
to the same allocation counts. This was not measured on Windows.

### Vulkan geometry in device memory

On discrete adapters, meshes and streamed map pages live in device memory. The
CPU writes them into staging chunks that the next submission copies before any
draw. Meshes rewritten at run time stay in host memory, and a CPU copy of each
device-local mesh feeds map packing. Integrated adapters keep host memory.
`GX_VK_HOST_GEOMETRY=1` restores host memory for comparison.

Linux, RTX 3050, offscreen 1920x1080, medians of six alternating rounds:

| Scene | GPU p50 host → device | Serial submit and wait p50 | Extra VRAM |
| --- | ---: | ---: | ---: |
| Field, map 1 | 1.04 → 0.97 ms | 1.34 → 1.26 ms | 30 MiB |
| Field with 200 actors | 2.12 → 1.73 ms | 2.66 → 2.23 ms | 63 MiB |
| Dungeon, map 15 | 2.37 → 1.60 ms | 3.32 → 2.52 ms | 9 MiB |

Paced walks on maps 1, 2, 18 and 19 with background asset loading, as in a
connected client, had no frame above 16.7 ms in two rounds with either memory
placement; worst frames were 7 to 16 ms. Walks without background loading, used
only by offline tools, stall for 40 to 50 ms while terrain mipmaps are built.
Offscreen captures matched byte for byte. Windows was not measured.

