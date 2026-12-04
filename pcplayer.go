package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"time"
)

const pcPlayerVersion = 279
const pcMaxItemID = 5453

var plrKey = []byte{'h', 0, '3', 0, 'y', 0, '_', 0, 'g', 0, 'U', 0, 'y', 0, 'Z', 0}

type PCPlayerOpts struct {
	Now time.Time // horodatage de dernière sauvegarde
}

// itemOK : l'identifiant existe-t-il sur PC ?
func itemOK(id int) bool { return id > 0 && id <= pcMaxItemID }

type PlayerReport struct {
	Lost  []string
	Notes []string
}

func (w *bw) itemSlot(s Slot, rep *PlayerReport, what string) {
	id := legacyItem(s.ID)
	if id == 0 || s.Stack <= 0 && false {
		w.i32(0)
		w.i32(0)
		w.u8(0)
		return
	}
	if !itemOK(id) {
		if rep != nil {
			rep.Lost = append(rep.Lost, what+T(": objet ", ": item ")+itoa(s.ID)+T(" inexistant sur PC", " does not exist on PC"))
		}
		w.i32(0)
		w.i32(0)
		w.u8(0)
		return
	}
	st := s.Stack
	if st < 1 {
		st = 1
	}
	w.i32(id)
	w.i32(st)
	w.u8(s.Prefix)
}

func (w *bw) singleSlot(s Slot, rep *PlayerReport, what string) {
	id := legacyItem(s.ID)
	if id == 0 {
		w.i32(0)
		w.u8(0)
		return
	}
	if !itemOK(id) {
		if rep != nil {
			rep.Lost = append(rep.Lost, what+T(": objet ", ": item ")+itoa(s.ID)+T(" inexistant sur PC", " does not exist on PC"))
		}
		w.i32(0)
		w.u8(0)
		return
	}
	w.i32(id)
	w.u8(s.Prefix)
}

func itoa(i int) string {
	return string(bytes.TrimSpace([]byte(func() string { return fmtInt(i) }())))
}

func fmtInt(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

func dyeSlot(id int) Slot { return Slot{ID: id} }

func netTicks(t time.Time) int64 {
	return int64(t.UTC().Unix()+62135596800)*10000000 | 0x4000000000000000
}

// buildPCPlayerPlain construit le texte clair (avant AES) d'un personnage PC v279.
func buildPCPlayerPlain(p *Player, o PCPlayerOpts, rep *PlayerReport) []byte {
	w := &bw{}
	w.i32(pcPlayerVersion)
	w.WriteString("relogic")
	w.u8(3)
	w.i32(0)
	w.i64(0)
	w.str(p.Name)
	w.u8(p.Difficulty)
	w.i64(0) // temps de jeu
	hair := p.Hair
	if hair < 0 || hair > 163 {
		hair = 0
	}
	w.i32(hair)
	w.u8(p.HairDye)
	w.i16(0) // visibilité des accessoires
	w.u8(0)  // animaux visibles
	w.u8(p.Style)
	w.i32(p.Life)
	w.i32(p.MaxLife)
	mn := p.Mana
	if mn > p.MaxMana {
		mn = p.MaxMana
	}
	w.i32(mn)
	w.i32(p.MaxMana)
	w.bool(false) // coeur de démon
	w.bool(false)
	w.bool(false)
	w.bool(false) // pain de l'artisan
	for i := 0; i < 6; i++ {
		w.bool(false)
	}
	w.bool(false) // DD2
	w.i32(0)
	w.i32(0)
	w.i32(0)
	for _, c := range p.Colors {
		w.u8(c[0])
		w.u8(c[1])
		w.u8(c[2])
	}
	for i := 0; i < 3; i++ {
		w.singleSlot(p.Armor[i], rep, T("armure", "armor"))
	}
	for i := 0; i < 7; i++ {
		w.singleSlot(p.Acc[i], rep, T("accessoire", "accessory"))
	}
	for i := 0; i < 3; i++ {
		w.singleSlot(p.VArmor[i], rep, T("armure cosmétique", "vanity armor"))
	}
	for i := 0; i < 7; i++ {
		w.singleSlot(p.VAcc[i], rep, T("accessoire cosmétique", "vanity accessory"))
	}
	for i := 0; i < 3; i++ {
		w.singleSlot(dyeSlot(p.ArmorDye[i]), rep, T("teinture", "dye"))
	}
	for i := 0; i < 7; i++ {
		w.singleSlot(dyeSlot(p.AccDye[i]), rep, T("teinture", "dye"))
	}
	inv := func(s Slot, what string) {
		w.itemSlot(s, rep, what)
		w.bool(false)
	}
	for i := 0; i < 50; i++ {
		if i < 40 {
			inv(p.Inv[i], T("inventaire ", "inventory ")+fmtInt(i))
		} else {
			inv(Slot{}, "")
		}
	}
	for i := 0; i < 4; i++ {
		inv(p.Coins[i], T("pièces", "coins"))
	}
	for i := 0; i < 4; i++ {
		inv(p.Ammo[i], T("munitions", "ammo"))
	}
	for i := 0; i < 10; i++ { // animal, teinture, animal lumineux, ..., grappin
		w.singleSlot(Slot{}, nil, "")
		_ = i
	}
	for i := 0; i < 40; i++ {
		w.itemSlot(p.Piggy[i], rep, T("tirelire ", "piggy bank ")+fmtInt(i))
	}
	for i := 0; i < 40; i++ {
		w.itemSlot(p.Safe[i], rep, T("coffre-fort ", "safe ")+fmtInt(i))
	}
	for i := 0; i < 40; i++ { // forge
		w.itemSlot(Slot{}, nil, "")
	}
	for i := 0; i < 40; i++ { // coffre du vide
		inv(Slot{}, "")
	}
	w.bool(false)
	for i := 0; i < 44; i++ { // effets
		w.i32(0)
		w.i32(0)
	}
	if p.HasSpawn {
		w.i32(p.SpawnX)
		w.i32(p.SpawnY)
		w.i32(p.SpawnWorld)
		w.str(p.SpawnName)
	}
	w.i32(-1)
	w.bool(false) // barre verrouillée
	for i := 0; i < 13; i++ {
		w.bool(false)
	}
	w.i32(0) // quêtes du pêcheur
	for i := 0; i < 4; i++ {
		w.i32(-1)
	}
	for i := 0; i < 4; i++ {
		w.i32(1) // règle, règle méca, peinture auto x2
	}
	for i := 0; i < 4; i++ {
		w.i32(0)
	}
	w.i32(1) // fils visibles
	w.i32(0)
	w.i32(1)      // remplacement de tuiles
	w.i32(1)      // torches de biome
	w.i32(0)      // barman
	w.bool(false) // respawn
	now := o.Now
	if now.IsZero() {
		now = time.Now()
	}
	w.i64(netTicks(now))
	w.i32(0) // golfeur
	w.i32(0) // objets étudiés
	w.u8(0)
	w.bool(true)
	w.i16(5)
	w.bool(false)
	w.bool(true)
	w.i16(11)
	w.bool(true) // placement lointain
	w.bool(true)
	w.i16(14)
	w.f32(0.5)
	w.bool(false)
	w.u8(0)
	w.i32(0) // équipement sélectionné
	for l := 0; l < 3; l++ {
		for i := 0; i < 30; i++ {
			w.i32(0)
			w.i32(0)
			w.u8(0)
		}
		for i := 0; i < 3; i++ {
			w.bool(false)
		}
		for i := 0; i < 7; i++ {
			w.bool(false)
		}
	}
	return w.Bytes()
}

func encryptPlayer(plain []byte) []byte {
	b, _ := aes.NewCipher(plrKey)
	pad := 16 - len(plain)%16
	buf := append(append([]byte{}, plain...), bytes.Repeat([]byte{byte(pad)}, pad)...)
	cipher.NewCBCEncrypter(b, plrKey).CryptBlocks(buf, buf)
	return buf
}

func decryptPlayer(enc []byte) ([]byte, bool) {
	if len(enc) < 32 || len(enc)%16 != 0 {
		return nil, false
	}
	b, _ := aes.NewCipher(plrKey)
	buf := append([]byte{}, enc...)
	cipher.NewCBCDecrypter(b, plrKey).CryptBlocks(buf, buf)
	pad := int(buf[len(buf)-1])
	if pad < 1 || pad > 16 {
		return nil, false
	}
	buf = buf[:len(buf)-pad]
	if len(buf) < 12 || string(buf[4:11]) != "relogic" {
		return nil, false
	}
	return buf, true
}

func writePCPlayer(p *Player, o PCPlayerOpts) ([]byte, *PlayerReport) {
	rep := &PlayerReport{}
	return encryptPlayer(buildPCPlayerPlain(p, o, rep)), rep
}
