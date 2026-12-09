# Terraria Save Converter

A small Windows tool (GUI) that **detects** which Terraria save you give it — **PC, Wii U, 3DS or Xbox 360**, world or character — shows its difficulty / game mode, lets you edit a few fields, and **converts** it to another platform. Conversion buttons are **greyed out** when a conversion is technically impossible or not implemented yet, with the reason shown.

> Language: the interface follows your Windows language (French or English). Force it with `TerrariaConverter.exe --lang en` or `--lang fr`.

> **Always keep a backup of your original saves.** The tool never overwrites the source file, but converted files have only been tested on the samples listed below. Not affiliated with Re-Logic.

## Status

| From → To | World | Character |
|---|---|---|
| **Wii U → PC** | ✅ Verified (tiles, liquids, walls, wires, chests, signs, NPCs) | ✅ Verified (stats, equipment, inventory, piggy bank, safe, spawn point) |
| **3DS → PC** | ✅ Tiles, liquids, walls, wires, chests, signs. ❌ NPCs, boss flags not transferred | 🟡 Partial: name, life/mana, equipment, inventory. Colours/hair order assumed. Difficulty, bank, vanity not read |
| **PC → Wii U** | ✅ Implemented — re-read check only, **not tested on a real console**. Tiles/walls/items that don't exist on Wii U are removed and listed; Journey mode → classic; slopes → full blocks; paint/yellow wires dropped | ✅ Implemented — re-read check only, **not tested on a console**. Items above id 3549, accessory slots 6–7, Journey difficulty are dropped/converted and listed |
| PC → 3DS | ⏳ not implemented | ⏳ not implemented |
| 3DS ↔ Wii U | ⏳ not implemented (3DS max world size is 1750×900, so Wii U/PC → 3DS worlds are impossible for normal-size worlds) | ⏳ |
| Xbox 360 | Detected only (STFS container). No conversion | — |

**Editing (PC files):** character name, difficulty (Classic / Mediumcore / Hardcore / **Journey**), max life, max mana; world game mode (Classic / Expert / Master / **Journey**). Edits are written to a copy.

### Known limits / unverified
* Converted Wii U worlds are 5040×1440 and 3DS worlds 1750×900 — non-standard sizes on PC. The PC game may or may not accept them (not confirmed on a real install).
* Items/tiles that do not exist on the target platform are reported in the log (e.g. PC → console later).
* Boss-defeated flags and NPC "saved" flags of the Wii U world header are best guesses; 3DS ones are not read.
* The 3DS character layout is only partially known (three sample files). Hair/colour order is a guess.

## Usage
1. Download `TerrariaConverter.exe` from the **Releases** page.
2. Drop a `.wld` / `.plr` / `.w` / `.p` file on the window (or *Open…*).
3. Check the detected info, optionally edit fields, press an enabled **Convert → …** button and choose where to save.
4. Copy the result into `Documents\My Games\Terraria\Worlds` (worlds) or `...\Players` (characters).

## Build
```bash
go install github.com/akavel/rsrc@latest
./build.sh          # produces dist/*.exe
go build -o conv_cli .   # CLI test tool (Linux/macOS): ./conv_cli info FILE | conv FILE OUT x x
```
Network note: some environments need `GOPROXY=direct` (the `replace` lines in `go.mod` point to GitHub mirrors).

## How it works
See [`docs/FORMATS.md`](docs/FORMATS.md) for the reverse-engineered notes on each format. The PC world writer follows the v279 layout of the [`terraria-world-file`](https://www.npmjs.com/package/terraria-world-file) npm library and was checked byte-for-byte against it; the PC character writer follows the [`terra-plr`](https://crates.io/crates/terra-plr) crate and was checked the same way. Output was also re-read with those independent readers.

## Contributing
Samples are what is missing: Xbox 360 saves, more 3DS characters (with changed life, armor, piggy bank, difficulty), and **real tests of converted files in-game**. Please open an issue (never attach files you are not allowed to share).

## License
MIT — see [LICENSE](LICENSE).


### PC → Wii U notes
* Round trips verified: Wii U world → PC → Wii U gives identical tiles, liquids, walls, wires, chests, signs and NPCs; Wii U character → PC → Wii U is byte-identical except capped max mana (PC limit).
* Undecoded Wii U blocks (header flags, the character's unknown block, file footer) are copied from real Wii U files.
* Only 5040×1440 worlds are confirmed on Wii U; other sizes may be refused by the console.
* Recent PC characters (v>=300) have 31 extra bytes before the inventory; worn equipment of such characters cannot be verified.

### World tools (same platform, in place)
* **Purify / → Corruption / → Crimson / → Hallow** for Wii U, PC and 3DS worlds, with an intensity % (patches of 12×12 blocks). Only block/wall types change; every other bit, the chests, signs, NPCs and header are copied unchanged. The Wii U purification was confirmed in game (the Dryad reports 0%). The PC and 3DS versions re-read correctly but are not confirmed in game; walls are only partly handled.
* **World map**: exports a 1-pixel-per-block PNG of any readable world (Wii U, PC, 3DS).
* PC → Wii U turns **shimmer into lava** and reports it; warnings are shown before lossy conversions.
