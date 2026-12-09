package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"os"
	"sort"
)

// Moteur d'édition des tuiles EN PLACE : seuls le type de bloc et le type de mur changent, tous les autres bits
// (fils, liquides, bits inconnus de la console) et la queue du fichier (coffres, panneaux, PNJ…) sont conservés.

// TileFn : nouveau type d'un bloc (-1 = retirer le bloc). WallFn : nouveau type d'un mur.
type TileFn func(t, x, y int) int
type WallFn func(w, x, y int) int

type EditStats struct {
	Tiles   map[int]int // ancien type -> nombre de cellules modifiées
	Walls   map[int]int
	Removed int
}

func newStats() *EditStats { return &EditStats{Tiles: map[int]int{}, Walls: map[int]int{}} }

func (s *EditStats) Total() int {
	n := 0
	for _, v := range s.Tiles {
		n += v
	}
	for _, v := range s.Walls {
		n += v
	}
	return n
}

// ---- cartes de conversion -------------------------------------------------

const (
	KindPure = iota
	KindCorruption
	KindCrimson
	KindHallow
)

var evilTiles = map[int]bool{}

func init() {
	for _, t := range []int{23, 25, 112, 163, 398, 400, 199, 203, 234, 200, 399, 401, 109, 117, 116, 164, 402, 403,
		24, 32, 352, 110, 113, 115, 201, 205} {
		evilTiles[t] = true
	}
}

// pureOf : équivalent « pur » d'un bloc maléfique (ou même type s'il ne l'est pas). -1 = retirer (plantes, vignes).
func pureOf(t int) int {
	switch t {
	case 25, 203, 117:
		return 1
	case 23, 199, 109:
		return 2
	case 112, 234, 116:
		return 53
	case 163, 200, 164:
		return 161
	case 398, 399, 402:
		return 397
	case 400, 401, 403:
		return 396
	case 24, 32, 352, 110, 113, 115, 201, 205:
		return -1
	}
	return t
}

var evilOf = [4]map[int]int{
	KindCorruption: {1: 25, 2: 23, 53: 112, 161: 163, 397: 398, 396: 400},
	KindCrimson:    {1: 203, 2: 199, 53: 234, 161: 200, 397: 399, 396: 401},
	KindHallow:     {1: 117, 2: 109, 53: 116, 161: 164, 397: 402, 396: 403},
}

func pureWall(w int) int {
	switch w {
	case 3, 83:
		return 1
	case 69, 70, 81:
		return 2
	}
	return w
}

// blobHash : décision déterministe par blocs de 12×12 pour que les zones soient d'un seul tenant.
func blobHash(x, y int) int {
	h := uint32(x/12)*73856093 ^ uint32(y/12)*19349663
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return int(h % 100)
}

// terraform : kind = KindPure pour purifier, sinon convertit d'abord en pur puis applique le type demandé
// sur pct % de la surface (par zones).
func terraform(kind, pct int, avail func(t int) bool) (TileFn, WallFn) {
	tf := func(t, x, y int) int {
		p := pureOf(t)
		if kind == KindPure || p < 0 {
			return p
		}
		if blobHash(x, y) < pct {
			if e, ok := evilOf[kind][p]; ok && avail(e) {
				return e
			}
		}
		return p
	}
	wf := func(w, x, y int) int { return pureWall(w) }
	return tf, wf
}

// ---- Wii U ----------------------------------------------------------------

func putRun(b *bytes.Buffer, run int) {
	run--
	if run < 0x80 {
		b.WriteByte(byte(run))
	} else {
		b.WriteByte(byte(0x80 | run&0x7f))
		b.WriteByte(byte(run >> 7))
	}
}

func editWiiU(raw []byte, tf TileFn, wf WallFn) ([]byte, *EditStats, error) {
	if !looksWiiUWorld(raw) {
		return nil, nil, errFormat
	}
	n := int(raw[8])
	d, err := inflateAt(raw, 9+n)
	if err != nil {
		return nil, nil, err
	}
	H, W := int(d[14])<<8|int(d[15]), int(d[16])<<8|int(d[17])
	if W < 100 || H < 100 {
		return nil, nil, errFormat
	}
	N := W * H
	st := newStats()
	var out bytes.Buffer
	out.Write(d[:123])
	p, i := 123, 0
	for i < N {
		act := int(d[p])
		p++
		t := -1
		var fi []byte
		var x2 byte
		if act&1 != 0 {
			t = int(d[p])<<8 | int(d[p+1])
			p += 2
			if consoleFI(t) {
				fi = d[p : p+4]
				p += 4
			}
			x2 = d[p]
			p++
		}
		wall := int(d[p])
		p++
		var wex byte
		if wall != 0 {
			wex = d[p]
			p++
		}
		liq := d[p]
		p++
		var lt byte
		if liq != 0 {
			lt = d[p]
			p++
		}
		A := d[p]
		p++
		run := int(d[p])
		p++
		if run&0x80 != 0 {
			run = (run & 0x7f) | int(d[p])<<7
			p++
		}
		run++
		emit := func(nt, nw, cnt int) {
			a := act &^ 1
			if nt >= 0 {
				a |= 1
			}
			out.WriteByte(byte(a))
			if nt >= 0 {
				out.WriteByte(byte(nt >> 8))
				out.WriteByte(byte(nt))
				if consoleFI(nt) {
					if fi != nil && consoleFI(t) {
						out.Write(fi)
					} else {
						out.Write([]byte{0, 0, 0, 0})
					}
				}
				out.WriteByte(x2)
			}
			out.WriteByte(byte(nw))
			if nw != 0 {
				out.WriteByte(wex)
			}
			out.WriteByte(liq)
			if liq != 0 {
				out.WriteByte(lt)
			}
			out.WriteByte(A)
			putRun(&out, cnt)
		}
		splitCells(i, H, run, t, wall, tf, wf, st, emit)
		i += run
	}
	out.Write(d[p:])
	var zc bytes.Buffer
	zw := zlib.NewWriter(&zc)
	zw.Write(out.Bytes())
	zw.Close()
	res := append(append([]byte(nil), raw[:9+n]...), zc.Bytes()...)
	if _, err := parseWiiUWorld(res); err != nil {
		return nil, nil, fmt.Errorf(T("contrôle de relecture échoué : %v", "re-read check failed: %v"), err)
	}
	return res, st, nil
}

// splitCells applique tf/wf cellule par cellule et émet des enregistrements pour chaque sous-série identique.
func splitCells(i0, H, run, t, wall int, tf TileFn, wf WallFn, st *EditStats, emit func(nt, nw, cnt int)) {
	curT, curW, cnt := 0, 0, 0
	for k := 0; k < run; k++ {
		i := i0 + k
		x, y := i/H, i%H
		nt, nw := t, wall
		if t >= 0 {
			nt = tf(t, x, y)
			if nt != t {
				st.Tiles[t]++
				if nt < 0 {
					st.Removed++
				}
			}
		}
		if wall != 0 {
			nw = wf(wall, x, y)
			if nw != wall {
				st.Walls[wall]++
			}
		}
		if cnt > 0 && (nt != curT || nw != curW) {
			emit(curT, curW, cnt)
			cnt = 0
		}
		curT, curW = nt, nw
		cnt++
	}
	if cnt > 0 {
		emit(curT, curW, cnt)
	}
}

// ---- 3DS ------------------------------------------------------------------

func edit3DS(raw []byte, tf TileFn, wf WallFn) ([]byte, *EditStats, error) {
	nl, ok := looks3DSWorld(raw)
	if !ok {
		return nil, nil, errFormat
	}
	B := 12 + 2*nl + 1 + 4 + 4*26
	h := raw[B:]
	H, W := int(int16(binary.LittleEndian.Uint16(h[14:]))), int(int16(binary.LittleEndian.Uint16(h[16:])))
	if W < 100 || H < 100 {
		return nil, nil, errFormat
	}
	start := B + 146
	p := start
	st := newStats()
	var out bytes.Buffer
	out.Write(raw[:start])
	i, N := 0, W*H
	for i < N {
		act := int(raw[p])
		p++
		t := -1
		var x1 byte
		var fi []byte
		if act&1 != 0 {
			t = int(raw[p])
			x1 = raw[p+1]
			p += 2
			if consoleFI(t) {
				fi = raw[p : p+4]
				p += 4
			}
		}
		wall := int(raw[p])
		p++
		liq := raw[p]
		p++
		var lt byte
		if liq != 0 {
			lt = raw[p]
			p++
		}
		A, Bb := raw[p], raw[p+1]
		p += 2
		run := int(raw[p])
		p++
		if run&0x80 != 0 {
			run = (run & 0x7f) | int(raw[p])<<7
			p++
		}
		run++
		emit := func(nt, nw, cnt int) {
			a := act &^ 1
			if nt >= 0 {
				a |= 1
			}
			out.WriteByte(byte(a))
			if nt >= 0 {
				out.WriteByte(byte(nt))
				out.WriteByte(x1)
				if consoleFI(nt) {
					if fi != nil && consoleFI(t) {
						out.Write(fi)
					} else {
						out.Write([]byte{0, 0, 0, 0})
					}
				}
			}
			out.WriteByte(byte(nw))
			out.WriteByte(liq)
			if liq != 0 {
				out.WriteByte(lt)
			}
			out.WriteByte(A)
			out.WriteByte(Bb)
			putRun(&out, cnt)
		}
		// la 3DS range ses colonnes séparément : une série ne dépasse pas la colonne
		splitCells(i, H, run, t, wall, tf, wf, st, emit)
		i += run
	}
	out.Write(raw[p:])
	res := out.Bytes()
	if _, err := parse3DSWorld(res); err != nil {
		return nil, nil, fmt.Errorf(T("contrôle de relecture échoué : %v", "re-read check failed: %v"), err)
	}
	return res, st, nil
}

// ---- PC -------------------------------------------------------------------

func editPC(raw []byte, tf TileFn, wf WallFn) ([]byte, *EditStats, error) {
	if len(raw) < 100 || string(raw[4:11]) != "relogic" || raw[11] != 2 {
		return nil, nil, errFormat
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
	w, err := parsePCWorldHeaderOnly(raw)
	if err != nil {
		return nil, nil, err
	}
	H, W := w[0], w[1]
	st := newStats()
	var out bytes.Buffer
	r.p = ptr[1]
	for x := 0; x < W; x++ {
		y := 0
		for y < H {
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
			f2 &^= 1
			f3 &^= 1
			t := -1
			var fx, fy int
			isImp := false
			if f1&2 != 0 {
				if f1&32 != 0 {
					t = r.u16()
				} else {
					t = r.u8()
				}
				if t < len(imp) && imp[t] {
					isImp = true
					fx, fy = r.i16(), r.i16()
				}
			}
			tpaint := 0
			if f1&2 != 0 && f3&8 != 0 {
				tpaint = r.u8()
			}
			wall := 0
			wpaint := 0
			if f1&4 != 0 {
				wall = r.u8()
				if f3&16 != 0 {
					wpaint = r.u8()
				}
			}
			lq, liq := (f1&24)>>3, 0
			if lq != 0 {
				liq = r.u8()
			}
			whi := 0
			if f3&64 != 0 {
				whi = r.u8()
			}
			run := 0
			switch f1 & 192 {
			case 64:
				run = r.u8()
			case 128:
				run = r.i16()
			}
			run++
			if y+run > H {
				return nil, nil, fmt.Errorf(T("colonne %d dépasse la hauteur", "column %d overruns the height"), x)
			}
			emit := func(nt, nw, cnt int) {
				g1 := 0
				g3 := f3
				if nt >= 0 {
					g1 |= 2
					if nt > 255 {
						g1 |= 32
					}
				} else {
					g3 &^= 8
				}
				if f1&4 != 0 {
					g1 |= 4
				}
				g1 |= lq << 3
				c := cnt - 1
				if c > 255 {
					g1 |= 128
				} else if c > 0 {
					g1 |= 64
				}
				g2, g4 := f2, f4
				if g4 != 0 {
					g3 |= 1
				}
				if g3 != 0 {
					g2 |= 1
				}
				if g2 != 0 {
					g1 |= 1
				}
				out.WriteByte(byte(g1))
				if g1&1 != 0 {
					out.WriteByte(byte(g2))
					if g2&1 != 0 {
						out.WriteByte(byte(g3))
						if g3&1 != 0 {
							out.WriteByte(byte(g4))
						}
					}
				}
				if nt >= 0 {
					out.WriteByte(byte(nt))
					if nt > 255 {
						out.WriteByte(byte(nt >> 8))
					}
					if nt < len(imp) && imp[nt] {
						if isImp && t == nt {
							var b [4]byte
							binary.LittleEndian.PutUint16(b[:], uint16(int16(fx)))
							binary.LittleEndian.PutUint16(b[2:], uint16(int16(fy)))
							out.Write(b[:])
						} else {
							out.Write([]byte{0, 0, 0, 0})
						}
					}
					if g3&8 != 0 {
						out.WriteByte(byte(tpaint))
					}
				}
				if f1&4 != 0 {
					out.WriteByte(byte(nw))
					if g3&16 != 0 {
						out.WriteByte(byte(wpaint))
					}
				}
				if lq != 0 {
					out.WriteByte(byte(liq))
				}
				if g3&64 != 0 {
					out.WriteByte(byte(whi))
				}
				if c > 255 {
					out.WriteByte(byte(c))
					out.WriteByte(byte(c >> 8))
				} else if c > 0 {
					out.WriteByte(byte(c))
				}
			}
			wallOK := wall != 0 && f3&64 == 0
			wfn := wf
			if !wallOK {
				wfn = func(w, x, y int) int { return w }
			}
			splitCells(x*H+y, H, run, t, wall, tf, wfn, st, emit)
			y += run
		}
	}
	if r.p != ptr[2] {
		return nil, nil, fmt.Errorf("%s", T("fin des tuiles incohérente", "tile data end mismatch"))
	}
	delta := out.Len() - (ptr[2] - ptr[1])
	res := append([]byte(nil), raw[:ptr[1]]...)
	res = append(res, out.Bytes()...)
	res = append(res, raw[ptr[2]:]...)
	for i := 2; i < np; i++ {
		binary.LittleEndian.PutUint32(res[26+4*i:], uint32(int32(ptr[i]+delta)))
	}
	if os.Getenv("NOREREAD") == "" {
		if _, err := parsePCWorld(res); err != nil {
			return nil, nil, fmt.Errorf(T("contrôle de relecture échoué : %v", "re-read check failed: %v"), err)
		}
	}
	return res, st, nil
}

// parsePCWorldHeaderOnly renvoie {H, W}.
func parsePCWorldHeaderOnly(raw []byte) (hw [2]int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errFormat
		}
	}()
	r := &lr{b: raw, p: 24}
	np := r.i16()
	ptr := make([]int, np)
	for i := range ptr {
		ptr[i] = r.i32()
	}
	r.p = ptr[0]
	r.str()
	r.str()
	r.skip(8 + 16 + 4 + 16)
	h, w := r.i32(), r.i32()
	if w < 100 || h < 100 {
		return hw, errFormat
	}
	return [2]int{h, w}, nil
}

// ---- point d'entrée ---------------------------------------------------------

func availFor(platform string) func(int) bool {
	return func(t int) bool {
		if platform == WiiUPlat || platform == N3DSPlat {
			return t <= wiiuMaxTile
		}
		return true
	}
}

// terraformFile modifie un monde (même plateforme) : kind = KindPure / KindCorruption / KindCrimson / KindHallow.
func terraformFile(in *Info, kind, pct int) ([]byte, *EditStats, error) {
	if in.Kind != "monde" {
		return nil, nil, fmt.Errorf("%s", T("seuls les mondes peuvent être terraformés", "only worlds can be terraformed"))
	}
	tf, wf := terraform(kind, pct, availFor(in.Platform))
	switch in.Platform {
	case WiiUPlat:
		return editWiiU(in.Raw, tf, wf)
	case N3DSPlat:
		return edit3DS(in.Raw, tf, wf)
	case PCPlat:
		return editPC(in.Raw, tf, wf)
	}
	return nil, nil, fmt.Errorf("%s", T("plateforme non gérée", "platform not supported"))
}

func (s *EditStats) Report() string {
	if s.Total() == 0 {
		return T("Aucun bloc modifié.", "No block changed.")
	}
	var k []int
	for t := range s.Tiles {
		k = append(k, t)
	}
	sort.Ints(k)
	out := fmt.Sprintf(T("Blocs modifiés : %d (dont %d plantes/vignes retirées) ; murs modifiés : ", "Blocks changed: %d (including %d plants/vines removed); walls changed: "), sumMap(s.Tiles), s.Removed)
	out += fmt.Sprint(sumMap(s.Walls)) + "."
	return out
}

func sumMap(m map[int]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}
