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

The [gx-v0.1.28 complete portable build](https://drive.google.com/file/d/1BzxHvysS4D5HOQ7WSs2NRHuAHzOrPQMF/view?usp=sharing)
bundles the Windows and Linux clients, GX Server, game data, a development
database for local play, and tools including GX Studio. Everything is ready
to use after extraction. You can get started without building from source
or setting up a separate database. The Direct3D 11 fallback described below
applies to builds from the current source.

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

[First-run guide](docs/quickstart.md) · [Minimum system requirements](#minimum-system-requirements)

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


## Minimum system requirements

| Platform | Operating system and architecture | Required GPU features |
| --- | --- | --- |
| Windows | Windows 10 or later, x86-64 | Hardware-accelerated Vulkan 1.3 with dynamic rendering and synchronization2, or Direct3D feature level 11_0 (Shader Model 5.0). |
| Linux | x86-64 desktop Linux with X11 or Wayland and ALSA. The published portable build targets Ubuntu 24.04 (glibc 2.39). | Hardware-accelerated Vulkan 1.3 with dynamic rendering and synchronization2. |

### GPU starting points by vendor

These are conservative starting points for driver support. Newer models in each
vendor's lineup qualify when their driver exposes the features listed above.

| Renderer | AMD | NVIDIA | Intel |
| --- | --- | --- | --- |
| Windows · Vulkan | Radeon RX 5500 XT (RDNA) with [AMD Adrenalin](https://www.amd.com/en/resources/support-articles/release-notes/RN-RAD-WIN-22-1-2-VULKAN-1-3.html) | GeForce GTX 1650 (Turing) with the [NVIDIA driver](https://developer.nvidia.com/vulkan-driver) | Core i5-8400 with [UHD Graphics 630](https://www.intel.com/content/www/us/en/support/articles/000005524/graphics.html) (Coffee Lake) and its Intel driver |
| Windows · Direct3D 11 | [Radeon HD 7750](https://www.amd.com/en/support/downloads/previous-drivers.html/graphics/radeon-hd/radeon-hd-7000-series/amd-radeon-hd-7750.html) (GCN) with its AMD Windows driver | [GeForce GTX 750 Ti](https://www.nvidia.com/en-us/geforce/graphics-cards/geforce-gtx-750-ti/specifications/) (Maxwell) with its [NVIDIA Windows driver](https://www.nvidia.com/en-us/drivers/details/280090/) | Core i5-4570 with [HD Graphics 4600](https://www.intel.com/content/dam/develop/external/us/en/documents/4th-gen-core-graphics-dev-guide-166010.pdf) (Haswell) and its Intel Windows driver |
| Linux · Vulkan | Radeon RX 560 (Polaris) with [Mesa RADV](https://docs.mesa3d.org/drivers/radv.html) | GeForce GTX 1650 (Turing) with [Mesa NVK](https://www.khronos.org/news/permalink/nvk-is-now-ready-for-prime-time) or the [NVIDIA driver](https://developer.nvidia.com/vulkan-driver) | Core i5-1135G7 with [Iris Xe Graphics](https://www.khronos.org/conformance/adopters/conformant-products/vulkan) (Tiger Lake) and Mesa ANV |

GX has been tested on a GeForce RTX 3050 6 GB with Vulkan on Linux and with the
Windows Vulkan and Direct3D 11 builds under Wine. Performance on the older
models in the table still needs direct testing.

The client needs a writable install directory and space for the loose `data/`
folder. Allow about 2 GB for the client and standard game data. The complete
portable package also includes the server and tools and requires additional space.
Memory and frame rate vary with resolution, graphics settings and crowd size.

The Windows client built from this branch defaults to `AUTO`. It tries Vulkan
first and switches to Direct3D 11 if Vulkan fails during startup. Set
`RENDERER=VULKAN` or `RENDERER=DX11` under `[GX]` in `CONFIG.INI` to force
an API. The Linux client always uses Vulkan. See the
[portable setup guide](docs/client-portable.md) for details.
