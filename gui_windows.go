//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

type App struct {
	mw        *walk.MainWindow
	pathEdit  *walk.LineEdit
	infoBox   *walk.TextEdit
	logBox    *walk.TextEdit
	nameEdit  *walk.LineEdit
	diffCombo *walk.ComboBox
	lifeEdit  *walk.NumberEdit
	manaEdit  *walk.NumberEdit
	modeCombo *walk.ComboBox
	editGroup *walk.GroupBox
	saveBtn   *walk.PushButton
	btns      map[string]*walk.PushButton
	optBox    *walk.TextEdit
	terraKind *walk.ComboBox
	terraPct  *walk.NumberEdit
	terraBtn  *walk.PushButton
	mapBtn    *walk.PushButton
	cur       *Info
}

func (a *App) logf(f string, args ...any) {
	a.logBox.AppendText(strings.ReplaceAll(fmt.Sprintf(f, args...), "\n", "\r\n") + "\r\n")
}

func (a *App) load(path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		walk.MsgBox(a.mw, T("Erreur", "Error"), err.Error(), walk.MsgBoxIconError)
		return
	}
	in := detect(path, raw)
	a.cur = in
	a.pathEdit.SetText(path)
	var s []string
	if !in.Known() {
		s = append(s, in.Err)
		if in.Platform != "" {
			s = append(s, T("Plateforme : ", "Platform: ")+in.Platform, in.Extra)
		}
	} else {
		s = append(s, T("Plateforme : ", "Platform: ")+in.Platform, "Type : "+kindLabel(in.Kind), T("Nom : ", "Name: ")+in.Name)
		if in.Version != 0 {
			s = append(s, fmt.Sprintf(T("Version du format : %d", "Format version: %d"), in.Version))
		}
		if in.W > 0 {
			s = append(s, fmt.Sprintf(T("Taille du monde : %d × %d", "World size: %d × %d"), in.W, in.H))
		}
		if in.DiffText != "" {
			if in.Kind == "monde" {
				s = append(s, T("Mode : ", "Mode: ")+in.DiffText)
			} else {
				s = append(s, T("Difficulté : ", "Difficulty: ")+in.DiffText)
			}
		}
		if in.Extra != "" {
			s = append(s, in.Extra)
		}
	}
	a.infoBox.SetText(strings.Join(s, "\r\n"))
	a.refresh()
}

func (a *App) diffItems() []string {
	if a.cur != nil && a.cur.Kind == "monde" {
		return worldModeNames()
	}
	return playerDiffNames()
}

func (a *App) refresh() {
	in := a.cur
	isPlayer := in != nil && in.Kind == "personnage"
	isWorld := in != nil && in.Kind == "monde"
	canEdit := in != nil && in.Known() && in.Platform != X360Plat
	a.nameEdit.SetEnabled(isPlayer && canEdit)
	a.lifeEdit.SetEnabled(isPlayer && canEdit)
	a.manaEdit.SetEnabled(isPlayer && canEdit)
	a.diffCombo.SetEnabled(isPlayer && canEdit)
	// Modes disponibles selon la plateforme source : Journey seulement pour PC (et conversion vers PC)
	a.modeCombo.SetEnabled(isWorld && canEdit)
	if isPlayer && canEdit {
		a.nameEdit.SetText(in.Name)
		if in.Diff >= 0 && in.Diff <= 3 {
			a.diffCombo.SetCurrentIndex(in.Diff)
		} else {
			a.diffCombo.SetCurrentIndex(-1)
		}
		a.lifeEdit.SetValue(0)
		a.manaEdit.SetValue(0)
	} else {
		a.nameEdit.SetText("")
		a.diffCombo.SetCurrentIndex(-1)
	}
	if isWorld && canEdit {
		if in.Diff >= 0 && in.Diff <= 3 {
			a.modeCombo.SetCurrentIndex(in.Diff)
		} else {
			a.modeCombo.SetCurrentIndex(0)
		}
	} else {
		a.modeCombo.SetCurrentIndex(-1)
	}
	a.saveBtn.SetEnabled(in != nil && in.Platform == PCPlat && in.Known())
	worldOK := isWorld && in.Known() && (in.Platform == PCPlat || in.Platform == WiiUPlat || in.Platform == N3DSPlat)
	a.terraKind.SetEnabled(worldOK)
	a.terraPct.SetEnabled(worldOK)
	a.terraBtn.SetEnabled(worldOK)
	a.mapBtn.SetEnabled(worldOK)
	var lines []string
	for _, t := range targets {
		b := a.btns[t]
		if in == nil {
			b.SetEnabled(false)
			continue
		}
		o := option(in, t)
		b.SetEnabled(o.State == Available)
		mark := map[State]string{Available: T("DISPONIBLE", "AVAILABLE"), NotYet: T("pas encore disponible", "not available yet"), Impossible: T("IMPOSSIBLE", "IMPOSSIBLE"), SamePlatform: "—"}[o.State]
		lines = append(lines, fmt.Sprintf("→ %s : %s (%s)", t, mark, o.Reason))
	}
	a.optBox.SetText(strings.Join(lines, "\r\n"))
}

func (a *App) edits() Edits {
	e := Edits{Diff: -1, Mode: -1}
	if a.cur == nil {
		return e
	}
	if a.cur.Kind == "personnage" {
		e.Name = strings.TrimSpace(a.nameEdit.Text())
		e.Diff = a.diffCombo.CurrentIndex()
		e.Life = int(a.lifeEdit.Value())
		e.Mana = int(a.manaEdit.Value())
	} else {
		e.Mode = a.modeCombo.CurrentIndex()
	}
	return e
}

func (a *App) save(def, filter string, data []byte) {
	dlg := new(walk.FileDialog)
	dlg.Title = T("Enregistrer sous (le fichier d'origine n'est jamais écrasé)", "Save as (the original file is never overwritten)")
	dlg.FilePath = def
	dlg.Filter = filter
	if ok, _ := dlg.ShowSave(a.mw); !ok {
		return
	}
	if sameFile(dlg.FilePath, a.cur.Path) {
		walk.MsgBox(a.mw, T("Refusé", "Refused"), T("Pour protéger votre sauvegarde, il est interdit d'écraser le fichier d'origine. Choisissez un autre nom.", "To protect your save, overwriting the original file is not allowed. Please choose another name."), walk.MsgBoxIconWarning)
		return
	}
	if err := os.WriteFile(dlg.FilePath, data, 0644); err != nil {
		walk.MsgBox(a.mw, T("Erreur", "Error"), err.Error(), walk.MsgBoxIconError)
		return
	}
	a.logf(T("Enregistré : %s (%d octets)", "Saved: %s (%d bytes)"), dlg.FilePath, len(data))
}

func sameFile(a, b string) bool {
	x, e1 := filepath.Abs(a)
	y, e2 := filepath.Abs(b)
	return e1 == nil && e2 == nil && strings.EqualFold(x, y)
}

func (a *App) doConvert(t string) {
	defer func() {
		if r := recover(); r != nil {
			a.logf(T("ERREUR interne : %v", "INTERNAL ERROR: %v"), r)
		}
	}()
	if w := warnText(a.cur, t); w != "" {
		if walk.MsgBox(a.mw, T("Avertissement", "Warning"), w, walk.MsgBoxYesNo|walk.MsgBoxIconWarning) != walk.DlgCmdYes {
			a.logf("%s", T("Conversion annulée.", "Conversion cancelled."))
			return
		}
	}
	out, rep, err := convert(a.cur, t, a.edits())
	if err != nil {
		a.logf(T("ERREUR : %v", "ERROR: %v"), err)
		return
	}
	a.logf("%s", rep)
	flt := T("Personnage Terraria (*.plr)|*.plr", "Terraria character (*.plr)|*.plr")
	if a.cur.Kind == "monde" {
		flt = T("Monde Terraria (*.wld)|*.wld", "Terraria world (*.wld)|*.wld")
	}
	a.save(suggestName(a.cur, t), flt, out)
}

func (a *App) doSave() {
	defer func() {
		if r := recover(); r != nil {
			a.logf(T("ERREUR interne : %v", "INTERNAL ERROR: %v"), r)
		}
	}()
	e := a.edits()
	var out []byte
	var err error
	flt := T("Personnage Terraria (*.plr)|*.plr", "Terraria character (*.plr)|*.plr")
	if a.cur.Kind == "monde" {
		out, err = patchPCWorld(a.cur, e)
		flt = T("Monde Terraria (*.wld)|*.wld", "Terraria world (*.wld)|*.wld")
	} else {
		out, err = patchPCPlayer(a.cur, e)
	}
	if err != nil {
		a.logf(T("ERREUR : %v", "ERROR: %v"), err)
		return
	}
	a.logf("%s", T("Modifications appliquées sur une copie.", "Changes applied to a copy."))
	base := strings.TrimSuffix(filepath.Base(a.cur.Path), filepath.Ext(a.cur.Path))
	ext := filepath.Ext(a.cur.Path)
	a.save(base+"_modifie"+ext, flt, out)
}

func (a *App) doTerra() {
	defer func() {
		if r := recover(); r != nil {
			a.logf(T("ERREUR interne : %v", "INTERNAL ERROR: %v"), r)
		}
	}()
	kind := a.terraKind.CurrentIndex()
	if kind < 0 {
		kind = 0
	}
	pct := int(a.terraPct.Value())
	out, st, err := terraformFile(a.cur, kind, pct)
	if err != nil {
		a.logf(T("ERREUR : %v", "ERROR: %v"), err)
		return
	}
	a.logf("%s", st.Report())
	a.logf("%s", T("Le monde garde son format d'origine (", "The world keeps its original format (")+a.cur.Platform+T("). Coffres, panneaux, PNJ et en-tête sont recopiés tels quels.", "). Chests, signs, NPCs and header are copied unchanged."))
	base := strings.TrimSuffix(filepath.Base(a.cur.Path), filepath.Ext(a.cur.Path))
	ext := filepath.Ext(a.cur.Path)
	suffix := []string{"_pur", "_corruption", "_carmin", "_sacre"}[kind]
	a.save(base+suffix+ext, T("Monde Terraria (*.*)|*.*", "Terraria world (*.*)|*.*"), out)
}

func (a *App) doMap() {
	defer func() {
		if r := recover(); r != nil {
			a.logf(T("ERREUR interne : %v", "INTERNAL ERROR: %v"), r)
		}
	}()
	w, err := readWorld(a.cur)
	if err != nil {
		a.logf(T("ERREUR : %v", "ERROR: %v"), err)
		return
	}
	png, err := renderMapPNG(w)
	if err != nil {
		a.logf(T("ERREUR : %v", "ERROR: %v"), err)
		return
	}
	base := strings.TrimSuffix(filepath.Base(a.cur.Path), filepath.Ext(a.cur.Path))
	a.save(base+"_carte.png", T("Image PNG (*.png)|*.png", "PNG image (*.png)|*.png"), png)
}

func runGUI() {
	a := &App{btns: map[string]*walk.PushButton{}}
	var btnDecl []Widget
	ptrs := map[string]**walk.PushButton{}
	for _, t := range targets {
		t := t
		var pb *walk.PushButton
		ptrs[t] = &pb
		btnDecl = append(btnDecl, PushButton{
			AssignTo:  &pb,
			Text:      T("Convertir → ", "Convert → ") + t,
			Enabled:   false,
			OnClicked: func() { a.doConvert(t) },
		})
	}
	err := MainWindow{
		AssignTo: &a.mw,
		Title:    T("Convertisseur Terraria — mondes et personnages", "Terraria Converter — worlds and characters"),
		MinSize:  Size{Width: 760, Height: 700},
		Layout:   VBox{},
		OnDropFiles: func(files []string) {
			if len(files) > 0 {
				a.load(files[0])
			}
		},
		Children: []Widget{
			Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
				LineEdit{AssignTo: &a.pathEdit, ReadOnly: true, Text: T("Glissez un fichier ici (.wld .plr .w .p) ou cliquez sur Ouvrir…", "Drop a file here (.wld .plr .w .p) or click Open…")},
				PushButton{Text: T("Ouvrir…", "Open…"), OnClicked: func() {
					dlg := new(walk.FileDialog)
					dlg.Title = T("Ouvrir un monde ou un personnage", "Open a world or a character")
					dlg.Filter = T("Tous les fichiers (*.*)|*.*", "All files (*.*)|*.*")
					if ok, _ := dlg.ShowOpen(a.mw); ok {
						a.load(dlg.FilePath)
					}
				}},
			}},
			GroupBox{Title: T("Fichier détecté", "Detected file"), Layout: VBox{}, Children: []Widget{
				TextEdit{AssignTo: &a.infoBox, ReadOnly: true, MinSize: Size{Height: 110}},
			}},
			GroupBox{AssignTo: &a.editGroup, Title: T("Modifications (personnage : nom, difficulté, vie, mana — monde : mode de jeu)", "Edits (character: name, difficulty, life, mana — world: game mode)"), Layout: Grid{Columns: 4}, Children: []Widget{
				Label{Text: T("Nom du personnage :", "Character name:")},
				LineEdit{AssignTo: &a.nameEdit, Enabled: false},
				Label{Text: T("Difficulté :", "Difficulty:")},
				ComboBox{AssignTo: &a.diffCombo, Model: playerDiffNames(), Enabled: false},
				Label{Text: T("Vie max (0 = inchangé) :", "Max life (0 = unchanged):")},
				NumberEdit{AssignTo: &a.lifeEdit, Decimals: 0, Enabled: false},
				Label{Text: T("Mana max (0 = inchangé) :", "Max mana (0 = unchanged):")},
				NumberEdit{AssignTo: &a.manaEdit, Decimals: 0, Enabled: false},
				Label{Text: T("Mode du monde :", "World mode:")},
				ComboBox{AssignTo: &a.modeCombo, Model: worldModeNames(), Enabled: false},
				Label{Text: ""},
				PushButton{AssignTo: &a.saveBtn, Text: T("Enregistrer les modifications (fichier PC)", "Save changes (PC file)"), Enabled: false, OnClicked: func() { a.doSave() }},
			}},
			GroupBox{Title: T("Terraformage du monde (même plateforme) et carte", "World terraforming (same platform) and map"), Layout: HBox{}, Children: []Widget{
				ComboBox{AssignTo: &a.terraKind, Model: []string{T("Purifier (retirer corruption, carmin, sacré)", "Purify (remove corruption, crimson, hallow)"), T("→ Corruption", "→ Corruption"), T("→ Carmin", "→ Crimson"), T("→ Sacré", "→ Hallow")}, CurrentIndex: 0, Enabled: false},
				Label{Text: T("Intensité % :", "Intensity %:")},
				NumberEdit{AssignTo: &a.terraPct, Decimals: 0, Enabled: false},
				PushButton{AssignTo: &a.terraBtn, Text: T("Appliquer et enregistrer…", "Apply and save…"), Enabled: false, OnClicked: func() { a.doTerra() }},
				PushButton{AssignTo: &a.mapBtn, Text: T("Carte du monde (PNG)…", "World map (PNG)…"), Enabled: false, OnClicked: func() { a.doMap() }},
			}},
			GroupBox{Title: T("Conversions (grisées quand elles sont impossibles ou pas encore disponibles)", "Conversions (greyed out when impossible or not available yet)"), Layout: VBox{}, Children: append(btnDecl, TextEdit{AssignTo: &a.optBox, ReadOnly: true, MinSize: Size{Height: 90}})},
			GroupBox{Title: T("Journal", "Log"), Layout: VBox{}, Children: []Widget{
				TextEdit{AssignTo: &a.logBox, ReadOnly: true, VScroll: true, MinSize: Size{Height: 110}},
			}},
		},
	}.Create()
	if err != nil {
		panic(err)
	}
	a.lifeEdit.SetRange(0, 500)
	a.manaEdit.SetRange(0, 200)
	a.terraPct.SetRange(1, 100)
	a.terraPct.SetValue(100)
	for t, p := range ptrs {
		a.btns[t] = *p
	}
	a.refresh()
	a.mw.Run()
} 
