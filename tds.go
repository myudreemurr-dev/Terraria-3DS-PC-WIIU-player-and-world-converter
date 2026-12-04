package main

import (
	"encoding/binary"
	"fmt"
	"sort"
)

func looks3DSWorld(raw []byte) (nameLen int, ok bool) {
	if len(raw) < 300 || le32(raw) != 67 {
		return 0, false
	}
	nl := le32(raw[8:])
	if nl <= 0 || nl > 40 || 12+2*nl+5 >= len(raw) {
		return 0, false
	}
	p := 12 + 2*nl + 1
	if le32(raw[p:]) != 26 || p+4+4*26+20 >= len(raw) {
		return 0, false
	}
	return nl, true
}

// parse3DSWorld lit un monde 3DS (version 67, little-endian).
func parse3DSWorld(raw []byte) (w *World, err error) {
	defer func() {
		if r := recover(); r != nil {
			w, err = nil, fmt.Errorf(T("monde 3DS illisible: %v", "unreadable 3DS world: %v"), r)
		}
	}()
	nl, ok := looks3DSWorld(raw)
	if !ok {
		return nil, errFormat
	}
	w = &World{Platform: "3DS", Name: utf16At(raw, 12, nl)}
	w.ID = le32(raw[4:])
	B := 12 + 2*nl + 1 + 4 + 4*26 // début du bloc d'en-tête (horodatage)
	h := raw[B:]
	w.H = int(int16(binary.LittleEndian.Uint16(h[14:])))
	w.W = int(int16(binary.LittleEndian.Uint16(h[16:])))
	if w.W < 100 || w.H < 100 || w.W*w.H > 10_000_000 {
		return nil, errFormat
	}
	i16 := func(o int) int { return int(int16(binary.LittleEndian.Uint16(h[o:]))) }
	w.SpawnX, w.SpawnY, w.Surface, w.Rock = i16(18), i16(20), i16(22), i16(24)
	w.Time = float64(f32le(h[28:]))
	w.Day = h[32] != 0
	w.Moon = int(h[33]) & 7
	w.Blood = h[34] != 0
	w.Ore = [3]int{107, 108, 111}

	N := w.W * w.H
	w.T = make([]int16, N)
	for i := range w.T {
		w.T[i] = -1
	}
	w.FX, w.FY = make([]int16, N), make([]int16, N)
	w.WL, w.LQ, w.LT, w.FL = make([]uint8, N), make([]uint8, N), make([]uint8, N), make([]uint8, N)
	p := B + 146 // 283 dans le fichier de référence
	for x := 0; x < w.W; x++ {
		y := 0
		for y < w.H {
			act := int(raw[p])
			p++
			t := -1
			var fx, fy int16
			if act&1 != 0 {
				t = int(raw[p])
				p += 2 // type + octet x1
				if consoleFI(t) {
					fx = int16(binary.LittleEndian.Uint16(raw[p:]))
					fy = int16(binary.LittleEndian.Uint16(raw[p+2:]))
					p += 4
				}
			}
			wall := raw[p]
			p++
			liq := raw[p]
			p++
			var lt byte
			if liq != 0 {
				lt = raw[p]
				p++
			}
			A := int(raw[p])
			p += 2 // A et B (B = bruit d'exécution)
			run := int(raw[p])
			p++
			if run&0x80 != 0 {
				run = (run & 0x7f) | int(raw[p])<<7
				p++
			}
			run++
			e := y + run
			if e > w.H {
				return nil, fmt.Errorf(T("colonne %d dépasse (%d)", "column %d overflows (%d)"), x, e)
			}
			var fl uint8
			if A&16 != 0 {
				fl |= flRed
			}
			if A&32 != 0 {
				fl |= flBlue
			}
			if A&64 != 0 {
				fl |= flGreen
			}
			if fl != 0 {
				w.Wiring = true
			}
			for k := y; k < e; k++ {
				i := x*w.H + k
				w.T[i], w.FX[i], w.FY[i] = int16(t), fx, fy
				w.WL[i], w.LQ[i], w.LT[i], w.FL[i] = wall, liq, lt, fl
			}
			y = e
		}
	}
	t := raw[p:]
	q := 4 // marqueur 0x162e
	for t[q] == 1 {
		c := Chest{X: int(int16(binary.LittleEndian.Uint16(t[q+1:]))), Y: int(int16(binary.LittleEndian.Uint16(t[q+3:])))}
		q += 5
		mb := int(t[q])
		q++
		var mask uint64
		for b := 0; b < mb; b++ {
			mask |= uint64(t[q+b]) << (8 * b)
		}
		q += mb
		for s := 0; s < mb*8; s++ {
			if mask>>uint(s)&1 != 0 {
				st := int(int16(binary.LittleEndian.Uint16(t[q:])))
				id := int(int16(binary.LittleEndian.Uint16(t[q+2:])))
				pf := int(t[q+4])
				q += 5
				if s < 40 {
					if id > pcMaxItemID {
						w.Notes = append(w.Notes, fmt.Sprintf(T("coffre (%d,%d) : objet %d inexistant sur PC, retiré", "chest (%d,%d): item %d does not exist on PC, removed"), c.X, c.Y, id))
						continue
					}
					c.Items[s] = Slot{ID: id, Stack: st, Prefix: pf}
				}
			}
		}
		w.Chests = append(w.Chests, c)
	}
	// panneaux : après le bloc de zéros, premier 01 suivi de coordonnées de panneau
	for r := q; r < len(t)-12; r++ {
		if t[r] == 1 && t[r+5] == 1 {
			x := int(int16(binary.LittleEndian.Uint16(t[r+1:])))
			y := int(int16(binary.LittleEndian.Uint16(t[r+3:])))
			L := le32(t[r+6:])
			if x > 0 && x < w.W && y > 0 && y < w.H && L > 0 && L < 1000 && r+10+2*L <= len(t) {
				tt := w.T[x*w.H+y]
				if tt == 55 || tt == 85 || tt == 425 || tt == 573 {
					for t[r] == 1 && t[r+5] == 1 {
						x = int(int16(binary.LittleEndian.Uint16(t[r+1:])))
						y = int(int16(binary.LittleEndian.Uint16(t[r+3:])))
						L = le32(t[r+6:])
						if L <= 0 || L > 1000 || r+10+2*L > len(t) {
							break
						}
						w.Signs = append(w.Signs, Sign{X: x, Y: y, Text: utf16At(t, r+10, L)})
						r += 10 + 2*L
					}
					break
				}
			}
		}
	}
	// type de monde, mode difficile, donjon : déduits des tuiles (les drapeaux de l'en-tête 3DS ne sont pas décodés)
	cnt := map[int16]int{}
	var sx, sy []int
	for i, v := range w.T {
		if v >= 0 {
			cnt[v]++
			if v == 41 || v == 43 || v == 44 {
				sx = append(sx, i/w.H)
				sy = append(sy, i%w.H)
			}
		}
	}
	w.Crimson = cnt[203]+cnt[199] > cnt[25]+cnt[23]
	w.Hard = cnt[107]+cnt[108]+cnt[111]+cnt[221]+cnt[222]+cnt[223] > 0
	if len(sx) > 0 {
		sort.Ints(sx)
		sort.Ints(sy)
		w.DungeonX, w.DungeonY = sx[len(sx)/2], sy[len(sy)/2]
	}
	w.Notes = append(w.Notes,
		T("PNJ : la section PNJ du format 3DS n'est pas décodée, ils ne sont pas transférés (ils réapparaîtront dans les maisons valides).", "NPCs: the 3DS NPC section is not decoded, so they are not transferred (they will respawn in valid houses)."),
		T("Boss vaincus / PNJ sauvés : non lus dans l'en-tête 3DS, remis à « non » (aucun effet sur les constructions).", "Defeated bosses / rescued NPCs: not read from the 3DS header, reset to \"no\" (no effect on buildings)."),
		T("Position du donjon estimée d'après les briques.", "Dungeon position estimated from its bricks."))
	return w, nil
}

// parse3DSPlayer : lecture PARTIELLE d'un personnage 3DS (.p), disposition déduite de 3 fichiers :
//
//	[0] i16 compteur ; [2] i32 longueur du nom n ; [6] nom UTF-16 (n caractères)
//	puis, avec b = 6+2n : [b] i16 (coiffure, supposé) ; [b+2] vie ; [b+4] vie max ; [b+6] mana ; [b+8] mana max ;
//	[b+10] 7 couleurs RGB (ordre supposé = PC) ; [b+31] équipement : entrées de 3 octets (id i16 + préfixe),
//	armure tête/torse/jambes puis accessoires ; [b+70] 40 cases d'inventaire de 5 octets (id i16, quantité i16, préfixe).
func parse3DSPlayer(raw []byte) (pl *Player, err error) {
	defer func() {
		if r := recover(); r != nil {
			pl, err = nil, fmt.Errorf(T("personnage 3DS illisible: %v", "unreadable 3DS character: %v"), r)
		}
	}()
	if len(raw) < 300 || raw[1] != 0 || raw[3] != 0 || raw[4] != 0 || raw[5] != 0 || raw[0] >= 100 {
		return nil, errFormat
	}
	n := int(raw[2])
	if n < 1 || n > 20 {
		return nil, errFormat
	}
	name := utf16At(raw, 6, n)
	if len(name) == 0 {
		return nil, errFormat
	}
	for _, r := range name {
		if r < 32 {
			return nil, errFormat
		}
	}
	b := 6 + 2*n
	i16 := func(o int) int { return int(int16(binary.LittleEndian.Uint16(raw[o:]))) }
	pl = &Player{Platform: "3DS", Name: name, Hair: i16(b), Life: i16(b + 2), MaxLife: i16(b + 4), Mana: i16(b + 6), MaxMana: i16(b + 8)}
	if pl.Hair < 0 || pl.Hair > 163 {
		pl.Hair = 0
	}
	if pl.MaxLife < 20 || pl.MaxLife > 600 || pl.MaxMana < 0 || pl.MaxMana > 400 {
		return nil, errFormat
	}
	for i := 0; i < 7; i++ {
		for k := 0; k < 3; k++ {
			pl.Colors[i][k] = int(raw[b+10+3*i+k])
		}
	}
	eq := func(i int) Slot {
		o := b + 31 + 3*i
		id := i16(o)
		if id == 0 {
			return Slot{}
		}
		return Slot{ID: id, Stack: 1, Prefix: int(raw[o+2])}
	}
	for i := 0; i < 3; i++ {
		pl.Armor[i] = eq(i)
	}
	for i := 0; i < 5; i++ {
		pl.Acc[i] = eq(3 + i)
	}
	for i := 0; i < 40; i++ {
		o := b + 70 + 5*i
		id := i16(o)
		st := i16(o + 2)
		if id == 0 || st <= 0 {
			continue
		}
		pl.Inv[i] = Slot{ID: id, Stack: st, Prefix: int(raw[o+4])}
	}
	pl.Notes = []string{
		T("Lus : nom, vie/mana, couleurs et coiffure (ordre/numérotation supposés, à vérifier chez le coiffeur), armure, 5 accessoires, 40 cases d'inventaire.", "Read: name, life/mana, colours and hair (order/numbering assumed, check at the stylist), armor, 5 accessories, 40 inventory slots."),
		T("NON lus (valeurs par défaut) : difficulté, objets cosmétiques et teintures, pièces, munitions, tirelire/coffre-fort.", "NOT read (defaults used): difficulty, vanity items and dyes, coins, ammo, piggy bank/safe."),
	}
	return pl, nil
}
