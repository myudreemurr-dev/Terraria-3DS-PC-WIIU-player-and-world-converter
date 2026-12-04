package main

import (
	"fmt"
	"strings"
)

type State int

const (
	Available  State = iota
	NotYet           // faisable mais pas encore implémenté
	Impossible       // techniquement impossible
	SamePlatform
)

type Option struct {
	Target string
	State  State
	Reason string
}

var targets = []string{PCPlat, WiiUPlat, N3DSPlat}

// options calcule, pour le fichier ouvert, l'état de chaque bouton de conversion.
func options(in *Info) []Option {
	var out []Option
	for _, t := range targets {
		out = append(out, option(in, t))
	}
	return out
}

func option(in *Info, t string) Option {
	o := Option{Target: t}
	if !in.Known() {
		o.State, o.Reason = Impossible, T("fichier non reconnu", "file not recognised")
		return o
	}
	if in.Platform == X360Plat {
		o.State, o.Reason = NotYet, T("format Xbox 360 non lisible pour l'instant (aucun fichier d'exemple)", "Xbox 360 format not readable yet (no sample file)")
		return o
	}
	if t == in.Platform {
		o.State, o.Reason = SamePlatform, T("c'est déjà le format de ce fichier", "this is already the file's format")
		return o
	}
	if in.Kind == "monde" {
		// tailles
		if t == N3DSPlat {
			if in.W > 1750 || in.H > 900 {
				o.State = Impossible
				o.Reason = fmt.Sprintf(T("monde %d×%d : la 3DS ne gère que 1750×900 maximum", "%d×%d world: the 3DS only supports 1750×900 at most"), in.W, in.H)
				return o
			}
		}
		if t == WiiUPlat && in.Platform == PCPlat {
			if in.W > 8400 || in.H > 2400 {
				o.State, o.Reason = Impossible, T("monde trop grand pour la Wii U", "world too large for Wii U")
				return o
			}
		}
		if in.Platform == WiiUPlat && t == PCPlat {
			o.State = Available
			o.Reason = T("Wii U → PC (vérifié)", "Wii U → PC (verified)")
			return o
		}
		if in.Platform == N3DSPlat && t == PCPlat {
			o.State, o.Reason = Available, T("3DS → PC (tuiles, coffres, panneaux ; PNJ non transférés)", "3DS → PC (tiles, chests, signs; NPCs not transferred)")
			return o
		}
		o.State = NotYet
		o.Reason = fmt.Sprintf(T("%s → %s pas encore implémenté", "%s → %s not implemented yet"), in.Platform, t)
		return o
	}
	// personnage
	if in.Platform == WiiUPlat && t == PCPlat {
		o.State, o.Reason = Available, T("Wii U → PC (vérifié)", "Wii U → PC (verified)")
		return o
	}
	if in.Platform == N3DSPlat && t == PCPlat {
		o.State, o.Reason = Available, T("3DS → PC PARTIEL (nom, vie/mana, équipement, inventaire ; difficulté/tirelire non lus)", "3DS → PC PARTIAL (name, life/mana, equipment, inventory; difficulty/piggy bank not read)")
		return o
	}
	o.State = NotYet
	if in.Platform == N3DSPlat {
		o.Reason = T("personnage 3DS : format partiellement décodé, seule la conversion vers PC existe", "3DS character: format only partly decoded, only conversion to PC exists")
	} else {
		o.Reason = fmt.Sprintf(T("%s → %s pas encore implémenté", "%s → %s not implemented yet"), in.Platform, t)
	}
	return o
}

// convert exécute la conversion et renvoie le fichier + le rapport.
func convert(in *Info, target string, e Edits) ([]byte, string, error) {
	o := option(in, target)
	if o.State != Available {
		return nil, "", fmt.Errorf(T("conversion indisponible : %s", "conversion unavailable: %s"), o.Reason)
	}
	var rep []string
	if in.Kind == "monde" {
		w := in.World
		mode := 0
		if e.Mode > 0 {
			mode = e.Mode
		}
		out, err := writePCWorld(w, PCWorldOpts{GameMode: mode})
		if err != nil {
			return nil, "", err
		}
		rep = append(rep, fmt.Sprintf(T("Monde « %s » (%s) %d×%d converti pour PC (v%d) : %d coffres, %d panneaux, %d PNJ.", "World \"%s\" (%s) %d×%d converted for PC (v%d): %d chests, %d signs, %d NPCs."), w.Name, w.Platform, w.W, w.H, pcWorldVersion, len(w.Chests), len(w.Signs), len(w.NPCs)))
		for _, n := range w.Notes {
			rep = append(rep, T("Note : ", "Note: ")+n)
		}
		if w.W != 4200 && w.W != 6400 && w.W != 8400 {
			rep = append(rep, T("ATTENTION : taille non standard sur PC (", "WARNING: non-standard size on PC (")+fmt.Sprint(w.W)+"×"+fmt.Sprint(w.H)+T("). Gardez une copie de l'original ; si le jeu refuse le monde, prévenez-moi.", "). Keep a copy of the original; if the game refuses the world, please report it."))
		}
		return out, strings.Join(rep, "\n"), nil
	}
	p := *in.Player
	if e.Name != "" {
		p.Name = e.Name
	}
	if e.Diff >= 0 {
		p.Difficulty = e.Diff
	}
	if e.Life > 0 {
		p.Life, p.MaxLife = e.Life, e.Life
	}
	if e.Mana > 0 {
		p.Mana, p.MaxMana = e.Mana, e.Mana
	}
	out, pr := writePCPlayer(&p, PCPlayerOpts{})
	rep = append(rep, fmt.Sprintf(T("Personnage « %s » (%s) converti pour PC (v%d).", "Character \"%s\" (%s) converted for PC (v%d)."), p.Name, p.Platform, pcPlayerVersion))
	for _, n := range p.Notes {
		rep = append(rep, T("Note : ", "Note: ")+n)
	}
	if len(pr.Lost) == 0 {
		rep = append(rep, T("Aucun objet perdu.", "No item lost."))
	} else {
		rep = append(rep, T("Objets perdus :", "Lost items:"))
		rep = append(rep, pr.Lost...)
	}
	return out, strings.Join(rep, "\n"), nil
}

func suggestName(in *Info, target string) string {
	base := in.Name
	if base == "" {
		base = "fichier"
	}
	if in.Kind == "monde" {
		return base + "_" + strings.ReplaceAll(target, " ", "") + ".wld"
	}
	return base + "_" + strings.ReplaceAll(target, " ", "") + ".plr"
}
