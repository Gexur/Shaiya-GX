# Shaiya GX

Shaiya GX is a high-performance, open-source suite of client, server, and
development tools inspired by Shaiya 5.4. It provides a foundation for
building MMORPGs.

GX is written in Go for its readable syntax and straightforward development
workflow. The client prioritizes Vulkan 1.3 and can use OpenGL 3.3 for
compatibility. The server uses SQLite as its embedded database. GX runs natively on Linux and
Windows, with Linux as the primary development platform.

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
or setting up a separate database.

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

[First-run guide](docs/quickstart.md)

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
