package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

type Slot struct {
	ID     int // 0 = vide
	Stack  int
	Prefix int
}

type Chest struct {
	X, Y  int
	Name  string
	Items [40]Slot
}
type Sign struct {
	X, Y int
	Text string
}
type NPC struct {
	Type     int
	X, Y     float32
	Homeless bool
	HX, HY   int
}

// World : représentation intermédiaire d'un monde (tuiles indexées x*H+y).
type World struct {
	Platform string
	Name     string
	ID       int
	W, H     int
	SpawnX   int
	SpawnY   int
	Surface  int
	Rock     int
	Time     float64
	Day      bool
	Moon     int
	Blood    bool
	DungeonX int
	DungeonY int
	Crimson  bool
	Hard     bool
	Boss     [9]bool // oeil, cerveau/ver, squelette, reine abeille, destructeur, jumeaux, prime, any mech, plantera
	Altars   int
	Ore      [3]int
	Wiring   bool
	Mode     int            // mode de jeu PC (0..3)
	Stats    map[string]int // éléments PC non représentables ailleurs (pente, peinture...)
	WallHi   []uint8

	T, FX, FY      []int16
	WL, LQ, LT, FL []uint8

	Chests []Chest
	Signs  []Sign
	NPCs   []NPC
	Names  []string
	Notes  []string
}

const (
	flRed = 1 << iota
	flBlue
	flGreen
	flActuator
)

// legacyItem convertit les identifiants négatifs des vieux fichiers console vers les identifiants modernes.
func legacyItem(id int) int {
	switch {
	case id >= -18 && id <= -1:
		return 3522 + id
	case id >= -48 && id <= -25:
		return 3528 + id
	case id >= -24 && id <= -19:
		return 3745 - id
	}
	return id
}

func inflateAt(raw []byte, off int) ([]byte, error) {
	zr, err := zlib.NewReader(bytes.NewReader(raw[off:]))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(zr)
}

func looksWiiUWorld(raw []byte) bool {
	if len(raw) < 20 {
		return false
	}
	ver := int(int32(binary.BigEndian.Uint32(raw)))
	if ver < 1 || ver > 255 {
		return false
	}
	n := int(raw[8])
	if n == 0 || n > 40 || 9+n+2 > len(raw) {
		return false
	}
	return raw[9+n] == 0x78
}

func parseWiiUWorld(raw []byte) (w *World, err error) {
	defer func() {
		if r := recover(); r != nil {
			w, err = nil, fmt.Errorf(T("monde Wii U illisible: %v", "unreadable Wii U world: %v"), r)
		}
	}()
	if !looksWiiUWorld(raw) {
		return nil, errFormat
	}
	n := int(raw[8])
	name := string(raw[9 : 9+n])
	d, err := inflateAt(raw, 9+n)
	if err != nil {
		return nil, err
	}
	r := &br{b: d}
	w = &World{Platform: "Wii U", Name: name}
	w.ID = r.i32()
	r.i32() // horodatage
	r.i32() // droite (pixels)
	r.i16() // bas (pixels)
	w.H = r.i16()
	w.W = r.i16()
	if w.W < 100 || w.H < 100 || w.W*w.H > 40_000_000 {
		return nil, errFormat
	}
	w.SpawnX, w.SpawnY, w.Surface, w.Rock = r.i16(), r.i16(), r.i16(), r.i16()
	w.Time = float64(r.f32())
	w.Day = d[30] != 0
	w.Moon = int(d[31])
	w.Blood = d[32] != 0
	w.DungeonX = int(int16(binary.BigEndian.Uint16(d[35:])))
	w.DungeonY = int(int16(binary.BigEndian.Uint16(d[37:])))
	w.Crimson = d[39] != 0
	for i := 0; i < 9; i++ {
		w.Boss[i] = d[53+i] != 0
	}
	w.Altars = int(int32(binary.BigEndian.Uint32(d[75:])))
	for i := 0; i < 3; i++ {
		w.Ore[i] = int(int16(binary.BigEndian.Uint16(d[79+2*i:])))
	}
	w.Hard = d[85] != 0

	N := w.W * w.H
	w.T = make([]int16, N)
	for i := range w.T {
		w.T[i] = -1
	}
	w.FX, w.FY = make([]int16, N), make([]int16, N)
	w.WL, w.LQ, w.LT, w.FL = make([]uint8, N), make([]uint8, N), make([]uint8, N), make([]uint8, N)
	p, i := 123, 0
	for i < N {
		act := int(d[p])
		p++
		t := -1
		var fx, fy int16
		var wall int
		if act&1 != 0 {
			t = int(d[p])<<8 | int(d[p+1])
			p += 2
			if consoleFI(t) {
				fx = int16(binary.BigEndian.Uint16(d[p:]))
				fy = int16(binary.BigEndian.Uint16(d[p+2:]))
				p += 4
			}
			p++ // octet x2 (toujours 0)
			wall = int(d[p])
			p++
			if wall != 0 {
				p++
			}
		} else {
			wall = int(d[p])
			p++
			if wall != 0 {
				p++
			}
		}
		liq := d[p]
		p++
		var lt byte
		if liq != 0 {
			lt = d[p]
			p++
		}
		A := int(d[p])
		p++
		run := int(d[p])
		p++
		if run&0x80 != 0 {
			run = (run & 0x7f) | int(d[p])<<7
			p++
		}
		run++
		e := i + run
		if e > N {
			e = N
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
		if act&0x80 != 0 {
			fl |= flActuator
		}
		if fl&7 != 0 {
			w.Wiring = true
		}
		for k := i; k < e; k++ {
			w.T[k] = int16(t)
			w.FX[k], w.FY[k] = fx, fy
			w.WL[k] = uint8(wall)
			w.LQ[k], w.LT[k] = liq, lt
			w.FL[k] = fl
		}
		i = e
	}
	// queue : coffres, panneaux, PNJ, noms
	t := d[p:]
	q := 0
	for t[q] == 1 {
		c := Chest{X: int(t[q+1])<<8 | int(t[q+2]), Y: int(t[q+3])<<8 | int(t[q+4])}
		q += 5
		k := int(t[q])
		q++
		c.Name = string(t[q : q+k])
		q += k
		mb := int(t[q])
		q++
		mask := uint64(0)
		for b := 0; b < mb; b++ {
			mask |= uint64(t[q+b]) << (8 * b)
		}
		q += mb
		for s := 0; s < mb*8; s++ {
			if mask>>uint(s)&1 != 0 {
				st := int(t[q])<<8 | int(t[q+1])
				id := int(int16(binary.BigEndian.Uint16(t[q+2:])))
				pf := int(t[q+4])
				q += 5
				if s < 40 {
					c.Items[s] = Slot{ID: id, Stack: st, Prefix: pf}
				}
			}
		}
		w.Chests = append(w.Chests, c)
	}
	for t[q] == 0 {
		q++
	}
	for t[q] == 1 && t[q+5] == 1 && t[q+6] == 0 && t[q+7] == 0 && t[q+8] == 0 {
		s := Sign{X: int(t[q+1])<<8 | int(t[q+2]), Y: int(t[q+3])<<8 | int(t[q+4])}
		L := int(t[q+9])
		s.Text = string(t[q+10 : q+10+L])
		q += 10 + L
		w.Signs = append(w.Signs, s)
	}
	for t[q] == 1 {
		n := NPC{Type: int(t[q+1])<<8 | int(t[q+2])}
		n.X = math.Float32frombits(binary.BigEndian.Uint32(t[q+3:]))
		n.Y = math.Float32frombits(binary.BigEndian.Uint32(t[q+7:]))
		n.Homeless = t[q+11] != 0
		n.HX = int(t[q+12])<<8 | int(t[q+13])
		n.HY = int(t[q+14])<<8 | int(t[q+15])
		q += 16
		w.NPCs = append(w.NPCs, n)
	}
	q++
	for q < len(t) && t[q] != 0 {
		L := int(t[q])
		if q+1+L > len(t) {
			break
		}
		w.Names = append(w.Names, string(t[q+1:q+1+L]))
		q += 1 + L
	}
	return w, nil
}

// ---------------------------------------------------------------- joueur Wii U

type Player struct {
	Platform   string
	Name       string
	Difficulty int
	Hair       int
	HairDye    int
	Style      int // identifiant de style PC (0..11)
	Life       int
	MaxLife    int
	Mana       int
	MaxMana    int
	Colors     [7][3]int
	Armor      [3]Slot
	Acc        [7]Slot
	VArmor     [3]Slot
	VAcc       [7]Slot
	ArmorDye   [3]int
	AccDye     [7]int
	Inv        [50]Slot
	Coins      [4]Slot
	Ammo       [4]Slot
	Piggy      [40]Slot
	Safe       [40]Slot
	SpawnX     int
	SpawnY     int
	SpawnWorld int
	SpawnName  string
	HasSpawn   bool
	Male       bool
	Notes      []string
}

func looksWiiUPlayer(b []byte) bool {
	if len(b) < 130 || b[0] != 0 || b[1] < 1 || b[1] > 120 {
		return false
	}
	n := int(b[2])
	if n == 0 || n > 20 || 3+n+60 > len(b) {
		return false
	}
	for _, c := range b[3 : 3+n] {
		if c < 32 || c > 126 {
			return false
		}
	}
	return true
}

func parseWiiUPlayer(d []byte) (pl *Player, err error) {
	defer func() {
		if r := recover(); r != nil {
			pl, err = nil, fmt.Errorf(T("personnage Wii U illisible: %v", "unreadable Wii U character: %v"), r)
		}
	}()
	if !looksWiiUPlayer(d) {
		return nil, errFormat
	}
	pl = &Player{Platform: "Wii U"}
	n := int(d[2])
	pl.Name = string(d[3 : 3+n])
	p := 3 + n
	pl.Difficulty = int(d[p])
	pl.Hair = int(d[p+1])
	pl.HairDye = int(d[p+2])
	st := int(d[p+3])
	if st == 7 {
		st = 9 // robe féminine : ancien id 7 -> id moderne 9
	}
	pl.Style = st
	pl.Male = d[p+4] != 0
	p += 5
	pl.Life = int(int16(binary.BigEndian.Uint16(d[p:])))
	pl.MaxLife = int(int16(binary.BigEndian.Uint16(d[p+2:])))
	pl.Mana = int(int16(binary.BigEndian.Uint16(d[p+4:])))
	pl.MaxMana = int(int16(binary.BigEndian.Uint16(d[p+6:])))
	p += 8
	for i := 0; i < 7; i++ {
		for k := 0; k < 3; k++ {
			pl.Colors[i][k] = int(d[p])
			p++
		}
	}
	ent := func() Slot {
		id := int(d[p])<<8 | int(d[p+1])
		if id == 0 {
			p += 2
			return Slot{}
		}
		s := Slot{ID: id, Stack: 1, Prefix: int(d[p+2])}
		p += 3
		return s
	}
	var eq [16]Slot
	for i := range eq {
		eq[i] = ent()
	}
	copy(pl.Armor[:], eq[0:3])
	copy(pl.Acc[:5], eq[3:8])
	copy(pl.VArmor[:], eq[8:11])
	copy(pl.VAcc[:5], eq[11:16])
	nd := int(d[p])
	p++
	for i := 0; i < nd; i++ {
		id := int(d[p])<<8 | int(d[p+1])
		p += 2
		if i < 3 {
			pl.ArmorDye[i] = id
		} else if i-3 < 7 {
			pl.AccDye[i-3] = id
		}
	}
	slot := func() Slot {
		id := int(d[p])<<8 | int(d[p+1])
		if id == 0 {
			p += 2
			return Slot{}
		}
		s := Slot{ID: id, Stack: int(d[p+2])<<8 | int(d[p+3]), Prefix: int(d[p+4])}
		p += 5
		return s
	}
	for i := 0; i < 40; i++ {
		pl.Inv[i] = slot()
	}
	var coins [4]Slot
	for i := 0; i < 4; i++ {
		coins[i] = slot()
	}
	for _, c := range coins {
		switch c.ID {
		case 71:
			pl.Coins[0] = c
		case 72:
			pl.Coins[1] = c
		case 73:
			pl.Coins[2] = c
		case 74:
			pl.Coins[3] = c
		}
	}
	for i := 0; i < 4; i++ {
		pl.Ammo[i] = slot()
	}
	masked := func(dst []Slot) {
		mb := int(d[p])
		p++
		mask := uint64(0)
		for b := 0; b < mb; b++ {
			mask |= uint64(d[p+b]) << (8 * b)
		}
		p += mb
		for s := 0; s < mb*8; s++ {
			if mask>>uint(s)&1 != 0 {
				if s < len(dst) {
					dst[s] = Slot{Stack: int(d[p])<<8 | int(d[p+1]), ID: int(d[p+2])<<8 | int(d[p+3]), Prefix: int(d[p+4])}
				}
				p += 5
			}
		}
	}
	masked(pl.Piggy[:])
	masked(pl.Safe[:])
	if i := bytes.LastIndex(d, []byte{0x05, 'M'}); i > 8 {
		// point d'apparition : x(2) y(2) idMonde(4) nom
		for j := len(d) - 1; j > 8; j-- {
			ln := int(d[j])
			if ln > 0 && ln < 30 && j+1+ln+2 <= len(d) && d[j+1+ln] == 0xff && d[j+2+ln] == 0xff && j >= 8 {
				ok := true
				for _, c := range d[j+1 : j+1+ln] {
					if c < 32 || c > 126 {
						ok = false
					}
				}
				if ok {
					pl.SpawnWorld = int(int32(binary.BigEndian.Uint32(d[j-4:])))
					pl.SpawnY = int(int16(binary.BigEndian.Uint16(d[j-6:])))
					pl.SpawnX = int(int16(binary.BigEndian.Uint16(d[j-8:])))
					pl.SpawnName = string(d[j+1 : j+1+ln])
					pl.HasSpawn = true
					break
				}
			}
		}
		_ = i
	}
	return pl, nil
}
