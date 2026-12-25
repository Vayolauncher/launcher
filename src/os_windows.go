package main

import (
	"errors"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func ptr(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func box(s string, flags uintptr) uintptr {
	n, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(ptr(s))), uintptr(unsafe.Pointer(ptr("Vayolaunch"))), flags)
	return n
}
func showError(s string) { box(s, 16) }
func approve(path string) bool {
	if strings.EqualFold(filepath.VolumeName(path), "C:") {
		return box("Сейчас выбран диск C. Чтобы хранить игру на другом диске, нажми «Нет», перенеси Vayolaunch.exe в нужную папку и запусти снова.\n\nРазрешить установку в "+path+"?", 4|32|256) == 6
	}
	return true
}
func openPath(path string) error {
	n, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(ptr("open"))), uintptr(unsafe.Pointer(ptr(path))), 0, 0, 1)
	if n <= 32 {
		return errors.New("Windows не смогла открыть " + path)
	}
	return nil
}

var hold syscall.Handle

func lockData() error {
	var e error
	hold, e = syscall.CreateFile(ptr(join(root, ".lock")), syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if e != nil {
		return errors.New("Папка занята или недоступна. Закрой предыдущее окно Vayolaunch и повтори запуск через пару минут.")
	}
	return nil
}
