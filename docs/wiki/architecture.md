# Architecture

Shaiya GX contains the Go client and its integrated GX Server (formerly Rapture), speaking the EP5.4 wire protocol. The implementation is independent; assets are read from the adjacent loose data directory at runtime.

## Modules

| Directory | Responsibility |
|---|---|
| `cmd/shaiya` | Graphical client and offscreen capture entry point |
| `cmd/shaiyacli` | Headless diagnostic client |
| `cmd/assets` | Read-only archive inspection |
| `internal/netx` | Transport, framing and cryptography |
| `internal/proto` | Explicit packet readers and writers |
| `internal/session` | Login, world connection and session transitions |
| `internal/game` | Authoritative state received from the server; no GL dependency |
| `internal/data` | Archive, image, model, animation, world and SData readers |
| `internal/scene` | Asset caches, actors, map streaming and scene presentation |
| `internal/render/vulkan` | Vulkan 1.3 device, GPU resources, pass recording and presentation |
| `internal/render/dx11` | Direct3D 11 device and presentation for Windows |
| `internal/render` | Scene and UI rendering, shaders and OpenGL reference tests |
| `internal/ui` | Original interface geometry, widgets and interaction |
| `internal/app` | Input routing and integration between state and presentation |
| `internal/audio` | Ogg Vorbis decoding, playback and channel mixing |

One thread owns application state and the graphics device. Network goroutines deliver decoded packets to that thread. The server decides game rules, inventory changes, combat results and persistence. The client predicts movement and presents animations; it does not invent successful outcomes.

World rendering uses reverse depth. Character previews use conventional depth and restore the surrounding render state. UI capture, portrait composition, world effects and map overlays have separate rendering responsibilities.

Crowd skinning reuses bone palettes across the reflected and main camera
passes within a frame. Each view keeps its own culling and camera transforms.
Monsters at the same phase of the same loop can share a skeleton evaluation
while retaining independent animation state.

Assets load from the configured local data directory and are cached. `internal/data/archive` retains its legacy name and SAH/SAF reader for import tooling, while game startup explicitly uses its loose-directory reader. Lookup remains case-insensitive on both Linux and Windows. Interface resources are lossless PNG; Vorbis is decoded in Go to the audio mixer format. Terrain and repeated objects are batched and culled. UI layout persists normalized window centers while preserving native artwork dimensions.

## Reference policy

Original EP5 behavior and recovered constants define appearance and protocol. Phoenix supplies useful interface and interaction references, while its unrelated server rules are not imported. Comments cite native addresses or reference modules where available. A working panel does not imply complete parity with every original state.

## Integrated server

The root Go module owns `server/cmd`, `server/internal`, `server/data` and server tools. This is a direct source integration, not a submodule, external repository or remote module dependency. Server `internal` boundaries remain private to the server subtree.

`gx_login` handles authentication/session handoff; `gx_world` owns maps, entities, combat and persistence. `gx_console` provides terminal process control. Build outputs are under `server/build`; runtime, data and logs stay relative to that server installation. Compatibility environment names and database filenames are preserved. The advertised name is GX Server.

SQLite is the primary production database, using embedded storage without a separate database service. Storage remains behind `server/internal/db`. The included seed deliberately contains the author's shared test accounts and gameplay state; a mutable copy is created only when absent. Portables attach to GX releases. See [server operations](server.md) and [storage](../server/docs/sqlite.md).

## Detailed server reference

The server now has explicit realm/map/session ownership, one cancellable serial
background scheduler, bounded network/gameplay queues, guarded atomic economy,
checksummed SQLite migrations, versioned credentials, remote TLS and authenticated
local diagnostics/shutdown. Read [server architecture](server-architecture.md),
[all package contracts](server-packages.md), [storage](server-storage.md) and
[all opcodes](server-opcodes.md) for implementation-level documentation.
