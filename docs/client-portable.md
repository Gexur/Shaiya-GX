# Shaiya GX portable client and server

## [Download the complete portable — Client + Server + Data](https://drive.google.com/file/d/10ZgxV9vWPsF_ycMKqsgvjCD7K5m0o6q4/view?usp=sharing)

**gx-v0.1.27 for Windows and Linux.** This
Google Drive package includes the clients, GX Server, GX Studio, client game
data, fonts and the development database.
**Everything is included; no separate data download is needed.**
Extract the entire package into a writable folder:

```text
Shaiya GX Portable/
  Client/
    Shaiya GX                        Linux
    Shaiya GX.exe                    Windows
    data/                            shared by every client
  Server/
    build/                           Linux and Windows
    data/
    Start GX Server.sh / .bat
  GX Studio/
  Start GX Studio.sh / .bat
```

Start the server with `Server/Start GX Server.bat` on Windows,
or `Server/Start GX Server.sh` on Linux,
then enter `start server` in the console. Open the client for your system in `Client/`.
Keep `Client/data/` beside the clients.

**Latest binary update: [GitHub Releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest).**
The Drive portable includes [GX Studio](https://github.com/Spelunkern/GX-Studio/releases) in `GX Studio/`.

Client packages now include `data/Vehicle/bones.ini` alongside fonts; merge both.
Starting with gx-v0.1.25, GX Server packages omit the former movement and
dungeon geometry catalogs. Player collision and floor detection run in the
client. Server packages still include the distributable SVMAP files, the
development seed and the offline mount-definition migration tool.

The [GitHub combined binary portable](https://github.com/Spelunkern/Shaiya-GX/releases/latest/download/gx-portable-linux-windows.tar.gz)
has the same `Client/` and `Server/` layout, with fonts, server maps and the development seed.
Supply loose client data matching the binary release. Original client
resources are not included in the source repository or GitHub binary archives.

[GitHub releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest) provide updated packages with external fonts for Linux and Windows, with `SHA256SUMS.txt`. To update, close the client, extract the appropriate package and replace that OS's executable. Merge the included `data/fonts/` into your existing `data/`. Retain the accompanying notices and licenses. The GitHub client packages include fonts, authored mount bindings and licenses, but no original game artwork/audio/maps or server database; GX Server is already included in the complete Drive package.

Both executables can share the same folder and `data/` directory. Keep the included licenses and notices when redistributing. Start GX Server separately, then open the executable for your OS. The client defaults to login address 127.0.0.1:31000; use `-login IP:PORT` and `-world-port PORT` for another server. Fonts are external resources in `data/fonts/`, including lazy Unicode and colour-emoji fallbacks. Preserve that directory and its license files with the data pack. Vorbis decoding is built in. No launcher, Go installation or media tools are needed.

The published gx-v0.1.27 client requires a Vulkan 1.3-capable GPU and driver.
Client builds with the compatibility renderer try Vulkan 1.3 first and switch
to OpenGL 3.3 Core if Vulkan fails to start. The graphics settings offer
**Auto**, **Vulkan 1.3** and **OpenGL 3.3**. Save and restart to apply a change.
To choose before launching, set `RENDERER=AUTO`, `RENDERER=VULKAN` or
`RENDERER=OPENGL` under `[GX]` in the adjacent `CONFIG.INI`.
Explicit modes use the selected API. `-renderer auto|vulkan|opengl` overrides
the INI for one launch. The active API appears below the metrics.
The executable includes its shaders. Linux also needs ALSA and X11/Wayland runtime libraries. The published Linux build targets Ubuntu 24.04 (glibc 2.39); a local build may have different requirements. If extraction loses execute permissions, run `chmod +x 'Shaiya GX'`.

The executable discovers adjacent data independently of the working directory. For development, `-data PATH` or `SHAIYA_DATA` overrides it. Compatible data uses PNG interface images and cursors, Ogg Vorbis audio, and an EP5 `Character/Skill.SData`. Legacy SAH/SAF archives do not load directly.

Source, build instructions and third-party font sources: https://github.com/Spelunkern/Shaiya-GX

## Updating existing client data

Update GX Server and the client together and preserve the existing server runtime database.
See the [gx-v0.1.24 upgrade guide](releases/gx-v0.1.24-upgrade.md).

To update an older installation with the GitHub binaries, close the client and
run the following commands from a source checkout. Set `ORIGINAL_CLIENT` to the
original archive directory and `SHAIYA_DATA` to your active loose-data directory.

```sh
go run ./cmd/assets -data "$ORIGINAL_CLIENT" png cl.tga "$SHAIYA_DATA/interface/cl.png"
go run ./cmd/skillpatch -spear-wind-spin-only -input "$SHAIYA_DATA/Character/Skill.SData" -output "$SHAIYA_DATA/Character/Skill.v18.SData"
```

Back up `Character/Skill.SData`, then replace it with the generated
`Skill.v18.SData` under the original filename. The light uses `interface/cl.png`
and the skill catalog enables spears for Enhance Wind Spin.

## Optional maintainer packaging

The complete Drive download above needs no assembly. Maintainers who want a
binary-only folder from GitHub release archives can run:

```sh
python3 tools/package_bundle.py --archives /path/to/archives --without-data --output /path/to/new-folder
```

The resulting `Client/` and `Server/` directories contain both operating
systems. Add updated game resources to `Client/data/` separately, retaining the
packaged external fonts. The server includes its distributable maps and seed;
keep an existing personal runtime separate during upgrades.

## Startup diagnostics

Missing or damaged interface images use placeholders instead of aborting startup.
See `logs/client.log` beside the executable (and `client.previous.log` for the
preceding session). The log starts with the system specifications and records
failures. Use `-verbose` for detailed graphics and resource diagnostics.
Read-only installations fall back to the user cache or
temporary directory. Blocking errors display the diagnostic location; see
[troubleshooting](wiki/troubleshooting.md#startup-and-incomplete-interface-resources).
