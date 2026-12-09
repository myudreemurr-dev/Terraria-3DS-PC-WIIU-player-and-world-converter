//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	initLang()
	if len(os.Args) >= 5 && os.Args[1] == "conv" {
		raw, _ := os.ReadFile(os.Args[2])
		in := detect(os.Args[2], raw)
		tg := os.Getenv("TARGET")
		if tg == "" {
			tg = "PC"
		}
		out, rep, err := convert(in, tg, Edits{Diff: -1, Mode: -1})
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		os.WriteFile(os.Args[3], out, 0644)
		fmt.Println(rep)
	}
	if len(os.Args) >= 4 && os.Args[1] == "terra" {
		raw, _ := os.ReadFile(os.Args[2])
		in := detect(os.Args[2], raw)
		kind, pct := 0, 100
		if len(os.Args) > 4 {
			fmt.Sscan(os.Args[4], &kind)
		}
		if len(os.Args) > 5 {
			fmt.Sscan(os.Args[5], &pct)
		}
		out, st, err := terraformFile(in, kind, pct)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		os.WriteFile(os.Args[3], out, 0644)
		fmt.Println(st.Report(), st.Tiles, st.Walls)
	}
	if len(os.Args) >= 4 && os.Args[1] == "map" {
		raw, _ := os.ReadFile(os.Args[2])
		in := detect(os.Args[2], raw)
		w, err := readWorld(in)
		if err == nil {
			var b []byte
			b, err = renderMapPNG(w)
			if err == nil {
				os.WriteFile(os.Args[3], b, 0644)
				fmt.Println("carte", w.W, w.H, len(b))
			}
		}
		if err != nil {
			fmt.Println(err)
		}
	}
	if len(os.Args) >= 3 && os.Args[1] == "info" {
		raw, _ := os.ReadFile(os.Args[2])
		in := detect(os.Args[2], raw)
		fmt.Printf("%q %q nom=%q v=%d %dx%d diff=%q extra=%q err=%q\n", in.Kind, in.Platform, in.Name, in.Version, in.W, in.H, in.DiffText, in.Extra, in.Err)
		for _, o := range options(in) {
			fmt.Println("  ->", o.Target, o.State, o.Reason)
		}
	}
	if len(os.Args) >= 4 && os.Args[1] == "p2pc" {
		raw, _ := os.ReadFile(os.Args[2])
		pl, err := parseWiiUPlayer(raw)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		b := buildPCPlayerPlain(pl, PCPlayerOpts{}, &PlayerReport{})
		os.WriteFile(os.Args[3], b, 0644)
		fmt.Println("ok", pl.Name, len(b))
	}
	if len(os.Args) >= 4 && os.Args[1] == "w2pc" {
		raw, _ := os.ReadFile(os.Args[2])
		w, err := parseWiiUWorld(raw)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		var guid []byte
		if len(os.Args) > 4 {
			g, _ := os.ReadFile(os.Args[4])
			guid = g
		}
		out, err := writePCWorld(w, PCWorldOpts{GUID: guid})
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		os.WriteFile(os.Args[3], out, 0644)
		fmt.Println("ok", w.W, w.H, len(w.Chests), len(w.Signs), len(w.NPCs), len(out))
	}
}
