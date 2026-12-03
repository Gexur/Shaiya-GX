# Shaiya GX

Shaiya GX is a high-performance, open-source suite of client, server, and
development tools inspired by Shaiya 5.4. It provides a foundation for
building MMORPGs.

GX is written in Go for its readable syntax and straightforward development
workflow. The client uses Vulkan 1.3 on Linux and Windows. The Windows client
can also use Direct3D 11 on older graphics hardware. The server uses SQLite as
its embedded database.

See the [build guide](docs/building.md) to get started. GX Studio is the
companion editor for game data and maps.

![A player exploring a village in Shaiya GX](screenshot.png)

[Download and play](#download-and-play) ·
[Explore GX Studio](https://github.com/Spelunkern/GX-Studio)

## Download and play

The [gx-v0.1.29 complete portable build](https://drive.google.com/file/d/1uy0iWOL5JVDF3PJxOGpfDpY7dlAexLSK/view?usp=sharing)
bundles the Windows and Linux clients, GX Server, game data, a development
database for local play, and tools including GX Studio. Everything is ready
to use after extraction. You can get started without building from source
or setting up a separate database. Install the latest GitHub binary update
to use the Direct3D 11 fallback described below.

1. Extract the entire package to a writable folder. Keep `Client/` and
   `Server/` intact.
2. Open the GX Server console in a terminal. Run `Server/build/gx_console`
   on Linux or `Server/build/gx_console.exe` on Windows. At the console
   prompt, enter `start server`.
3. Launch **Shaiya GX** from the `Client/` folder. When you're done, enter
   `shutdown server` in the server console to stop it cleanly.

GX changes frequently, so we recommend keeping your build up to date.
[GitHub Releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest)
provides binary updates for an existing installation. Follow the
[portable setup and upgrade guide](docs/client-portable.md) to apply
updates while preserving your game data and server database.

[First-run guide](docs/quickstart.md) · [Minimum hardware](#minimum-hardware)

## Community

GX is in active, advanced development with a small group of testers and
contributors. Testing, bug reports, documentation, and code contributions
are welcome. [Join the development Discord](https://discord.gg/RnMrMPdBbY) ·
[Read the contributor guide](CONTRIBUTING.md)

GX is developed for recreation and research. You are responsible for how you
choose to use it.

## Documentation

- [Build and test GX](docs/building.md)
- [Run and maintain GX Server](docs/server.md)
- [Explore the project wiki](https://github.com/Spelunkern/Shaiya-GX/wiki)
- [Look up game packets and wire formats](https://github.com/Spelunkern/Shaiya-GX/wiki/Game-Packets)

## License

Shaiya GX is distributed under the [BSD 3-Clause License](LICENSE). See the
[third-party licenses and notices](THIRD_PARTY_LICENSES.md) for bundled dependencies.
Keep the copyright and license notices when redistributing GX. Do not use
the author's or contributors' names to brand, endorse, or promote projects
built with this code.


## Minimum hardware

| Platform | Processor and system | Graphics requirement |
| --- | --- | --- |
| Windows | x86-64 processor, Windows 10 or later | Hardware Vulkan 1.3 with dynamic rendering and synchronization2, or Direct3D feature level 11_0 |
| Linux | x86-64 processor, desktop Linux with X11 or Wayland and ALSA. The published portable build targets Ubuntu 24.04 (glibc 2.39) | Hardware Vulkan 1.3 with dynamic rendering and synchronization2 |

### Oldest GPU families by vendor

These are the oldest families whose drivers offer the required API. Newer GPUs
qualify when their driver exposes the features above. Meeting the API
requirement does not guarantee a playable frame rate.

| Renderer | AMD | NVIDIA | Intel |
| --- | --- | --- | --- |
| Windows · Direct3D 11 | Radeon HD 5000 series (TeraScale 2) | GeForce GTX 400 series (Fermi) | HD Graphics 2500/4000 (3rd generation Core) |
| Windows · Vulkan | Radeon RX 400 series (Polaris, GCN 4) | GeForce GTX 750 Ti (Maxwell) | HD Graphics 520/530 ([6th generation Core](https://www.intel.com/content/www/us/en/support/articles/000005524/graphics-drivers.html)) |
| Linux · Vulkan | Radeon HD 7000 series with GCN ([Mesa RADV](https://docs.mesa3d.org/drivers/radv.html) on the `amdgpu` kernel driver) | GeForce GTX 750 Ti (Maxwell), with the NVIDIA driver or [Mesa NVK](https://www.collabora.com/news-and-blog/news-and-events/nvk-enabled-for-maxwell,-pascal,-and-volta-gpus.html) 25.1 or later | HD Graphics 520/530 (6th generation Core) with Mesa ANV |

Older AMD GCN 1 to 3 cards on Windows use the Direct3D 11 renderer, as their
Windows drivers stop short of Vulkan 1.3.

GX has been tested on a GeForce RTX 3050 6 GB with Vulkan on Linux and with the
Windows Vulkan and Direct3D 11 builds under Wine. The older families above come
from driver support and have not been tested with GX.

The client needs a writable install directory and space for the loose `data/`
folder. Allow about 2 GB for the client and standard game data. The complete
portable package also includes the server and tools and requires additional space.
Memory and frame rate vary with resolution, graphics settings and crowd size.

The Windows client built from this branch defaults to `AUTO`. It tries Vulkan
first and switches to Direct3D 11 if Vulkan fails during startup. Set
`RENDERER=VULKAN` or `RENDERER=DX11` under `[GX]` in `CONFIG.INI` to force
an API. The Linux client always uses Vulkan. See the
[portable setup guide](docs/client-portable.md) for details.
