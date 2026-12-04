//go:build windows

package main

import "syscall"

// systemLang : langue de l'interface Windows (« fr » ou « en »).
func systemLang() string {
	if k, err := syscall.LoadDLL("kernel32.dll"); err == nil {
		if p, err := k.FindProc("GetUserDefaultUILanguage"); err == nil {
			r, _, _ := p.Call()
			if r&0x3ff == 0x0c { // LANG_FRENCH
				return "fr"
			}
		}
	}
	return "en"
}
