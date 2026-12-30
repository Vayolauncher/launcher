package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

func defenderScan(path string) error {
	exe := filepath.Join(os.Getenv("ProgramFiles"), "Windows Defender", "MpCmdRun.exe")
	cmd := exec.Command(exe, "-Scan", "-ScanType", "3", "-File", path, "-DisableRemediation")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if cmd.Run() != nil {
		return errors.New("Defender обнаружил угрозу или не смог завершить проверку. Мод не установлен")
	}
	return nil
}

func browseGame() (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("OleInitialize").Call(0)
	if hr > 1 {
		return "", errors.New("Вставь путь к папке вручную")
	}
	defer ole.NewProc("OleUninitialize").Call()
	shell := syscall.NewLazyDLL("shell32.dll")
	var name, path [260]uint16
	bi := struct {
		owner, root     uintptr
		display, title  *uint16
		flags           uint32
		callback, param uintptr
		image           int32
	}{display: &name[0], title: ptr("Выбери папку Minecraft"), flags: 0x51}
	item, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
	if item == 0 {
		return "", nil
	}
	defer ole.NewProc("CoTaskMemFree").Call(item)
	ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(item, uintptr(unsafe.Pointer(&path[0])))
	if ok == 0 {
		return "", errors.New("Вставь путь вручную")
	}
	return syscall.UTF16ToString(path[:]), nil
}

func browseJar() (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var file [32768]uint16
	filter := []uint16{'J', 'A', 'R', 0, '*', '.', 'j', 'a', 'r', 0, 0}
	type openFile struct {
		size                           uint32
		owner, instance                uintptr
		filter, custom                 *uint16
		maxCustom, index               uint32
		file                           *uint16
		maxFile                        uint32
		fileTitle                      *uint16
		maxTitle                       uint32
		initial, title                 *uint16
		flags                          uint32
		offset, extension              uint16
		def                            *uint16
		data, hook, template, reserved uintptr
		reserved2, flagsEx             uint32
	}
	dlg := openFile{filter: &filter[0], file: &file[0], maxFile: uint32(len(file)), title: ptr("Выбери мод Minecraft"), flags: 0x80000 | 0x1000 | 0x800 | 0x8 | 0x4}
	dlg.size = uint32(unsafe.Sizeof(dlg))
	dll := syscall.NewLazyDLL("comdlg32.dll")
	ok, _, _ := dll.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&dlg)))
	if ok == 0 {
		code, _, _ := dll.NewProc("CommDlgExtendedError").Call()
		if code != 0 {
			return "", errors.New("Вставь путь к файлу вручную")
		}
		return "", nil
	}
	return syscall.UTF16ToString(file[:]), nil
}
