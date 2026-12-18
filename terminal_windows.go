package main

import (
	"os"

	"golang.org/x/sys/windows"
)

func terminalWidth(file *os.File) int {
	handle := windows.Handle(file.Fd())
	var mode uint32
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleMode(handle, &mode) != nil || mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING == 0 {
		return 0
	}
	if cp, err := windows.GetConsoleOutputCP(); err != nil || cp != 65001 {
		return 0
	}
	if windows.GetConsoleScreenBufferInfo(handle, &info) != nil {
		return 0
	}
	return int(info.Window.Right - info.Window.Left + 1)
}
