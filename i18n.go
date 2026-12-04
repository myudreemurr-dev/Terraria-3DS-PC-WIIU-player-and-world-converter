package main

import (
	"os"
	"strings"
)

// defLang peut être imposé à la compilation : -ldflags "-X main.defLang=en"
var defLang = ""

var lang = "fr"

// T renvoie le texte dans la langue courante.
func T(fr, en string) string {
	if lang == "en" {
		return en
	}
	return fr
}

func initLang() {
	l := defLang
	for i, a := range os.Args {
		if (a == "--lang" || a == "-lang") && i+1 < len(os.Args) {
			l = os.Args[i+1]
		}
	}
	if l == "" {
		l = systemLang()
	}
	if strings.HasPrefix(strings.ToLower(l), "fr") {
		lang = "fr"
	} else {
		lang = "en"
	}
}

func playerDiffNames() []string {
	return []string{T("Classique (Softcore)", "Classic (Softcore)"), "Mediumcore", "Hardcore", T("Voyage (Journey)", "Journey")}
}
func worldModeNames() []string {
	return []string{T("Classique", "Classic"), "Expert", T("Maître", "Master"), T("Voyage (Journey)", "Journey")}
}
func kindLabel(k string) string {
	switch k {
	case "monde":
		return T("monde", "world")
	case "personnage":
		return T("personnage", "character")
	}
	return k
}
