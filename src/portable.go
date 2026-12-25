package main

import (
	"crypto/sha256"

	"fmt"
	"io"
	"os"
	"path/filepath"
)

type component struct{ File, Hash, Inner, Exe, Target, Major string }

var components = []component{
	{"java8.zip", "24c1162da5716dc261a57544a9a97ab302f5b3bd425ebea68769a39a29af3efe", "jdk8u514-b01-jre", "bin/javaw.exe", "Game/java/Vayo-8", "8"},
	{"java17.zip", "739d8f2fd286dc2736d55cc8c9260980baefd275ad48cda242335bb0f08e0795", "jdk-17.0.21.1+2-jre", "bin/javaw.exe", "Game/java/Vayo-17", "17"},
	{"java21.zip", "e15ee1e54a5a3b38027a09cedfa87bc3348d7dd3ce50866dd3d9671d7fffc6c1", "jdk-21.0.13.1+2-jre", "bin/javaw.exe", "Game/java/Vayo-21", "21"},
	{"java25.zip", "3260a1b9899f30ac80d737daafc053042c525249f52d066101fbf81d78d73f25", "jdk-25.0.5.1+2-jre", "bin/javaw.exe", "Game/java/Vayo-25", "25"},
}

func unpackLocal(dir string, c component) error {
	target := join(root, c.Target)
	if exists(join(target, c.Exe)) {
		return nil
	}
	if exists(target) {
		return errf("Папка %s уже существует, но в ней нет %s. Проверь содержимое.", target, c.Exe)
	}
	archive := join(dir, c.File)
	f, e := os.Open(archive)
	if e != nil {
		return errf("Распакуй весь архив Vayolaunch вместе с папкой runtime. Не найден %s", archive)
	}
	h := sha256.New()
	_, e = io.Copy(h, f)
	f.Close()
	if e != nil {
		return e
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != c.Hash {
		return errf("Повреждён файл %s", c.File)
	}
	tmp, e := os.MkdirTemp(root, ".setup-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	folder := join(tmp, "out")
	if e = extract(archive, folder); e != nil {
		return e
	}
	if !exists(join(folder, c.Inner, c.Exe)) {
		return errf("Не найден %s", c.Exe)
	}
	if e = os.MkdirAll(filepath.Dir(target), 0755); e != nil {
		return e
	}
	return os.Rename(join(folder, c.Inner), target)
}
func javaBin(major int) (string, error) {
	path, e := os.Executable()
	if e != nil {
		return "", e
	}
	if major == 16 {
		major = 17
	}
	if major == 0 {
		major = 8
	}
	for _, c := range components {
		if c.Major == fmt.Sprint(major) {
			progress.Store("Подготовка Java " + c.Major)
			if e := unpackLocal(join(filepath.Dir(path), "runtime"), c); e != nil {
				return "", e
			}
			return join(root, c.Target, c.Exe), nil
		}
	}
	return "", errf("Для этой версии нужна Java %d", major)
}
