# Building, testing and packaging GX

Commands that use maintenance scripts refer to the [archived maintenance checkout](https://github.com/Spelunkern/Shaiya-GX/tree/c09edbcca1898f3d5865b7feaf56eeca0e16bee4).
Run commands from the repository root unless noted. Client and server share the root `go.mod` / `go.sum`; `server/` has no separate Go module or Git repository. Go 1.27.4 is the tested toolchain. Confirm the version with `go version` and use the toolchain for your target architecture.

## Linux

Install Go, GCC, pkg-config, Vulkan, X11, Wayland and ALSA development libraries. For Debian/Ubuntu:

```sh
sudo apt-get install build-essential pkg-config libvulkan-dev libegl-dev mesa-vulkan-drivers xorg-dev libwayland-dev libxkbcommon-dev libasound2-dev
./tools/build.sh
```

The script runs vet and unit tests. It produces `build/client/Shaiya GX`, the client
utilities in `build/` and the three GX Server programs in `server/build/`.
Use `./tools/build.sh --client` to build only the game. The Linux build uses
the GLFW `vulkan` build tag. Set `GX_CLIENT_OUTPUT` to choose a destination.

## Windows (native)

Install Go 1.27.4 amd64 and MSYS2 UCRT64. Install `mingw-w64-ucrt-x86_64-gcc`
in the UCRT64 shell, then put Go and the UCRT64 `bin` directory on your
PowerShell PATH.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File tools/build.ps1
```

The script builds `build/client/Shaiya GX.exe`, the client utilities in
`build/` and GX Server in `server/build/`.

## Graphics and runtime requirements

The game client prioritizes native Vulkan 1.3 on Linux and Windows. An
OpenGL 3.3 Core driver can run the compatibility renderer. The client embeds its SPIR-V
shaders. Regenerate them after shader changes with
`go generate ./internal/render/shaders` and `glslc` on PATH.

The Windows executable also supports Direct3D 11. Select it in the
graphics settings and restart the client, or set it for one launch with
`& '.\build\client\Shaiya GX.exe' -renderer dx11`. Automatic selection
continues to prefer Vulkan, with OpenGL as its compatibility fallback.

To try the Windows executable under Wine with an existing loose data directory,
run:

```sh
wine './build/client/Shaiya GX.exe' -renderer dx11 -data 'Z:/path/to/data'
```

Run `'./build/client/Shaiya GX' -vk-check` on Linux or
`& '.\build\client\Shaiya GX.exe' -vk-check` in PowerShell to verify device
startup and sprite rendering without game artwork. Add `-vk-validation`
when the Khronos validation layer is installed. Older `API` and
`GRAPHICS_API` entries are ignored when loading `CONFIG.INI` and omitted
when saving it.

GX Server's terminal console, login and world services are built with CGO=0.
Run `build/gx_console[.exe]` and enter `start server` or `shutdown server`.
Closing the console leaves services running.

## Local verification

Run from the repository root:

```sh
go vet -tags vulkan ./...
go test -tags vulkan ./...
go test -tags integration ./server/... -count=1
```

The Linux and Windows build scripts also run unit tests. Packaging, font
preparation and additional verification tools are maintained locally.

## External font package

The client loads fonts from `data/fonts/`. Published client packages include
the fonts, coverage manifest and licenses. For a source-built client, extract
the [versioned font archive](https://github.com/Spelunkern/Shaiya-GX/releases/tag/gx-fonts-v1)
into your client's `data/fonts/` directory.

## Local assets and graphics checks

When reporting a client problem, include `logs/client.log`. The header records
the build, OS, CPU and physical RAM. The log records the API after successful
graphics initialization. Run with `-verbose` for detailed startup diagnostics.

Place the converted loose `data/` directory beside the Shaiya GX executable, or set `SHAIYA_DATA` / `-data` to that directory. The game no longer reads SAH/SAF. See [data formats and conversion](data-formats.md). The client loads external fonts from `data/fonts/`. Official client packages include the pinned external pack with its coverage manifest and licenses.

```sh
GX_VULKAN_TEST=1 SHAIYA_DATA=/path/to/ShaiyaGX/data \
  go test -tags 'vulkan integration' ./internal/app \
  -run 'TestVulkanLoginFormPixelParity|TestUnderwaterViewTransitionsVulkan|TestDungeonClickMoveSelectsFloorVulkan' -count=1 -v
```

The internal N2 probe exercises end-to-end client/server behavior on Linux with a disposable SQLite database and isolated ports. Public integration tests live in `internal/app` and `server/`.

## Package a portable server

```sh
python3 server/tools/package.py --output out/portable
```

This requires Go and Python 3; the server needs no C compiler or GUI libraries. It emits `gx-server-linux-amd64.tar.gz`, `gx-server-windows-amd64.tar.gz` and `SHA256SUMS.txt`. Every package includes the terminal console, login/world, seed, server data, license notices and optional account/backup tools. The packager validates seed hashes, table counts and integrity before shipping and starts the native target in a disposable relocated directory.

Rebuilding does not take a new snapshot from a personal runtime. Refresh deliberately using [server storage instructions](../server/docs/sqlite.md), then build. Release binaries are attached to the GX repository's releases rather than committed into source history.

## Prepare a private client folder (Linux)

`python3 tools/package.py --source /path/to/converted/data --output /path/to/play-folder` builds a private client with the executable and adjacent `data/` directory. It installs the versioned external fonts into `data/fonts/`; no launcher or development tools are needed. `--update` updates the client and preserves the installed game data and refreshes the external font resources. Start GX Server separately, then run the client directly. Windows uses the same converted data directory and its own `Shaiya GX.exe`; the Linux binary does not run on Windows. Keep source documentation/licenses in the repository and game archives out of Git.

## External typography and UTF-8

The bundled regular face is unmodified Wine Tahoma in `data/fonts/ui.ttf`, with 217 lazy
Noto Unicode/colour-emoji fallback faces indexed by `fonts.json`. The complete
redistributable pack is pinned by [`tools/font_pack.lock.json`](https://github.com/Spelunkern/Shaiya-GX/blob/c09edbcca1898f3d5865b7feaf56eeca0e16bee4/tools/font_pack.lock.json) and included in both
native client release archives. Preserve its LGPL/OFL license notices and per-font
copyrights. No game fonts are embedded and no OS font installation is required.
The primary UI font is the bundled Tahoma (`data/fonts/ui.ttf`); a local `arial.ttf`
is no longer preferred. `SHAIYA_FONT` and `SHAIYA_FONT_BOLD` override the font paths. `python3 tools/font_pack.py`
verifies the pack inventory and hashes; [`tools/prepare_fonts.py`](https://github.com/Spelunkern/Shaiya-GX/blob/c09edbcca1898f3d5865b7feaf56eeca0e16bee4/tools/prepare_fonts.py) is an optional
maintainer import step requiring fontTools, not a runtime/build dependency.

The gx-v0.1.4 client/server changes use UTF-8, retaining legacy ANSI decoding
for older resources. Update both GX endpoints together. Original packet sizes
remain fixed: character creation names have 18 bytes, UI account names 18 bytes,
the legacy short-password field 16 bytes and chat payloads at most 127 bytes.
The coordinated GX authentication extension supports passwords up to 128 UTF-8
bytes; account administration and both endpoints must be updated together.
These are byte budgets,
not character counts. Truncation and backspace preserve whole grapheme clusters.
SQLite stores the resulting text without an encoding migration.

The current Drive bundle includes gx-v0.1.26 client/server binaries and complete
client data. For later binary-only updates, update both endpoints from the
matching GitHub release. Tagged releases use the reviewed
notes in `docs/releases/<tag>.md`. Local work does not trigger publication automatically.

## Application icon

For a local installation, extract an optional icon from your own EP5
`Game.exe`. Put the generated PNG sizes in `data/icon/` for the Windows and
X11 window. Wayland uses the icon configured in the `shaiya-gx` desktop entry.
For a private Windows build, the extraction tool can also generate an executable
icon resource. Keep the extracted artwork and resource local.

```sh
go run ./cmd/gameicon -exe /path/to/Game.exe -data /path/to/Client/data/icon
go run ./cmd/gameicon -ico /path/to/Client/data/icon/Game.ico -syso cmd/shaiya/rsrc_windows_amd64.syso
```
