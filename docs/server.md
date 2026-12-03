# Operating GX Server

GX Server is part of GX under `server/`. Run server administration commands
from that directory in a source checkout, `Server/` in the combined Client +
Server portable, or the extracted root of a standalone server archive. The former
standalone Rapture repository is retired after migration.

## Terminal console

Run `build/gx_console[.exe]` in a terminal. Portable packages also provide `Start GX Server.sh` and `Start GX Server.bat` for their respective platforms. Enter `start server` or `shutdown server`. Closing the console leaves login/world detached. Use one console per installation at a time.

Alternatively run `build/gx_login[.exe]` and `build/gx_world[.exe]` directly and manage those process lifetimes yourself. Each binary finds `data/` relative to its executable when no data/database overrides are provided, so launching from another working directory works. Do not mix binaries from different versions.

The controller checks executable paths, including on Windows, so stopping one installation does not stop a separate copy merely because its process names match. Status checks may take several seconds, especially Windows process enumeration.

## Database and persistence

- Distributed seed: `data/rapture.sqlite`; accompanying hash/table counts: `data/rapture.manifest.json`.
- Mutable state: `runtime/rapture.sqlite`. Created from the seed only when absent.
- Login/world handoff keys: the SQLite `GX_SessionHandoff` table.
- Local overrides: `.local/runtime.env` (KEY=VALUE, not committed).
- Logs: `logs/gx_login.log`, `logs/gx_world.log`.

The distributed database intentionally retains the current development accounts, characters and inventory requested by the author. Treat it as a shared test fixture. **SQLite is the primary production database, chosen for its embedded operation and straightforward deployment.** The gameplay-facing database API remains isolated in `server/internal/db`. See the [persistence audit](../server/docs/persistence-audit.md) for transaction-boundary fixes, regression coverage and the scope of concurrency/recovery checks.

Existing `RAPTURE_*` configuration names and SQLite filenames are retained for compatibility. They do not imply an external Rapture installation is required.

## LAN connections

Defaults listen on `127.0.0.1:31000` (login) and `127.0.0.1:31010` (world). These defaults let GX share a machine with a legacy server using TCP 30800 and 30810. To accept another computer, set the following before starting the controller.

Windows PowerShell (replace the example IP with your server's reachable IPv4 address):

```powershell
$env:RAPTURE_LOGIN_LISTEN = '0.0.0.0:31000'
$env:RAPTURE_WORLD_LISTEN = '0.0.0.0:31010'
$env:RAPTURE_PUBLIC_IP = '192.168.1.20'
.\build\gx_console.exe
```

Linux:

```sh
RAPTURE_LOGIN_LISTEN=0.0.0.0:31000 RAPTURE_WORLD_LISTEN=0.0.0.0:31010 \
RAPTURE_PUBLIC_IP=192.168.1.20 ./build/gx_console
```

Allow inbound TCP 31000/31010 on the server firewall. Connect the client with `-login 192.168.1.20:31000`. If using another world port, also pass `-world-port PORT` to the GX client. `RAPTURE_PUBLIC_IP` is the address advertised to the client for world, so it must be reachable from the client's computer; `0.0.0.0` is a listen wildcard, not an advertised address.

For persistent overrides create `.local/runtime.env` in the server directory. Explicit environment values take priority. `RAPTURE_DATA_DIR`, `RAPTURE_DB_PATH` and `RAPTURE_DB_SEED` select data/runtime/seed locations independently. Relative paths in overrides are resolved against the server folder when using the controllers. Prefer absolute paths for direct headless launches with explicit overrides.

## Mob AI

All mob behavior selects the [modern Lua catalog](../server/ai/README.md) by
`Mobs.AI`. Portable installations include an editable `ai/` beside `data/`;
`RAPTURE_AI_DIR` selects another complete catalog. The same Lua definitions are
embedded for installations without that directory. Restart world after edits.
Invalid selected scripts stop startup; there is no legacy Go AI fallback.

## Back up and restore

Run the backup command from the server directory (`Server/` in the combined
portable). The optional Python tool uses SQLite's backup API to make a
consistent copy.

```sh
python3 tools/snapshot_sqlite.py --source runtime/rapture.sqlite --output /private/backups/gx.sqlite
```

On Windows replace `python3` with `py -3` and use your destination path. This preserves committed WAL data, validates integrity and emits a manifest. Backups can contain account credentials and player state; keep personal backups outside Git.

To restore, stop both services, verify they are stopped, replace the runtime database with the validated backup and remove any stale `-wal` / `-shm` companions from the stopped runtime before restarting. Never overwrite an open SQLite database or restore only its main file while its old WAL is still present. Keep the previous stopped runtime until restoration is verified.

## Update an installation

1. Stop login/world using the controller.
2. Back up `runtime/rapture.sqlite` consistently and retain `.local/runtime.env`.
3. Extract the new release to a new folder and copy your stopped runtime into its `runtime/` directory. Preserve your override settings. Do not replace the new seed with your runtime unless deliberately preparing a shared test fixture.
4. Start the new version and verify login, character selection and expected progress. Keep the previous folder until verified.

Starting a newly extracted package without copying a runtime creates a new world from the included test snapshot. Replacing the seed alone never resets an existing runtime. Future database-engine migrations will need explicit migration instructions; no automatic cross-engine conversion exists today.

## Renaming and migration

Rapture's source is now `server/` in the GX module. Commands and binaries use `gx_*`, and the advertised server name is GX Server. The legacy `Rapture_LoginLog` table and `rapture.sqlite` filenames intentionally remain, preserving compatibility. Existing clients still use the same login/world endpoints.


## Equipment condition

GX equipment has no durability: attacks never wear items, legacy stored quality
never reduces equipment statistics, and repair requests are ignored without
charging gold. Enhancement failure does not create a broken/zero-quality item.
Legacy database and wire quality fields remain compatible; authored quality
metadata still has unrelated uses such as quest-item drop probabilities. No
personal database migration is required. Source changes take effect after the
world server is rebuilt and restarted.


The static Item Mall catalog loads from SQL `PS_GameDefs_ProductList`. The
client presents native `Cash.SData`; keep both catalogs aligned. See
[cash catalog](cash-catalog.md). Balances, transactions and gifts use SQL.


Blacksmith previews use the read-only GX forge quote (`0x7F03`), with request
serial, live inventory slot references and material count. Replies supply the
success rate per million, gold cost and compatible enchantment hints; no gold or
items change during preview. Actual attempts still validate inventory and use
the same rate/cost functions. The client discards stale quotes and requests a
fresh quote before opening a link/extract confirmation. Enchant attempts execute
immediately; their success percentage is displayed above the action button.

Lapisias with Special 71 guarantee a successful eligible upgrade. They use
the regular target, material, gold and level-cap rules. Apply
[prepare_gm_lapisias.py](https://github.com/Spelunkern/Shaiya-GX/blob/7e81d95e2590e5b64a01a4db3696fbac9d2e3aac/tools/prepare_gm_lapisias.py) to prepare GM Weapon Lapisia (95003) and GM
Armor Lapisia (95008) in a matching client data folder and SQLite database.

Forge costs use the native ReqIg table without Vg/level discounts or the old
free-cost environment override. GX World loads `ItemEnchant.ini` from `data/game`. The shipped
cap is +20. `MaxLevel` configures both equipment types and
`WeaponMaxLevel` or `DefenseMaxLevel` can override it up to +49.
Back up `ItemEnchant.ini` before editing it. Restart GX World to load the changes.
The client receives the server bonus tables for its tooltips. See the [feature wiki](wiki/README.md) for exact rules,
item content fields, extraction, recreation and drop persistence.

Operational architecture, resource limits, secure remote transport and local
account management are described in [server modernization](../server/docs/modernization.md).

## Experience curve

GX World loads `PS_GameDefs_ExpDefs` from SQLite at startup. Each consecutive
`Level` has one cumulative `Exp` threshold for reaching the following level.
The highest configured level is the cap. Experience stops at the threshold
used to reach that level. Restart GX World after editing the table.

## Class progression

GX World loads `PS_GameDefs_ClassStats` from SQLite at startup. The
table has one row for each playable `(Race, Job)` pair. The six `Base*`
columns are the starting attributes, including the racial bonus. The six
`Level*` columns are automatic gains on each level-up.
`StatPointsPerLevel` and `SkillPointsPerLevel` control unspent points
awarded on level-up. Restart GX World to apply changes.

Existing character records keep their saved attributes and points. Future
level-ups use the configured gains. A stat reset rebuilds the base attributes
from the current table and rebuilds the unspent pool from level grants and
claimed PvP stat rewards. Custom changes to saved attributes or unspent
stat points are discarded. A skill
reset recalculates the skill-point budget from the configured level gains. Base HP,
MP and SP by job and level still come from `PS_GameDefs_StatusDefs`.

## Global server notices

`data/game/Notices.ini` uses `[Notice_N]` sections with `Message`,
`Frequency` and `FixedHour1` through `FixedHour5`. GX World reads them at
startup. All connected players receive each announcement in the system chat
and the on-screen news panel, with the same sound as an altar notice.

- `Frequency` is an interval in minutes measured from world startup. The
  first send occurs after one interval. Zero leaves the row available for
  manual use.
- Fixed times use `day/hour/minute` in the server's local time zone, with
  Sunday = 0 through Saturday = 6. For example, `1/20/30` is Monday at 20:30.
  Leave unused slots empty. One valid slot switches the row to fixed
  times. Duplicate slots send once, and invalid slots are ignored.
- `/notice message` sends text immediately. `/notice index1` sends the
  configured message with index 1. Manual sends leave the schedule intact.

The starter row sends `GX Automatic Notice - Test` every 60 minutes. Edit
the INI and restart GX World to apply catalog changes.

## File-backed game catalogs

`data/game/SafeZones.INI` defines the server's PvP sanctuaries for Light, Fury
or both factions. Keep the file with the server data when upgrading. See the
[map rules guide](wiki/map-rules.md#safe-zones) for the vertex syntax and combat rules.

GX World reads the nine gameplay catalogs from `data/game` at startup.
These files take precedence over the retired SQLite definition tables.
Existing migration histories and rows are retained for upgrades and export.
For NpcQuest, use the [standalone GX Studio](gx-studio.md). For other game
files, keep a copy of the original and edit the file directly.

To carry a customized SQLite catalog into a file-based installation, export
from a verified SQLite backup into a new directory. Supply the matching
server or client `NpcQuest.SData` to preserve its text and binary envelope.
The optional historical `Map.ini` preserves its additional keys.

```sh
go run ./server/cmd/gx_export_catalogs \
  -db /backups/rapture.sqlite -out /backups/exported-game \
  -npc-template /current/data/Npc/NpcQuest.SData \
  -mob-translations server/data/game/MobAIMessages.ini
```

Review the output and copy it into the target server's `data/game` folder
before restarting GX World. Keep a copy of any existing server files.

## AP cards

An item with special 70 and ReqVg 1, 2, 3 or 4 is an AP card. Sold to a
merchant, each card adds 10, 100, 1,000 or 10,000 Item Mall points to the
account; a gold sale price, if set, is paid too. The value comes from the
server item definition. Removing the cards, adding the points (capped at
2,147,483,647) and logging the credit in `PS_GameData_PointLog` (UseType 3,
ProductCode `APCARD_<item id>`) happen in one transaction, and the client
receives the new balance at once and shows the credited amount in green
system chat. Sales need a shop NPC in use within 20
units. World warns at start about Item Mall products that cost fewer points
than their AP cards credit. [add_ap_cards.py](https://github.com/Spelunkern/Shaiya-GX/blob/7e81d95e2590e5b64a01a4db3696fbac9d2e3aac/tools/add_ap_cards.py) defines the four cards
(items 100251–100254) in `Item.SData` and SQLite.

## Percentage potions

Potions with special 17 restore a percentage of the maximum HP, SP or MP
given in ConstHP/SP/MP. [percent_potions.py](https://github.com/Spelunkern/Shaiya-GX/blob/7e81d95e2590e5b64a01a4db3696fbac9d2e3aac/tools/percent_potions.py) turns the native healing,
stamina, mana and super potions, whose descriptions state a percentage but
whose data held fixed amounts, into such potions, like the Etain Potion.
