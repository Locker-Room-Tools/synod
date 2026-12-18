//go:build !darwin && !linux && !freebsd && !openbsd && !netbsd && !dragonfly && !windows

package main

import "os"

func terminalWidth(*os.File) int { return 0 }
