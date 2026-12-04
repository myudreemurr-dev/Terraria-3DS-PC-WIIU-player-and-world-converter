package main

import (
	"encoding/binary"
	"errors"
)

// Edits : modifications demandées par l'utilisateur.
type Edits struct {
	Name    string
	Diff    int // -1 = inchangé
	Life    int // 0 = inchangé
	Mana    int
	Mode    int // mode de monde, -1 = inchangé
	Changed bool
}

// patchPCPlayer applique nom / difficulté / vie / mana à un personnage PC déchiffré.
func patchPCPlayer(in *Info, e Edits) ([]byte, error) {
	d := append([]byte{}, in.pcPlain...)
	if e.Diff >= 0 {
		d[in.pcDiffOff] = byte(e.Diff)
	}
	if in.pcLifeOff > 0 {
		if e.Life > 0 {
			binary.LittleEndian.PutUint32(d[in.pcLifeOff:], uint32(e.Life))
			binary.LittleEndian.PutUint32(d[in.pcLifeOff+4:], uint32(e.Life))
		}
		if e.Mana > 0 {
			binary.LittleEndian.PutUint32(d[in.pcLifeOff+8:], uint32(e.Mana))
			binary.LittleEndian.PutUint32(d[in.pcLifeOff+12:], uint32(e.Mana))
		}
	}
	if e.Name != "" && e.Name != in.Name {
		if len(e.Name) > 20 {
			return nil, errors.New(T("le nom est limité à 20 caractères", "the name is limited to 20 characters"))
		}
		nb := &bw{}
		nb.str(e.Name)
		d = append(append(append([]byte{}, d[:in.pcNameOff]...), nb.Bytes()...), d[in.pcNameEnd:]...)
	}
	return encryptPlayer(d), nil
}

// patchPCWorld change le mode de jeu (octets modifiés sur place).
func patchPCWorld(in *Info, e Edits) ([]byte, error) {
	if in.pcModeOff <= 0 {
		return nil, errors.New(T("ce monde est trop ancien pour avoir un mode de jeu", "this world is too old to have a game mode"))
	}
	d := append([]byte{}, in.Raw...)
	if e.Mode >= 0 {
		binary.LittleEndian.PutUint32(d[in.pcModeOff:], uint32(e.Mode))
	}
	return d, nil
}
