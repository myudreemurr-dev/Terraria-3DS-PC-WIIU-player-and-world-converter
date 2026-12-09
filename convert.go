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
		if in.Platform == PCPlat && t == WiiUPlat {
			o.State = Available
			o.Reason = T("PC → Wii U (relecture vérifiée ; pas testé sur console)", "PC → Wii U (re-read verified; not tested on a console)")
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
	if in.Platform == PCPlat && t == WiiUPlat {
		o.State, o.Reason = Available, T("PC → Wii U (relecture vérifiée ; pas testé sur console)", "PC → Wii U (re-read verified; not tested on a console)")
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
	if in.Platform == PCPlat && target == WiiUPlat {
		return convertPCToWiiU(in, e)
	}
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

// convertPCToWiiU convertit un monde ou un personnage PC en fichier Wii U.
func convertPCToWiiU(in *Info, e Edits) ([]byte, string, error) {
	var rep []string
	if in.Kind == "monde" {
		w, err := parsePCWorld(in.Raw)
		if err != nil {
			return nil, "", err
		}
		wr := &WorldReport{}
		out, err := writeWiiUWorld(w, wr)
		if err != nil {
			return nil, "", err
		}
		rep = append(rep, fmt.Sprintf(T("Monde « %s » PC (v%d) %d×%d converti pour Wii U : %d coffres, %d panneaux, %d PNJ.", "PC world \"%s\" (v%d) %d×%d converted for Wii U: %d chests, %d signs, %d NPCs."), w.Name, in.Version, w.W, w.H, len(w.Chests), len(w.Signs), len(w.NPCs)))
		if w.Mode == 3 {
			rep = append(rep, T("Note : le mode Voyage n'existe pas sur Wii U, le monde devient un monde classique.", "Note: Journey mode does not exist on Wii U; the world becomes a classic world."))
		} else if w.Mode > 0 {
			rep = append(rep, T("Note : mode Expert/Maître : la Wii U n'a que son propre réglage de difficulté (non modifié par ce convertisseur).", "Note: Expert/Master mode: Wii U has its own difficulty setting (not changed by this converter)."))
		}
		if w.W != 5040 || w.H != 1440 {
			rep = append(rep, fmt.Sprintf(T("ATTENTION : seule la taille 5040×1440 est confirmée sur Wii U ; ce monde fait %d×%d. Si la console le refuse, gardez l'original PC.", "WARNING: only 5040×1440 is confirmed on Wii U; this world is %d×%d. If the console refuses it, keep the PC original."), w.W, w.H))
		}
		for _, n := range append(w.Notes, wr.Notes...) {
			rep = append(rep, T("Note : ", "Note: ")+n)
		}
		rep = append(rep, T("Les blocs/objets inexistants sur Wii U sont retirés ; le format a été relu avec succès mais n'a pas été essayé sur une console.", "Tiles/items that do not exist on Wii U are removed; the file re-reads correctly but has not been tried on a console."))
		if len(wr.Lost) > 0 {
			rep = append(rep, T("Éléments perdus :", "Lost elements:"))
			rep = append(rep, firstN(wr.Lost, 40)...)
		} else {
			rep = append(rep, T("Aucun élément perdu.", "No element lost."))
		}
		if chk, err := parseWiiUWorld(out); err != nil || chk.W != w.W || len(chk.Chests) != min(len(w.Chests), 1000) {
			return nil, "", fmt.Errorf("%s", T("contrôle de relecture du monde Wii U échoué : fichier non fourni", "Wii U world re-read check failed: file not delivered"))
		}
		return out, strings.Join(rep, "\n"), nil
	}
	plain := in.pcPlain
	p, err := parsePCPlayer(plain)
	if err != nil {
		return nil, "", err
	}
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
	if p.Life > 400 || p.MaxLife > 500 {
		p.Life, p.MaxLife = min(p.Life, 500), min(p.MaxLife, 500)
	}
	pr := &PlayerReport{}
	out, err := writeWiiUPlayer(p, pr)
	if err != nil {
		return nil, "", err
	}
	rep = append(rep, fmt.Sprintf(T("Personnage « %s » PC (v%d) converti pour Wii U.", "PC character \"%s\" (v%d) converted for Wii U."), p.Name, in.Version))
	rep = append(rep, T("Le personnage Wii U contient des blocs non décodés repris d'un personnage Wii U réel ; relu avec succès mais pas testé sur console.", "The Wii U character contains undecoded blocks copied from a real Wii U character; re-read OK but not tested on a console."))
	for _, n := range append(p.Notes, pr.Notes...) {
		rep = append(rep, T("Note : ", "Note: ")+n)
	}
	if len(pr.Lost) == 0 {
		rep = append(rep, T("Aucun objet perdu.", "No item lost."))
	} else {
		rep = append(rep, T("Objets perdus :", "Lost items:"))
		rep = append(rep, firstN(pr.Lost, 60)...)
	}
	if chk, err := parseWiiUPlayer(out); err != nil || chk.Name != p.Name {
		return nil, "", fmt.Errorf("%s", T("contrôle de relecture du personnage Wii U échoué : fichier non fourni", "Wii U character re-read check failed: file not delivered"))
	}
	return out, strings.Join(rep, "\n"), nil
}

func firstN(l []string, n int) []string {
	if len(l) <= n {
		return l
	}
	return append(append([]string{}, l[:n]...), fmt.Sprintf(T("… et %d autres", "… and %d more"), len(l)-n))
}

// warnText : avertissement à montrer avant une conversion (chaîne vide = rien à signaler).
func warnText(in *Info, target string) string {
	if in == nil || !in.Known() {
		return ""
	}
	switch {
	case in.Platform == PCPlat && target == WiiUPlat:
		if in.Kind == "monde" {
			return T("ATTENTION — PC → Wii U\n\n• Les blocs, murs et objets des mises à jour récentes n'existent pas sur Wii U : ils seront SUPPRIMÉS (la liste sera dans le journal).\n• Le shimmer sera remplacé par de la LAVE.\n• Les blocs inclinés deviennent des blocs entiers, la peinture et les fils jaunes disparaissent.\n• Le mode Voyage devient un monde classique.\n• Non testé sur console : gardez votre original.\n\nContinuer ?",
				"WARNING — PC → Wii U\n\n• Blocks, walls and items from recent updates do not exist on Wii U: they will be REMOVED (the list will be in the log).\n• Shimmer will be replaced by LAVA.\n• Sloped blocks become full blocks, paint and yellow wires disappear.\n• Journey mode becomes a classic world.\n• Not tested on a console: keep your original.\n\nContinue?")
		}
		return T("ATTENTION — PC → Wii U\n\n• Les objets récents (identifiant > 3549), les accessoires des emplacements 6 et 7 et les coiffures récentes n'existent pas sur Wii U : ils seront SUPPRIMÉS (liste dans le journal).\n• Le mode Voyage devient Classique.\n• Non testé sur console : gardez votre original.\n\nContinuer ?",
			"WARNING — PC → Wii U\n\n• Recent items (id > 3549), accessory slots 6-7 and recent hairstyles do not exist on Wii U: they will be REMOVED (list in the log).\n• Journey mode becomes Classic.\n• Not tested on a console: keep your original.\n\nContinue?")
	case target == PCPlat && (in.Platform == WiiUPlat || in.Platform == N3DSPlat):
		return T("ATTENTION — vers PC\n\nCertains objets des dernières mises à jour de la console ont changé d'identifiant ou n'existent plus sur PC : ils risquent de DISPARAÎTRE ou d'être remplacés (la liste sera dans le journal). Les PNJ et certaines informations 3DS ne sont pas transférés.\nGardez votre original.\n\nContinuer ?",
			"WARNING — to PC\n\nSome items from the console's latest updates changed id or no longer exist on PC: they may DISAPPEAR or be replaced (the list will be in the log). 3DS NPCs and some 3DS data are not transferred.\nKeep your original.\n\nContinue?")
	}
	return ""
}
