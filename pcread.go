package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"runtime/debug"
)

// lr : lecteur little-endian (format PC).
type lr struct {
	b []byte
	p int
}

func (r *lr) u8() int    { v := r.b[r.p]; r.p++; return int(v) }
func (r *lr) bool() bool { return r.u8() != 0 }
func (r *lr) i16() int   { v := int16(binary.LittleEndian.Uint16(r.b[r.p:])); r.p += 2; return int(v) }
func (r *lr) u16() int   { v := binary.LittleEndian.Uint16(r.b[r.p:]); r.p += 2; return int(v) }
func (r *lr) i32() int   { v := int32(binary.LittleEndian.Uint32(r.b[r.p:])); r.p += 4; return int(v) }
func (r *lr) i64() int64 {
	v := int64(binary.LittleEndian.Uint64(r.b[r.p:]))
	r.p += 8
	return v
}
func (r *lr) f32() float32 {
	v := math.Float32frombits(binary.LittleEndian.Uint32(r.b[r.p:]))
	r.p += 4
	return v
}
func (r *lr) f64() float64 {
	v := math.Float64frombits(binary.LittleEndian.Uint64(r.b[r.p:]))
	r.p += 8
	return v
}
func (r *lr) skip(n int) { r.p += n }
func (r *lr) str() string {
	n, sh := 0, 0
	for {
		c := r.u8()
		n |= (c & 0x7f) << sh
		sh += 7
		if c&0x80 == 0 {
			break
		}
	}
	s := string(r.b[r.p : r.p+n])
	r.p += n
	return s
}

// parsePCWorld lit un monde PC (v>=269). Les tuiles, coffres, panneaux et PNJ sont lus via la table de
// pointeurs ; l'en-tête est lu séquentiellement et validé (valeurs par défaut sinon).
func parsePCWorld(raw []byte) (w *World, err error) {
	defer func() {
		if r := recover(); r != nil {
			if os.Getenv("TDEBUG") != "" {
				debug.PrintStack()
			}
			w, err = nil, fmt.Errorf(T("monde PC illisible: %v", "unreadable PC world: %v"), r)
		}
	}()
	if len(raw) < 100 || string(raw[4:11]) != "relogic" || raw[11] != 2 {
		return nil, errFormat
	}
	ver := le32(raw)
	if ver < 230 || ver > 400 {
		return nil, fmt.Errorf(T("version de monde PC %d non gérée (230 à 400)", "PC world version %d not supported (230 to 400)"), ver)
	}
	r := &lr{b: raw, p: 24}
	np := r.i16()
	ptr := make([]int, np)
	for i := range ptr {
		ptr[i] = r.i32()
	}
	ni := r.u16()
	imp := make([]bool, ni)
	for i := 0; i < ni; i += 8 {
		b := r.u8()
		for k := 0; k < 8 && i+k < ni; k++ {
			imp[i+k] = b>>uint(k)&1 != 0
		}
	}
	w = &World{Platform: PCPlat, Stats: map[string]int{}}
	// --- en-tête
	r.p = ptr[0]
	w.Name = r.str()
	r.str() // graine
	r.skip(8)
	r.skip(16)
	w.ID = r.i32()
	r.skip(16)
	w.H = r.i32()
	w.W = r.i32()
	if w.W < 100 || w.H < 100 || w.W*w.H > 60_000_000 {
		return nil, errFormat
	}
	if ver >= 225 {
		w.Mode = r.i32()
	}
	nb := 0 // booléens de graine selon la version
	if ver >= 225 {
		nb++ // drunk
	}
	for _, v := range []int{227, 238, 239, 241, 249, 266, 267, 302} {
		if ver >= v {
			nb++
		}
	}
	r.skip(nb)
	r.skip(8) // date de création
	if ver >= 284 {
		r.skip(8)
	}
	r.skip(1) // type de lune
	r.skip(3*4 + 4*4 + 3*4 + 4*4 + 3*4)
	w.SpawnX, w.SpawnY = r.i32(), r.i32()
	w.Surface, w.Rock = int(r.f64()), int(r.f64())
	w.Time = r.f64()
	w.Day = r.bool()
	w.Moon = r.i32() & 7
	w.Blood = r.bool()
	r.bool() // éclipse
	w.DungeonX, w.DungeonY = r.i32(), r.i32()
	w.Crimson = r.bool()
	var b11 [11]bool
	for i := range b11 {
		b11[i] = r.bool()
	}
	copy(w.Boss[:8], b11[:8])
	w.Boss[8] = b11[8]
	r.skip(3 + 4) // sauvés + gobelins, clown, givre, pirates
	r.skip(2)     // orbe, météorite
	r.skip(1)
	w.Altars = r.i32()
	w.Hard = r.bool()
	if ver >= 257 {
		r.skip(1)
	}
	r.skip(12 + 16 + 1 + 1 + 4 + 4)
	w.Ore = [3]int{r.i32(), r.i32(), r.i32()}
	ok := w.SpawnX > 0 && w.SpawnX < w.W && w.SpawnY > 0 && w.SpawnY < w.H && w.Surface > 0 && w.Surface < w.H && w.Rock >= w.Surface && w.Rock < w.H
	if !ok {
		w.SpawnX, w.SpawnY = w.W/2, w.H/4
		w.Surface, w.Rock, w.Hard = w.H/5, w.H/3, false
		w.DungeonX, w.DungeonY = w.W/10, w.H/4
		w.Boss = [9]bool{}
		w.Notes = append(w.Notes, T("En-tête de ce monde PC plus récent que prévu : point d'apparition et indicateurs (boss, mode difficile) remplacés par des valeurs par défaut.", "This PC world's header is newer than expected: spawn point and flags (bosses, hardmode) replaced with defaults."))
	} else if w.Ore[0] < 1 || w.Ore[0] > 500 {
		w.Ore = [3]int{107, 108, 111}
	}
	// --- tuiles
	N := w.W * w.H
	w.T = make([]int16, N)
	w.FX, w.FY = make([]int16, N), make([]int16, N)
	w.WL, w.LQ, w.LT, w.FL = make([]uint8, N), make([]uint8, N), make([]uint8, N), make([]uint8, N)
	w.WallHi = make([]uint8, 0)
	r.p = ptr[1]
	for x := 0; x < w.W; x++ {
		y := 0
		for y < w.H {
			f1 := r.u8()
			f2, f3, f4 := 0, 0, 0
			if f1&1 != 0 {
				f2 = r.u8()
				if f2&1 != 0 {
					f3 = r.u8()
					if f3&1 != 0 {
						f4 = r.u8()
					}
				}
			}
			t := -1
			var fx, fy int
			wall := 0
			if f1&2 != 0 {
				if f1&32 != 0 {
					t = r.u16()
				} else {
					t = r.u8()
				}
				if t < len(imp) && imp[t] {
					fx, fy = r.i16(), r.i16()
				}
				if f3&8 != 0 {
					r.u8()
					w.Stats["paint"]++
				}
			}
			if f1&4 != 0 {
				wall = r.u8()
				if f3&16 != 0 {
					r.u8()
					w.Stats["paint"]++
				}
			}
			liq, lt := 0, 0
			if lq := (f1 & 24) >> 3; lq != 0 {
				liq = r.u8()
				lt = lq - 1
				if f3&128 != 0 {
					lt = 3 // shimmer
				}
			}
			if f2&112 != 0 {
				w.Stats["slope"]++
			}
			if f3&32 != 0 {
				w.Stats["yellow"]++
			}
			if f3&64 != 0 {
				r.skip(1)
				wall += 256
			}
			if f4&30 != 0 {
				w.Stats["invisible"]++
			}
			run := 0
			switch f1 & 192 {
			case 64:
				run = r.u8()
			case 128:
				run = r.i16()
			}
			run++
			if y+run > w.H {
				return nil, fmt.Errorf(T("colonne %d dépasse la hauteur du monde", "column %d overruns the world height"), x)
			}
			var fl uint8
			if f2&2 != 0 {
				fl |= flRed
			}
			if f2&4 != 0 {
				fl |= flBlue
			}
			if f2&8 != 0 {
				fl |= flGreen
			}
			if f3&2 != 0 {
				fl |= flActuator
			}
			if fl&7 != 0 {
				w.Wiring = true
			}
			wl := wall
			if wl > 255 {
				w.Stats["wallhi"] += run
				wl = 0
			}
			for k := 0; k < run; k++ {
				i := x*w.H + y + k
				w.T[i], w.FX[i], w.FY[i] = int16(t), int16(fx), int16(fy)
				w.WL[i], w.LQ[i], w.LT[i], w.FL[i] = uint8(wl), uint8(liq), uint8(lt), fl
			}
			y += run
		}
	}
	if r.p != ptr[2] {
		return nil, fmt.Errorf(T("fin des tuiles incohérente (%d au lieu de %d)", "tile data end mismatch (%d instead of %d)"), r.p, ptr[2])
	}
	// --- coffres
	r.p = ptr[2]
	nc, ns := r.i16(), 40
	if ver < 294 {
		ns = r.i16()
	}
	for i := 0; i < nc; i++ {
		c := Chest{X: r.i32(), Y: r.i32(), Name: r.str()}
		if ver >= 294 {
			ns = r.i32()
		}
		for s := 0; s < ns; s++ {
			st := r.i16()
			if st > 0 {
				id := r.i32()
				pf := r.u8()
				if s < 40 {
					c.Items[s] = Slot{ID: id, Stack: st, Prefix: pf}
				}
			}
		}
		w.Chests = append(w.Chests, c)
	}
	// --- panneaux
	r.p = ptr[3]
	nsg := r.i16()
	for i := 0; i < nsg; i++ {
		s := r.str()
		x, y := r.i32(), r.i32()
		w.Signs = append(w.Signs, Sign{X: x, Y: y, Text: s})
	}
	// --- PNJ
	r.p = ptr[4]
	if ver >= 268 {
		n := r.i32()
		r.skip(4 * n)
	}
	for r.bool() {
		var n NPC
		n.Type = r.i32()
		name := r.str()
		n.X, n.Y = r.f32(), r.f32()
		n.Homeless = r.bool()
		n.HX, n.HY = r.i32(), r.i32()
		if ver >= 225 {
			if r.u8()&1 != 0 {
				r.i32()
			}
		}
		if ver >= 315 {
			r.bool()
		}
		w.NPCs = append(w.NPCs, n)
		w.Names = append(w.Names, name)
	}
	return w, nil
}

// parsePCPlayer lit un personnage PC déchiffré (v>=262).
func parsePCPlayer(d []byte) (pl *Player, err error) {
	defer func() {
		if r := recover(); r != nil {
			pl, err = nil, fmt.Errorf(T("personnage PC illisible: %v", "unreadable PC character: %v"), r)
		}
	}()
	if len(d) < 60 || string(d[4:11]) != "relogic" || d[11] != 3 {
		return nil, errFormat
	}
	ver := le32(d)
	if ver < 262 || ver > 400 {
		return nil, fmt.Errorf(T("version de personnage PC %d non gérée (262 à 400)", "PC character version %d not supported (262 to 400)"), ver)
	}
	r := &lr{b: d, p: 4 + 7 + 1 + 4 + 8}
	pl = &Player{Platform: PCPlat}
	pl.Name = r.str()
	dbg := func(tag string) {
		if os.Getenv("TDEBUG") != "" {
			fmt.Println(tag, r.p, len(d))
		}
	}
	dbg("name")
	pl.Difficulty = r.u8()
	r.skip(8)
	pl.Hair = r.i32()
	pl.HairDye = r.u8()
	if ver >= 283 {
		r.skip(1)
	}
	r.skip(2 + 1)
	pl.Style = r.u8()
	pl.Life, pl.MaxLife, pl.Mana, pl.MaxMana = r.i32(), r.i32(), r.i32(), r.i32()
	r.skip(1 + 1 + 1 + 1 + 6 + 1 + 4 + 4 + 4) // coeur de démon, torches x2, pain, 6 aegis, DD2, taxes, morts x2
	for i := 0; i < 7; i++ {
		pl.Colors[i] = [3]int{r.u8(), r.u8(), r.u8()}
	}
	dbg("colors")
	single := func() Slot {
		id, pf := r.i32(), r.u8()
		if id == 0 {
			return Slot{}
		}
		return Slot{ID: id, Stack: 1, Prefix: pf}
	}
	item := func() Slot {
		id, st, pf := r.i32(), r.i32(), r.u8()
		if id == 0 || st <= 0 {
			return Slot{}
		}
		return Slot{ID: id, Stack: st, Prefix: pf}
	}
	for i := 0; i < 3; i++ {
		pl.Armor[i] = single()
	}
	for i := 0; i < 7; i++ {
		pl.Acc[i] = single()
	}
	for i := 0; i < 3; i++ {
		pl.VArmor[i] = single()
	}
	for i := 0; i < 7; i++ {
		pl.VAcc[i] = single()
	}
	for i := 0; i < 3; i++ {
		pl.ArmorDye[i] = single().ID
	}
	for i := 0; i < 7; i++ {
		pl.AccDye[i] = single().ID
	}
	dbg("equip")
	// Les versions récentes insèrent des octets supplémentaires avant l'inventaire : on cherche le décalage
	// pour lequel les 58 emplacements (inventaire, pièces, munitions) sont tous plausibles.
	{
		valid := func(p int) (int, bool) {
			n := 0
			for i := 0; i < 58; i++ {
				o := p + i*10
				if o+10 > len(d) {
					return 0, false
				}
				id, st, pf, fv := int(int32(binary.LittleEndian.Uint32(d[o:]))), int(int32(binary.LittleEndian.Uint32(d[o+4:]))), int(d[o+8]), int(d[o+9])
				if id < 0 || id > 7000 || st < 0 || st > 100000 || pf > 120 || fv > 1 {
					return 0, false
				}
				if id == 0 && (st != 0 || pf != 0) {
					return 0, false
				}
				if id != 0 {
					n++
				}
			}
			return n, true
		}
		pref := 0
		if ver >= 300 {
			pref = 31
		}
		best, bestN := -1, -1
		for sft := 0; sft <= 80; sft++ {
			n, ok := valid(r.p + sft)
			if !ok {
				continue
			}
			if n > bestN || (n == bestN && sft == pref) {
				best, bestN = sft, n
			}
		}
		if best < 0 {
			return nil, fmt.Errorf("%s", T("inventaire du personnage PC illisible (format trop récent)", "PC character inventory unreadable (format too recent)"))
		}
		if best != 0 {
			pl.Notes = append(pl.Notes, fmt.Sprintf(T("Format PC récent (v%d) : l'équipement porté (armures, accessoires) n'a pas pu être vérifié, contrôlez-le en jeu.", "Recent PC format (v%d): worn equipment (armor, accessories) could not be verified, check it in game."), ver))
		}
		r.p += best
	}
	for i := 0; i < 50; i++ {
		s := item()
		r.skip(1)
		if i < 40 {
			pl.Inv[i] = s
		}
	}
	for i := 0; i < 4; i++ {
		pl.Coins[i] = item()
		r.skip(1)
	}
	for i := 0; i < 4; i++ {
		pl.Ammo[i] = item()
		r.skip(1)
	}
	dbg("ammo")
	r.skip(5 * 10) // animal, teintures, mine, monture, grappin
	for i := 0; i < 40; i++ {
		pl.Piggy[i] = item()
	}
	for i := 0; i < 40; i++ {
		pl.Safe[i] = item()
	}
	dbg("safe")
	r.skip(9 * 40)  // forge
	r.skip(10 * 40) // coffre du vide
	r.skip(1)
	dbg("vault")
	r.skip(8 * 44) // effets
	dbg("spawns")
	// La taille des blocs entre le coffre-fort et les points d'apparition varie selon la version : on cherche
	// le premier décalage où la liste de points d'apparition est cohérente (se termine par -1).
	type sp struct {
		x, y, id int
		name     string
	}
	tryList := func(p int) ([]sp, bool) {
		var out []sp
		rr := &lr{b: d, p: p}
		for k := 0; k < 200; k++ {
			if rr.p+4 > len(d) {
				return nil, false
			}
			x := rr.i32()
			if x == -1 {
				return out, true
			}
			if x <= 0 || rr.p+9 > len(d) {
				return nil, false
			}
			y, id := rr.i32(), rr.i32()
			if y <= 0 {
				return nil, false
			}
			n := rr.u8()
			if n == 0 || n > 40 || rr.p+n > len(d) {
				return nil, false
			}
			for _, c := range d[rr.p : rr.p+n] {
				if c < 32 || c > 126 {
					return nil, false
				}
			}
			out = append(out, sp{x, y, id, string(d[rr.p : rr.p+n])})
			rr.p += n
		}
		return nil, false
	}
	found := false
	for off := 0; off <= 160 && !found; off++ {
		if lst, ok := tryList(r.p + off); ok {
			found = true
			if len(lst) > 0 {
				pl.SpawnX, pl.SpawnY, pl.SpawnWorld, pl.SpawnName, pl.HasSpawn = lst[0].x, lst[0].y, lst[0].id, lst[0].name, true
			}
		}
	}
	if !found {
		pl.Notes = append(pl.Notes, T("Point d'apparition du personnage non retrouvé (format récent) : il sera à redéfinir en jeu.", "Character spawn point not found (recent format): it will need to be set again in game."))
	}
	pl.Male = styleIsMale(pl.Style)
	return pl, nil
}

func styleIsMale(s int) bool {
	switch s {
	case 0, 1, 2, 3, 8, 10:
		return true
	}
	return false
}
