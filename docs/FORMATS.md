# Format notes (reverse-engineered)

Everything below was derived from sample files and public libraries; treat unverified items as guesses.

## Wii U world (`WORLD*.WLD`)
* `i32 BE version (69)`, `i32 crc`, 7-bit-length string (world name), then one **zlib** stream. The decompressed data is big-endian.
* Header (offsets in decompressed data): worldID@0, timestamp@4, right@8, bottom i16@12, height i16@14, width i16@16, spawn X/Y i16@18/20, surface@22, rock layer@24, time f32@26, day@30, moon@31, blood moon@32, dungeon X/Y i16@35/37, crimson@39, boss flags@53–61 (order guessed), altars i32@75, ore tiers i16@79/81/83, hardmode@85. Tiles start at 123.
* Tiles are column-major with RLE (runs may cross columns). Record: `[act] [type i16 + frames 2×i16 if frame-important] [x2] [wall (+1 extra if ≠0)] [liquid (+type byte if ≠0)] [A] [run varint]`; inactive: `[act] [wall(+1)] [liq(+1)] [A] [run]`. Frame-important set = PC set minus tile 49. `A&16/32/64` = red/blue/green wire, `act&0x80` = actuator (probable).
* Tail: chests (id/mask format, 5-byte items: BE i16 stack, BE i16 id, prefix), 791+932 zero flags, signs, NPCs (16 bytes), name list.

## 3DS world (`terraria.w`)
* Little-endian, `i32 version (67)`, `i32 worldId`, `i32 nameLen` + UTF-16LE name, 1 byte, `i32 26` + 26×i32 table, then the header block (timestamp i64, right i32, bottom i16, H i16, W i16, spawn, surface, rock, time f32@+28, day@+32, moon@+33, blood@+34 …). Tiles start 146 bytes after the block start. Max size 1750×900.
* Tile record: `[act] [type u8][x1 u8][frames 2×i16 if frame-important] [wall u8] [liquid (+type)] [A][B] [run varint]`. `A&16/32/64` wires; `B` is runtime noise.
* Tail: `i32 0x162e` marker, chests (`01 x i16 y i16 maskBytes mask items…`, item = id i16, stack i16, prefix u8), zero padding, signs (`01 x y 01 len i32 UTF-16 text`), then undecoded NPC section.

## 3DS character (`*.p`) — partial
`[0] i16 counter`, `[2] i32 nameLen`, `[6] UTF-16 name`; with `b = 6+2·nameLen`: `[b] i16 hair?`, `[b+2] life`, `[b+4] max life`, `[b+6] mana`, `[b+8] max mana`, `[b+10] 7 RGB colours`, `[b+31]` equipment entries (id i16 + prefix u8; 3 armor then accessories), `[b+70]` 40 inventory slots (id i16, stack i16, prefix u8). Negative ids are legacy ids.

## Wii U character (`PLAYER*.PLR`)
Big-endian; header 5 bytes, name, difficulty/hair/style bytes, life/mana i16, 7 colours, 16 equipment entries, dyes, 40 inventory slots + coins + ammo, piggy bank and safe in mask format, spawn record.

## PC world / character
See `terraria-world-file` and `terra-plr`. Characters are AES-128-CBC, key = IV = UTF-16LE `h3y_gUyZ`, PKCS7. World `gameMode` (v≥209) is an int32 right after the dimensions: 0 classic, 1 expert, 2 master, 3 journey.

## Legacy item ids
Negative ids → modern ids: −1…−18 → 3521…3504, −19…−24 → 3764…3769, −25…−48 → 3503…3480 (see `legacyItem`).
