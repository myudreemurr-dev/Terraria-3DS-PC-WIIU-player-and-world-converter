package main

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
)

// Options d'écriture d'un monde PC.
type PCWorldOpts struct {
	GameMode int    // 0 classique, 1 expert, 2 maître, 3 Journey
	GUID     []byte // 16 octets, nil = aléatoire
}

const pcWorldVersion = 279
const pcTileCount = 693

func tileLegal(t int) bool { return t < pcTileCount }

func writePCWorld(w *World, o PCWorldOpts) ([]byte, error) {
	N := w.W * w.H
	if len(w.T) != N {
		return nil, fmt.Errorf("tableau de tuiles incohérent")
	}
	guid := o.GUID
	if guid == nil {
		guid = make([]byte, 16)
		rand.Read(guid)
	}
	imp := make([]bool, pcTileCount)
	for t := range pcFI {
		if t < pcTileCount {
			imp[t] = true
		}
	}
	fi := func(t int) bool { return t >= 0 && t < pcTileCount && imp[t] }

	body := &bw{}
	ptr := []int{}
	// --- en-tête de format (le tableau de pointeurs est réécrit à la fin)
	body.i32(pcWorldVersion)
	body.WriteString("relogic")
	body.u8(2)
	body.i32(0) // révision
	body.i64(0) // favori
	body.Write(make([]byte, 46))
	body.u16(len(imp))
	for i := 0; i < len(imp); i += 8 {
		var b byte
		for k := 0; k < 8 && i+k < len(imp); k++ {
			if imp[i+k] {
				b |= 1 << uint(k)
			}
		}
		body.WriteByte(b)
	}
	ptr = append(ptr, body.Len())

	// --- en-tête du monde
	cnt := map[int]int{}
	for _, t := range w.T {
		if t >= 0 {
			cnt[int(t)]++
		}
	}
	pick := func(a, b int) int {
		if cnt[a] >= cnt[b] {
			return a
		}
		return b
	}
	body.str(w.Name)
	body.str("")
	body.Write(make([]byte, 8))
	body.Write(guid)
	body.i32(w.ID)
	body.i32(0)
	body.i32(w.W * 16)
	body.i32(0)
	body.i32(w.H * 16)
	body.i32(w.H)
	body.i32(w.W)
	body.i32(o.GameMode)
	for i := 0; i < 8; i++ { // drunk, getGood, tenth, dontStarve, notTheBees, remix, noTraps, zenith
		body.bool(false)
	}
	body.Write(make([]byte, 8)) // creationTime
	body.u8(0)                  // moonType
	for i := 0; i < 3; i++ {
		body.i32(w.W)
	}
	for i := 0; i < 4; i++ {
		body.i32(0)
	}
	for i := 0; i < 3; i++ {
		body.i32(w.W)
	}
	for i := 0; i < 4; i++ {
		body.i32(0)
	}
	body.i32(0)
	body.i32(0)
	body.i32(0)
	body.i32(w.SpawnX)
	body.i32(w.SpawnY)
	body.f64(float64(w.Surface))
	body.f64(float64(w.Rock))
	body.f64(w.Time)
	body.bool(w.Day)
	body.i32(w.Moon)
	body.bool(w.Blood)
	body.bool(false) // éclipse
	body.i32(w.DungeonX)
	body.i32(w.DungeonY)
	body.bool(w.Crimson)
	// boss: oeil, cerveau/ver, squelette, reine abeille, destructeur, jumeaux, prime, mech any, plantera
	for i := 0; i < 4; i++ {
		body.bool(w.Boss[i])
	}
	for i := 4; i < 8; i++ {
		body.bool(w.Boss[i])
	}
	body.bool(w.Boss[8])           // plantera
	body.bool(false)               // golem
	body.bool(w.Boss[0] || w.Hard) // roi slime (approximation)
	npcHas := func(ids ...int) bool {
		for _, n := range w.NPCs {
			for _, id := range ids {
				if n.Type == id {
					return true
				}
			}
		}
		return false
	}
	body.bool(npcHas(107)) // gobelin sauvé
	body.bool(npcHas(108)) // mage sauvé
	body.bool(npcHas(124)) // mécano sauvé
	for i := 0; i < 4; i++ {
		body.bool(false)
	}
	body.bool(w.Altars > 0) // orbe brisée
	body.bool(w.Altars > 0) // météorite
	body.u8(0)
	body.i32(w.Altars)
	body.bool(w.Hard)
	body.bool(false) // afterPartyOfDoom
	body.i32(0)
	body.i32(0)
	body.i32(0)
	body.f64(0)
	body.f64(0)
	body.u8(0)
	body.bool(false)
	body.i32(0)
	body.f32(0)
	body.i32(w.Ore[0])
	body.i32(w.Ore[1])
	body.i32(w.Ore[2])
	for i := 0; i < 8; i++ {
		body.u8(0)
	}
	body.i32(0)
	body.i16(0)
	body.f32(0)
	body.i32(0) // angler du jour
	body.bool(npcHas(369))
	body.i32(0)
	body.bool(npcHas(353))
	body.bool(npcHas(441))
	body.bool(false) // golfeur
	body.i32(0)
	body.i32(0)
	body.i16(688)
	for i := 0; i < 688; i++ {
		body.i32(0)
	}
	for i := 0; i < 19; i++ { // fastForward..downedChristmasTree (9) + tours(4)+actives(4)+lunar(1)
		body.bool(false)
	}
	// bool tempPartyManual/Genuine, cooldown, liste, sandstorm
	body.bool(false)
	body.bool(false)
	body.i32(0)
	body.i32(0)
	body.bool(false)
	body.i32(0)
	body.f32(0)
	body.f32(0)
	body.bool(npcHas(550))
	body.bool(false)
	body.bool(false)
	body.bool(false)
	for i := 0; i < 5; i++ {
		body.u8(0)
	}
	body.bool(false)
	body.i32(0)
	body.bool(false)
	body.bool(false)
	body.bool(false)
	body.i32(13)
	for i := 0; i < 13; i++ {
		body.i32(0)
	}
	body.bool(false)
	body.bool(false)
	body.i32(pick(7, 166))
	body.i32(pick(6, 167))
	body.i32(pick(9, 168))
	body.i32(pick(8, 169))
	for i := 0; i < 5; i++ {
		body.bool(false)
	}
	body.bool(false) // deerclops
	// débloquages (≥269)
	unl := []bool{false, npcHas(17), npcHas(38), npcHas(208), npcHas(207), false, npcHas(19), npcHas(18), false, false, false, false, false, false, false, false, false, false, false}
	for _, b := range unl {
		body.bool(b)
	}
	body.u8(0) // moondial
	ptr = append(ptr, body.Len())

	// --- tuiles
	same := func(a, b int) bool {
		if w.T[a] != w.T[b] || w.WL[a] != w.WL[b] || w.LQ[a] != w.LQ[b] || w.FL[a] != w.FL[b] {
			return false
		}
		if w.LQ[a] > 0 && w.LT[a] != w.LT[b] {
			return false
		}
		if w.T[a] >= 0 && fi(int(w.T[a])) && (w.FX[a] != w.FX[b] || w.FY[a] != w.FY[b]) {
			return false
		}
		return true
	}
	for x := 0; x < w.W; x++ {
		for y := 0; y < w.H; {
			i := x*w.H + y
			rle := 0
			y++
			for y < w.H && same(i, x*w.H+y) {
				if w.T[i] == 520 || w.T[i] == 423 {
					break
				}
				rle++
				y++
			}
			t := int(w.T[i])
			wall := int(w.WL[i])
			var f1, f2, f3 int
			if rle > 0 {
				if rle > 255 {
					f1 |= 128
				} else {
					f1 |= 64
				}
			}
			if t >= 0 {
				f1 |= 2
				if t > 255 {
					f1 |= 32
				}
			}
			if wall > 0 {
				f1 |= 4
			}
			if w.LQ[i] > 0 {
				f1 |= (int(w.LT[i]) + 1) << 3
			}
			fl := w.FL[i]
			if fl&flRed != 0 {
				f2 |= 2
			}
			if fl&flBlue != 0 {
				f2 |= 4
			}
			if fl&flGreen != 0 {
				f2 |= 8
			}
			if fl&flActuator != 0 {
				f3 |= 2
			}
			if f3 != 0 {
				body.u8(f1 | 1)
				body.u8(f2 | 1)
				body.u8(f3)
			} else if f2 != 0 {
				body.u8(f1 | 1)
				body.u8(f2)
			} else {
				body.u8(f1)
			}
			if f1&2 != 0 {
				if f1&32 != 0 {
					body.u16(t)
				} else {
					body.u8(t)
				}
				if fi(t) {
					body.i16(int(w.FX[i]))
					body.i16(int(w.FY[i]))
				}
			}
			if f1&4 != 0 {
				body.u8(wall)
			}
			if w.LQ[i] > 0 {
				body.u8(int(w.LQ[i]))
			}
			if rle > 255 {
				body.u16(rle)
			} else if rle > 0 {
				body.u8(rle)
			}
		}
	}
	ptr = append(ptr, body.Len())

	// --- coffres
	body.i16(len(w.Chests))
	body.i16(40)
	for _, c := range w.Chests {
		body.i32(c.X)
		body.i32(c.Y)
		if c.Name != "" {
			body.str(c.Name)
		} else {
			body.u8(0)
		}
		for _, it := range c.Items {
			if it.ID == 0 || it.Stack == 0 {
				body.i16(0)
			} else {
				body.i16(it.Stack)
				body.i32(legacyItem(it.ID))
				body.u8(it.Prefix)
			}
		}
	}
	ptr = append(ptr, body.Len())

	// --- panneaux
	body.i16(len(w.Signs))
	for _, s := range w.Signs {
		body.str(s.Text)
		body.i32(s.X)
		body.i32(s.Y)
	}
	ptr = append(ptr, body.Len())

	// --- PNJ
	body.i32(0)
	for k, n := range w.NPCs {
		body.bool(true)
		body.i32(n.Type)
		name := ""
		if k < len(w.Names) {
			name = w.Names[k]
		}
		body.str(name)
		body.f32(n.X)
		body.f32(n.Y)
		body.bool(n.Homeless)
		body.i32(n.HX)
		body.i32(n.HY)
		body.u8(1)
		body.i32(0)
	}
	body.bool(false)
	body.bool(false)
	ptr = append(ptr, body.Len())

	// --- entités de tuile (mannequins)
	var dolls [][2]int
	for x := 0; x < w.W; x++ {
		for y := 0; y < w.H; y++ {
			i := x*w.H + y
			if (w.T[i] == 269 || w.T[i] == 128) && w.FX[i] == 0 && w.FY[i] == 0 {
				dolls = append(dolls, [2]int{x, y})
			}
		}
	}
	body.i32(len(dolls))
	for id, d := range dolls {
		body.u8(3)
		body.i32(id)
		body.i16(d[0])
		body.i16(d[1])
		body.u8(0)
		body.u8(0)
	}
	ptr = append(ptr, body.Len())

	// --- plaques de pression, gestionnaire de ville, bestiaire
	body.i32(0)
	ptr = append(ptr, body.Len())
	body.i32(0)
	ptr = append(ptr, body.Len())
	body.i32(0)
	body.i32(0)
	body.i32(0)
	ptr = append(ptr, body.Len())

	// --- pouvoirs créatifs
	body.bool(true)
	body.i16(0)
	body.bool(false)
	body.bool(true)
	body.i16(8)
	body.f32(1)
	body.bool(true)
	body.i16(9)
	body.bool(false)
	body.bool(true)
	body.i16(10)
	body.bool(false)
	body.bool(true)
	body.i16(12)
	body.f32(0)
	body.bool(true)
	body.i16(13)
	body.bool(false)
	body.bool(false)
	ptr = append(ptr, body.Len())

	// --- pied de fichier
	body.bool(true)
	body.str(w.Name)
	body.i32(w.ID)

	out := body.Bytes()
	// tableau de pointeurs : on retire le dernier (fin du fichier) comme la bibliothèque, soit 11 valeurs
	ptr = ptr[:len(ptr)] // 11 sections avant le pied
	binary.LittleEndian.PutUint16(out[24:], uint16(len(ptr)))
	for i, p := range ptr {
		binary.LittleEndian.PutUint32(out[26+4*i:], uint32(p))
	}
	return out, nil
}
