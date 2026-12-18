//go:build darwin || linux || freebsd || openbsd || netbsd || dragonfly

package main

import (
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

func terminalWidth(file *os.File) int {
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if locale := strings.ToUpper(os.Getenv(key)); locale != "" {
			if !strings.Contains(locale, "UTF-8") && !strings.Contains(locale, "UTF8") {
				return 0
			}
			break
		}
	}
	size, err := unix.IoctlGetWinsize(int(file.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		return 0
	}
	return int(size.Col)
}
