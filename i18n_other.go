//go:build !windows

package main

import (
	"os"
	"strings"
)

func systemLang() string {
	if strings.HasPrefix(os.Getenv("LANG"), "fr") {
		return "fr"
	}
	return "en"
}
