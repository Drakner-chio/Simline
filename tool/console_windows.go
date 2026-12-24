package main

import "syscall"

// The console shows umlauts only in UTF-8.
func init() { syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleOutputCP").Call(65001) }
