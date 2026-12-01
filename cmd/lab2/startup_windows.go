//go:build cgo

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func showStartupError(err error) {
	title, _ := windows.UTF16PtrFromString("Экзаменационные билеты")
	message, _ := windows.UTF16PtrFromString(err.Error())
	box := windows.NewLazySystemDLL("user32.dll").NewProc("MessageBoxW")
	box.Call(0, uintptr(unsafe.Pointer(message)), uintptr(unsafe.Pointer(title)), 0x10)
}
