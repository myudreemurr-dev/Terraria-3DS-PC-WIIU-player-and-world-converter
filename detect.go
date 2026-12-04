package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"unicode/utf16"
)

const (
	PCPlat   = "PC"
	WiiUPlat = "Wii U"
	N3DSPlat = "3DS"
	X360Plat = "Xbox 360"
)

// Info décrit un fichier ouvert.
type Info struct {
	Path     string
	Raw      []byte
	Kind     string // "monde", "personnage", ""
	Platform string // PC, Wii U, 3DS, Xbox 360, ""
	Name     string
	Version  int
	W, H     int
	Diff     int    // personnage : id de difficulté ; monde PC : mode de jeu ; -1 inconnu
	DiffText string // lisible
	Extra    string
	Err      string

	World  *World  // Wii U
	Player *Player // Wii U
	// PC
	pcPlain   []byte // personnage PC déchiffré
	pcDiffOff int
	pcNameOff int
	pcNameEnd int
	pcLifeOff int
	pcModeOff int // monde PC : position du mode de jeu
}

func (i *Info) Known() bool { return i.Kind != "" && i.Platform != "" }

func utf16At(b []byte, off, maxChars int) string {
	var u []uint16
	for k := 0; k < maxChars && off+2*k+1 < len(b); k++ {
		c := binary.LittleEndian.Uint16(b[off+2*k:])
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}

func read7(b []byte, p int) (int, int, bool) {
	n, sh := 0, 0
	for {
		if p >= len(b) || sh > 28 {
			return 0, p, false
		}
		c := int(b[p])
		p++
		n |= (c & 0x7f) << sh
		sh += 7
		if c&0x80 == 0 {
			break
		}
	}
	return n, p, true
}

func detect(path string, raw []byte) *Info {
	in := &Info{Path: path, Raw: raw, Diff: -1}
	// Xbox 360 : paquets STFS
	if len(raw) > 4 {
		m := string(raw[:4])
		if m == "CON " || m == "LIVE" || m == "PIRS" {
			in.Platform = X360Plat
			in.Kind = T("paquet Xbox 360 (STFS)", "Xbox 360 package (STFS)")
			in.Extra = T("Paquet de sauvegarde Xbox 360 : le contenu (monde ou personnage) ne peut pas encore être lu.", "Xbox 360 save package: its content (world or character) cannot be read yet.")
			return in
		}
	}
	// PC personnage (AES)
	if plain, ok := decryptPlayer(raw); ok {
		if detectPCPlayer(in, plain) {
			return in
		}
	}
	// PC monde
	if len(raw) > 64 && string(raw[4:11]) == "relogic" && raw[11] == 2 {
		if detectPCWorld(in, raw) {
			return in
		}
	}
	// Wii U monde
	if w, err := parseWiiUWorld(raw); err == nil {
		in.Kind, in.Platform = "monde", WiiUPlat
		in.World = w
		in.Name, in.Version, in.W, in.H = w.Name, int(int32(binary.BigEndian.Uint32(raw))), w.W, w.H
		in.DiffText = T("Pas de mode de difficulté (version antérieure au mode Expert)", "No difficulty mode (version predates Expert mode)")
		if w.Hard {
			in.Extra = T("Mode difficile (Hardmode) : oui", "Hardmode: yes")
		} else {
			in.Extra = T("Mode difficile (Hardmode) : non", "Hardmode: no")
		}
		return in
	}
	// Wii U personnage
	if looksWiiUPlayer(raw) {
		if p, err := parseWiiUPlayer(raw); err == nil {
			in.Kind, in.Platform = "personnage", WiiUPlat
			in.Player = p
			in.Name = p.Name
			in.Diff = p.Difficulty
			if p.Difficulty >= 0 && p.Difficulty <= 2 {
				in.DiffText = playerDiffNames()[p.Difficulty]
			} else {
				in.DiffText = fmt.Sprintf(T("inconnue (%d)", "unknown (%d)"), p.Difficulty)
			}
			in.Extra = fmt.Sprintf(T("Vie %d/%d, mana %d/%d", "Life %d/%d, mana %d/%d"), p.Life, p.MaxLife, p.Mana, p.MaxMana)
			return in
		}
	}
	// 3DS monde
	if w, err := parse3DSWorld(raw); err == nil {
		in.Kind, in.Platform = "monde", N3DSPlat
		in.World = w
		in.Name, in.Version, in.W, in.H = w.Name, 67, w.W, w.H
		in.DiffText = T("Pas de mode de difficulté", "No difficulty mode")
		in.Extra = fmt.Sprintf(T("%d coffres, %d panneaux", "%d chests, %d signs"), len(w.Chests), len(w.Signs))
		return in
	}
	// 3DS personnage (lecture partielle)
	if p, err := parse3DSPlayer(raw); err == nil {
		in.Kind, in.Platform = "personnage", N3DSPlat
		in.Player = p
		in.Name = p.Name
		in.DiffText = T("non lue (format 3DS partiellement décodé) — modifiable à la conversion", "not read (3DS format only partly decoded) — editable at conversion")
		in.Extra = fmt.Sprintf(T("Lecture partielle. Vie %d/%d, mana %d/%d. Difficulté, tirelire, cosmétiques non lus.", "Partial read. Life %d/%d, mana %d/%d. Difficulty, piggy bank, vanity not read."), p.Life, p.MaxLife, p.Mana, p.MaxMana)
		return in
	}
	in.Err = T("Fichier non reconnu (ni monde ni personnage Terraria PC / Wii U / 3DS / Xbox 360).", "File not recognised (not a Terraria PC / Wii U / 3DS / Xbox 360 world or character).")
	return in
}

func detectPCPlayer(in *Info, d []byte) bool {
	if len(d) < 60 || string(d[4:11]) != "relogic" || d[11] != 3 {
		return false
	}
	ver := le32(d)
	if ver < 135 || ver > 400 {
		return false
	}
	p := 4 + 7 + 1 + 4 + 8
	n, q, ok := read7(d, p)
	if !ok || q+n+1 > len(d) {
		return false
	}
	in.Kind, in.Platform, in.Version = "personnage", PCPlat, ver
	in.pcPlain = d
	in.Name = string(d[q : q+n])
	in.pcNameOff, in.pcNameEnd = p, q+n
	in.pcDiffOff = q + n
	in.Diff = int(d[in.pcDiffOff])
	if in.Diff >= 0 && in.Diff <= 3 {
		in.DiffText = playerDiffNames()[in.Diff]
	} else {
		in.DiffText = fmt.Sprintf(T("inconnue (%d)", "unknown (%d)"), in.Diff)
	}
	// vie : après difficulté(1) temps(8) coiffure(4) teinture(1) [équipe(1) si >=283] visibilité(2) animaux(1) style(1)
	off := in.pcDiffOff + 1 + 8 + 4 + 1
	if ver >= 283 {
		off++
	}
	off += 2 + 1 + 1
	if ver < 124 || off+16 > len(d) {
		in.pcLifeOff = -1
	} else {
		in.pcLifeOff = off
		in.Extra = fmt.Sprintf(T("Vie %d/%d, mana %d/%d", "Life %d/%d, mana %d/%d"), le32(d[off:]), le32(d[off+4:]), le32(d[off+8:]), le32(d[off+12:]))
	}
	return true
}

func detectPCWorld(in *Info, b []byte) bool {
	defer func() { recover() }()
	ver := le32(b)
	if ver < 100 || ver > 400 {
		return false
	}
	p := 24
	np := int(int16(binary.LittleEndian.Uint16(b[p:])))
	p += 2 + 4*np
	ni := int(binary.LittleEndian.Uint16(b[p:]))
	p += 2 + (ni+7)/8
	n, q, ok := read7(b, p)
	if !ok {
		return false
	}
	name := string(b[q : q+n])
	p = q + n
	n, q, ok = read7(b, p)
	if !ok {
		return false
	}
	p = q + n + 24
	p += 4 // worldId
	p += 16
	in.H = le32(b[p:])
	in.W = le32(b[p+4:])
	p += 8
	in.Kind, in.Platform, in.Version, in.Name = "monde", PCPlat, ver, name
	if ver >= 225 {
		in.pcModeOff = p
		in.Diff = le32(b[p:])
		if in.Diff >= 0 && in.Diff <= 3 {
			in.DiffText = worldModeNames()[in.Diff]
		} else {
			in.DiffText = fmt.Sprintf(T("inconnu (%d)", "unknown (%d)"), in.Diff)
		}
	} else {
		in.pcModeOff = -1
		in.DiffText = T("Pas de mode de difficulté (ancienne version)", "No difficulty mode (old version)")
	}
	return true
}

// hexOK : utilitaire de test
func eqBytes(a, b []byte) bool { return bytes.Equal(a, b) }
