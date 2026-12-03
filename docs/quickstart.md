# First run: Windows and Linux

GX consists of a graphical client and GX Server in the same repository. They can run on one computer or on separate LAN computers. Begin locally; the default addresses are loopback.

## Download a portable server

Open [GX releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest). Download the archive for your 64-bit OS and `SHA256SUMS.txt`:

- Windows: `gx-server-windows-amd64.tar.gz` (extract the archive with tar or an archive manager).
- Linux: `gx-server-linux-amd64.tar.gz` (`tar -xzf gx-server-linux-amd64.tar.gz`).

The current client packages are `gx-client-linux-amd64` and
`gx-client-windows-amd64`.

Choose a writable folder in your user directory, not Program Files or a protected system directory. Keep `build`, `data`, `docs` and the launchers together. No Go, Python, Docker or database server is needed for ordinary server use. The terminal-only server is built without CGO and needs no desktop graphics libraries; see [runtime requirements](building.md#portable-runtime-requirements).

### Verify a download

Windows PowerShell:

```powershell
Get-FileHash .\gx-server-windows-amd64.tar.gz -Algorithm SHA256
Get-Content .\SHA256SUMS.txt
```

Compare the full displayed hash to the line for that exact filename (case does not matter). Linux:

```sh
sha256sum --ignore-missing -c SHA256SUMS.txt
```

Each extracted package also contains `package.manifest.json` with per-file hashes. It excludes itself and runtime files created after startup.

## Start and stop

GX Server is terminal-only. Run `Start GX Server.bat` or `./Start\ GX\ Server.sh`. Enter:

```text
start server
shutdown server
```

Closing the console leaves the detached processes running. Stop explicitly before moving the folder, replacing binaries or resetting the database. Logs are in `logs/gx_login.log` and `logs/gx_world.log` inside the server folder.

The first start copies `data/rapture.sqlite` to `runtime/rapture.sqlite`. Future starts reuse the runtime file. The shipped seed contains the author's requested current **test** accounts, characters and inventory. A fresh extraction starts from that snapshot; an existing runtime is never silently overwritten.

**SQLite is the primary production database. No separate database server is required; preserve the runtime database and use consistent backups when upgrading.**

## Accounts

Use a known development account from the included seed, or create an account
with the terminal console. From the server folder run:

```sh
./build/gx_console account create player
```

On Windows use `build\gx_console.exe account create player`. The console prompts
for the password without terminal echo. Account names accept 1–18 UTF-8 bytes;
passwords accept 1–128 UTF-8 bytes. The account is not overwritten if it exists.
Use `gx_console account password player` to change an existing password; this
revokes its active sessions. Python 3 is optional for the accompanying database
administration tools, not required for ordinary account creation.

## Run the client

Download the [complete gx-v0.1.29 portable](https://drive.google.com/file/d/1uy0iWOL5JVDF3PJxOGpfDpY7dlAexLSK/view?usp=sharing) from Drive and extract it. Start `Server/Start GX Server.bat` (Windows) or `Server/Start GX Server.sh` (Linux), enter `start server`, then open the client for your system in `Client/`. Keep `Client/data/` beside the clients. To update an existing installation using the GitHub binaries, follow the [binary update instructions](client-portable.md#updating-existing-client-data).
The game discovers its data automatically; no build tools or data conversion are needed.

See [portable client requirements and updates](client-portable.md). GitHub releases provide executable updates without data. Developers can instead [build from source](building.md) and [import their compatible archives](data-formats.md); keep game data outside Git. Do not use the original `Game.exe` to run GX.

The following examples are for a source checkout with data in a separate installation:

Windows PowerShell, from the GX checkout:

```powershell
$env:SHAIYA_DATA = 'C:\Games\Shaiya GX\data'
& '.\build\Shaiya GX.exe' -login 127.0.0.1:31000
```

Linux:

```sh
SHAIYA_DATA=/path/to/ShaiyaGX/data \
  "./build/client/Shaiya GX" -login 127.0.0.1:31000
```

Sign in, select the server, choose/create your character and enter the world. GX Server decides outcomes and saves progress. The client folder contains `Shaiya GX` (Linux) or `Shaiya GX.exe` (Windows) alongside `data/`. The executable discovers that adjacent folder automatically. Keep the packaged fonts in `data/fonts/`. Start GX Server separately and run the Shaiya GX executable directly. Public GX server downloads do not include those client assets.

## Common controls

| Input | Action |
|---|---|
| W/S, A/D, Q/E | Move forward/back relative to camera, turn, side step |
| Right mouse / both buttons | Steer / move forward |
| Wheel / F9 / F10 | Zoom / reset camera / first person |
| L | Toggle the local character light |
| Space / C / Tab / NumLock | Jump / sit / walk or run / automatic movement |
| F1–F7 | Select a party member. F1–F6 select within your raid group |
| F / X / H | Assist the selected group member / stop attack / toggle catalog IDs |
| F11 / F12 or Print Screen | Toggle HUD / save a PNG in `screenshot` |
| I / T / K / B | Inventory / Status / skills / actions |
| U / G / M / V / O | Quests / guild / map / minimap / options |
| Enter / Up / Down | Chat / sent-message history while typing |
| 1–9, 0 / numeric keypad | First / second action bar |
| Grave accent / Backspace | Cycle hostile mobs and players / previous target |

Click a target once to select it. Click the selected target again to interact or attack. Choose **Keys** or **Extra Hotkey** in Options to change gameplay bindings.

Inventory: left-click uses an item, right-click equips/replaces it, drag moves it. Supported window headers and action bars are draggable. Escape closes the active panel first. Chat uses `!name message` for whisper, `@message` for party, `#message` for guild and `$message` for trade. Settings are kept in the user's configuration directory; passwords are not saved by the graphical client.

## If startup fails

- No login/world ON: read the end of the server logs. Check that `build/` and `data/` are still together and the folder is writable.
- Address already in use: another instance is using 31000 or 31010. Reuse it or stop it through its own control app; do not kill unrelated game sessions.
- Client graphics initialization fails. Check the client log and verify that the GPU driver supports Vulkan 1.3 with dynamic rendering and synchronization2. On Windows builds from the current source, you can also select Direct3D 11 with `RENDERER=DX11` under `[GX]` in `CONFIG.INI`.
- Login succeeds but world fails: check the advertised world address, world port and firewall. See [LAN configuration](server.md#lan-connections).
- Changes appear missing: confirm which `runtime/rapture.sqlite` is being used. Extracting a new folder creates a different independent runtime. Preserve your old runtime when updating.
