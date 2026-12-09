package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"math"
)

// Limites conservatrices de la Wii U (ids connus dans les fichiers d'exemple ; non vérifiées au-delà).
const (
	wiiuMaxItem = 3549
	wiiuMaxTile = 338
	wiiuMaxWall = 97
)

type WorldReport struct {
	Lost  []string
	Notes []string
}

type wbuf struct{ bytes.Buffer }

func (b *wbuf) u8(v int)  { b.WriteByte(byte(v)) }
func (b *wbuf) u16(v int) { b.WriteByte(byte(v >> 8)); b.WriteByte(byte(v)) }
func (b *wbuf) i32(v int) {
	var x [4]byte
	binary.BigEndian.PutUint32(x[:], uint32(int32(v)))
	b.Write(x[:])
}
func (b *wbuf) f32(v float32) {
	var x [4]byte
	binary.BigEndian.PutUint32(x[:], math.Float32bits(v))
	b.Write(x[:])
}

func clampName(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// wiiuItemOK : l'objet existe-t-il sur Wii U (ids modernes uniquement) ?
func wiiuItemOK(id int) bool { return (id > 0 && id <= wiiuMaxItem) || (id < 0 && id >= -48) }

func writeWiiUWorld(w *World, rep *WorldReport) ([]byte, error) {
	if w.W > 8400 || w.H > 2400 || w.W < 100 || w.H < 100 {
		return nil, fmt.Errorf(T("taille de monde %d×%d non gérée", "world size %d×%d not supported"), w.W, w.H)
	}
	d := &wbuf{}
	h := append([]byte(nil), wiiuWorldHeaderTmpl...)
	put32 := func(o, v int) { binary.BigEndian.PutUint32(h[o:], uint32(int32(v))) }
	put16 := func(o, v int) { binary.BigEndian.PutUint16(h[o:], uint16(int16(v))) }
	put32(0, w.ID)
	put32(8, w.W*16)
	put16(12, w.H*16)
	put16(14, w.H)
	put16(16, w.W)
	put16(18, w.SpawnX)
	put16(20, w.SpawnY)
	put16(22, w.Surface)
	put16(24, w.Rock)
	put32(26, int(math.Float32bits(float32(w.Time))))
	b := func(v bool) byte {
		if v {
			return 1
		}
		return 0
	}
	h[30], h[31], h[32] = b(w.Day), byte(w.Moon), b(w.Blood)
	put16(35, w.DungeonX)
	put16(37, w.DungeonY)
	h[39] = b(w.Crimson)
	for i := 0; i < 9; i++ {
		h[53+i] = b(w.Boss[i])
	}
	put32(75, w.Altars)
	for i := 0; i < 3; i++ {
		put16(79+2*i, w.Ore[i])
	}
	h[85] = b(w.Hard)
	d.Write(h)

	// --- tuiles
	N := w.W * w.H
	lostT, lostW, shim := 0, 0, 0
	type rec struct {
		t       int
		fx, fy  int
		wall    int
		liq, lt int
		a, act  int
	}
	get := func(i int) rec {
		r := rec{t: int(w.T[i]), fx: int(w.FX[i]), fy: int(w.FY[i]), wall: int(w.WL[i]), liq: int(w.LQ[i]), lt: int(w.LT[i])}
		if r.t > wiiuMaxTile {
			r.t, lostT = -1, lostT+1
		}
		if r.wall > wiiuMaxWall {
			r.wall, lostW = 0, lostW+1
		}
		if r.lt == 3 && r.liq != 0 {
			r.lt = 1 // shimmer -> lave
			shim++
		} else if r.lt > 2 {
			r.lt = 0
		}
		if r.t < 0 {
			r.fx, r.fy = 0, 0
		} else if !consoleFI(r.t) {
			r.fx, r.fy = 0, 0
		}
		f := w.FL[i]
		if f&flRed != 0 {
			r.a |= 16
		}
		if f&flBlue != 0 {
			r.a |= 32
		}
		if f&flGreen != 0 {
			r.a |= 64
		}
		if f&flActuator != 0 {
			r.act |= 0x80
		}
		return r
	}
	i := 0
	for i < N {
		r := get(i)
		run := 1
		for i+run < N && run < 32767 && get(i+run) == r {
			run++
		}
		a := r.act
		if r.t >= 0 {
			a |= 1
		}
		d.u8(a)
		if r.t >= 0 {
			d.u16(r.t)
			if consoleFI(r.t) {
				d.u16(r.fx)
				d.u16(r.fy)
			}
			d.u8(0)
		}
		d.u8(r.wall)
		if r.wall != 0 {
			d.u8(0)
		}
		d.u8(r.liq)
		if r.liq != 0 {
			d.u8(r.lt)
		}
		d.u8(r.a)
		if run-1 < 0x80 {
			d.u8(run - 1)
		} else {
			d.u8(0x80 | (run-1)&0x7f)
			d.u8((run - 1) >> 7)
		}
		i += run
	}
	if rep != nil {
		if shim > 0 {
			rep.Notes = append(rep.Notes, fmt.Sprintf(T("Le shimmer n'existe pas sur Wii U : %d cases de shimmer sont devenues de la LAVE.", "Shimmer does not exist on Wii U: %d shimmer cells became LAVA."), shim))
		}
		if lostT > 0 {
			rep.Lost = append(rep.Lost, fmt.Sprintf(T("%d blocs absents de la Wii U (remplacés par du vide)", "%d tiles that do not exist on Wii U (replaced by air)"), lostT))
		}
		if lostW > 0 {
			rep.Lost = append(rep.Lost, fmt.Sprintf(T("%d murs absents de la Wii U (retirés)", "%d walls that do not exist on Wii U (removed)"), lostW))
		}
		for k, label := range map[string][2]string{
			"slope":     {"blocs inclinés / demi-blocs (devenus des blocs entiers)", "sloped / half blocks (become full blocks)"},
			"paint":     {"éléments peints (peinture retirée)", "painted elements (paint removed)"},
			"yellow":    {"fils jaunes (retirés)", "yellow wires (removed)"},
			"invisible": {"blocs invisibles / fantômes (devenus visibles)", "invisible blocks (become visible)"},
			"wallhi":    {"murs très récents (retirés)", "very recent walls (removed)"},
		} {
			if n := w.Stats[k]; n > 0 {
				rep.Lost = append(rep.Lost, fmt.Sprintf("%d %s", n, T(label[0], label[1])))
			}
		}
	}
	// --- coffres
	nc := 0
	for _, c := range w.Chests {
		if nc >= 1000 {
			break
		}
		nc++
		d.u8(1)
		d.u16(c.X)
		d.u16(c.Y)
		nm := clampName(c.Name, 20)
		d.u8(len(nm))
		d.WriteString(nm)
		d.u8(5)
		var mask uint64
		var items wbuf
		for s := 0; s < 40; s++ {
			it := c.Items[s]
			if it.ID == 0 || it.Stack <= 0 {
				continue
			}
			id := it.ID
			if !wiiuItemOK(id) {
				if rep != nil {
					rep.Lost = append(rep.Lost, fmt.Sprintf(T("coffre (%d,%d) : objet %d absent de la Wii U", "chest (%d,%d): item %d does not exist on Wii U"), c.X, c.Y, id))
				}
				continue
			}
			mask |= 1 << uint(s)
			items.u16(it.Stack)
			items.u16(id)
			items.u8(it.Prefix)
		}
		for k := 0; k < 5; k++ {
			d.u8(int(mask >> (8 * uint(k)) & 0xff))
		}
		d.Write(items.Bytes())
	}
	ns := len(w.Signs)
	if ns > 1000 {
		ns = 1000
	}
	for k := 0; k < (1000-nc)+(1000-ns); k++ {
		d.u8(0)
	}
	for _, s := range w.Signs[:ns] {
		d.u8(1)
		d.u16(s.X)
		d.u16(s.Y)
		d.Write([]byte{1, 0, 0, 0})
		tx := clampName(s.Text, 255)
		d.u8(len(tx))
		d.WriteString(tx)
	}
	nn := 0
	for k, n := range w.NPCs {
		if k >= 200 || n.Type < 0 || n.Type > 369 {
			continue
		}
		nn++
		d.u8(1)
		d.u16(n.Type)
		d.f32(n.X)
		d.f32(n.Y)
		if n.Homeless {
			d.u8(1)
		} else {
			d.u8(0)
		}
		d.u16(n.HX)
		d.u16(n.HY)
	}
	d.u8(0)
	for _, nm := range w.Names {
		nm = clampName(nm, 30)
		d.u8(len(nm))
		d.WriteString(nm)
	}
	d.Write(wiiuWorldFooterTmpl)

	var zc bytes.Buffer
	zw := zlib.NewWriter(&zc)
	zw.Write(d.Bytes())
	zw.Close()
	out := &wbuf{}
	out.i32(69)
	out.i32(0)
	nm := clampName(w.Name, 20)
	out.u8(len(nm))
	out.WriteString(nm)
	out.Write(zc.Bytes())
	return out.Bytes(), nil
}

// writeWiiUPlayer écrit un personnage au format Wii U. Les blocs non décodés viennent d'un modèle réel.
func writeWiiUPlayer(p *Player, rep *PlayerReport) ([]byte, error) {
	d := &wbuf{}
	nm := clampName(p.Name, 20)
	if nm == "" {
		return nil, fmt.Errorf("%s", T("nom de personnage vide", "empty character name"))
	}
	d.u8(0)
	d.u8(21)
	d.u8(len(nm))
	d.WriteString(nm)
	diff := p.Difficulty
	if diff > 2 {
		diff = 0
		if rep != nil {
			rep.Notes = append(rep.Notes, T("Mode Voyage inexistant sur Wii U : personnage converti en difficulté Classique (Soft).", "Journey mode does not exist on Wii U: character converted to Classic (softcore)."))
		}
	}
	d.u8(diff)
	hair := p.Hair
	if hair > 50 || hair < 0 {
		hair = 0
		if rep != nil {
			rep.Notes = append(rep.Notes, T("Coiffure absente de la Wii U : remplacée par la coiffure 0.", "Hairstyle does not exist on Wii U: replaced by hairstyle 0."))
		}
	}
	d.u8(hair)
	d.u8(p.HairDye)
	st := p.Style
	if st == 9 {
		st = 7
	}
	d.u8(st)
	if p.Male {
		d.u8(1)
	} else {
		d.u8(0)
	}
	d.u16(p.Life)
	d.u16(p.MaxLife)
	d.u16(p.Mana)
	d.u16(p.MaxMana)
	for i := 0; i < 7; i++ {
		for k := 0; k < 3; k++ {
			d.u8(p.Colors[i][k])
		}
	}
	lost := func(what string, id int) {
		if rep != nil {
			rep.Lost = append(rep.Lost, fmt.Sprintf(T("%s : objet %d absent de la Wii U", "%s: item %d does not exist on Wii U"), what, id))
		}
	}
	pref := func(v int) int {
		if v < 0 || v > 83 {
			return 0
		}
		return v
	}
	ent := func(s Slot, what string) {
		if s.ID == 0 {
			d.u16(0)
			return
		}
		if !wiiuItemOK(s.ID) {
			lost(what, s.ID)
			d.u16(0)
			return
		}
		d.u16(s.ID)
		d.u8(pref(s.Prefix))
	}
	for i := 0; i < 3; i++ {
		ent(p.Armor[i], T("armure", "armor"))
	}
	for i := 0; i < 5; i++ {
		ent(p.Acc[i], T("accessoire", "accessory"))
	}
	for i := 5; i < 7; i++ {
		if p.Acc[i].ID != 0 && rep != nil {
			rep.Lost = append(rep.Lost, T("accessoire en emplacement 6/7 (la Wii U n'a que 5 emplacements) : objet ", "accessory in slot 6/7 (Wii U has only 5 slots): item ")+itoa(p.Acc[i].ID))
		}
	}
	for i := 0; i < 3; i++ {
		ent(p.VArmor[i], T("vanité", "vanity"))
	}
	for i := 0; i < 5; i++ {
		ent(p.VAcc[i], T("vanité", "vanity"))
	}
	d.u8(8)
	for i := 0; i < 3; i++ {
		d.u16(p.ArmorDye[i])
	}
	for i := 0; i < 5; i++ {
		d.u16(p.AccDye[i])
	}
	slot := func(s Slot, what string) {
		if s.ID == 0 || s.Stack <= 0 {
			d.u16(0)
			return
		}
		if !wiiuItemOK(s.ID) {
			lost(what, s.ID)
			d.u16(0)
			return
		}
		d.u16(s.ID)
		d.u16(s.Stack)
		d.u8(pref(s.Prefix))
	}
	_ = slot
	// emplacement : id(2) puis, si non nul, quantité(2) + préfixe ; l'ordre réel est id, quantité, préfixe
	for i := 0; i < 40; i++ {
		slot(p.Inv[i], T("inventaire", "inventory"))
	}
	for _, i := range []int{1, 0, 2, 3} { // ordre observé dans un personnage Wii U réel
		slot(p.Coins[i], T("pièces", "coins"))
	}
	for i := 0; i < 4; i++ {
		slot(p.Ammo[i], T("munitions", "ammo"))
	}
	masked := func(src [40]Slot, what string) {
		d.u8(5)
		var mask uint64
		var it wbuf
		for s := 0; s < 40; s++ {
			x := src[s]
			if x.ID == 0 || x.Stack <= 0 {
				continue
			}
			if !wiiuItemOK(x.ID) {
				lost(what, x.ID)
				continue
			}
			mask |= 1 << uint(s)
			it.u16(x.Stack)
			it.u16(x.ID)
			it.u8(pref(x.Prefix))
		}
		for k := 0; k < 5; k++ {
			d.u8(int(mask >> (8 * uint(k)) & 0xff))
		}
		d.Write(it.Bytes())
	}
	masked(p.Piggy, T("tirelire", "piggy bank"))
	masked(p.Safe, T("coffre-fort", "safe"))
	d.Write(wiiuPlayerUnknownTmpl)
	if p.HasSpawn {
		d.u16(p.SpawnX)
		d.u16(p.SpawnY)
		d.i32(p.SpawnWorld)
		sn := clampName(p.SpawnName, 40)
		d.u8(len(sn))
		d.WriteString(sn)
	}
	d.Write(wiiuPlayerTailTmpl)
	return d.Bytes(), nil
}
