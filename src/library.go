package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type localItem struct {
	Name, Kind string
	Size       int64
	Off        bool
	Date       string
}

func singleName(s string) bool {
	return filepath.IsLocal(s) && s != "." && filepath.Base(s) == s && !strings.ContainsAny(s, "/\\:\x00") && strings.TrimRight(s, ". ") == s
}
func localFolder(p Profile, kind string, off bool) string {
	if kind == "world" {
		return join(p.game(), "saves")
	}
	if kind == "backup" {
		return join(p.dir(), "backups")
	}
	if off {
		return join(p.dir(), "disabled", folders[kind])
	}
	return join(p.game(), folders[kind])
}
func localList(p Profile) ([]localItem, error) {
	items := []localItem{}
	for _, kind := range []string{"mod", "resourcepack", "shader", "world", "backup"} {
		for _, off := range []bool{false, true} {
			world := kind == "world" || kind == "backup"
			if world && off {
				continue
			}
			dir := localFolder(p, kind, off)
			entries, e := os.ReadDir(dir)
			if os.IsNotExist(e) {
				continue
			}
			if e != nil {
				return nil, e
			}
			for _, f := range entries {
				if !singleName(f.Name()) || strings.HasPrefix(f.Name(), ".") {
					continue
				}
				info, e := f.Info()
				if e != nil {
					return nil, e
				}
				if world {
					if !info.IsDir() {
						continue
					}
					info, e = os.Lstat(join(dir, f.Name(), "level.dat"))
					if e != nil || !info.Mode().IsRegular() {
						continue
					}
				} else if !(info.Mode().IsRegular() && strings.EqualFold(filepath.Ext(f.Name()), exts[kind])) && !(info.IsDir() && kind != "mod") {
					continue
				}
				size := info.Size()
				if info.IsDir() || world {
					size = -1
				}
				items = append(items, localItem{f.Name(), kind, size, off, info.ModTime().Format("02.01.2006 · 15:04")})
			}
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name) })
	return items, nil
}
func safeDirectory(dir string) error {
	if e := os.MkdirAll(dir, 0755); e != nil {
		return e
	}
	info, e := os.Lstat(dir)
	if e != nil {
		return e
	}
	if !info.IsDir() {
		return errors.New("Выбери обычную папку без ссылок")
	}
	return nil
}
func toggleLocal(p Profile, r Request) error {
	if folders[r.Kind] == "" || !singleName(r.Name) {
		return errors.New("Проверь имя дополнения")
	}
	from, to := localFolder(p, r.Kind, r.Off), localFolder(p, r.Kind, !r.Off)
	if e := safeDirectory(from); e != nil {
		return e
	}
	if e := safeDirectory(to); e != nil {
		return e
	}
	src, dst := join(from, r.Name), join(to, r.Name)
	f, e := os.Lstat(src)
	if e != nil {
		return e
	}
	if !(f.Mode().IsRegular() && strings.EqualFold(filepath.Ext(r.Name), exts[r.Kind])) && !(f.IsDir() && r.Kind != "mod") {
		return errors.New("Недопустимый формат дополнения")
	}
	if _, e = os.Lstat(dst); !os.IsNotExist(e) {
		return errors.New("В целевой папке уже есть файл с таким именем")
	}
	return os.Rename(src, dst)
}

// Copy through a temporary directory, keeping the previous world intact.
func copyWorld(p Profile, name string, restore bool) (string, error) {
	if !singleName(name) || strings.HasPrefix(name, ".") {
		return "", errors.New("Некорректное имя мира")
	}
	a, b := "world", "backup"
	if restore {
		a, b = b, a
	}
	source, dest := localFolder(p, a, false), localFolder(p, b, false)
	if e := safeDirectory(source); e != nil {
		return "", e
	}
	if e := safeDirectory(dest); e != nil {
		return "", e
	}
	src := join(source, name)
	if info, e := os.Lstat(join(src, "level.dat")); e != nil || !info.Mode().IsRegular() {
		return "", errors.New("Файл level.dat не найден")
	}
	stage, e := os.MkdirTemp(dest, ".copy-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(stage)
	progress.Store("Копирую мир · " + name)
	e = filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if !filepath.IsLocal(rel) {
			return errors.New("Путь за пределами мира")
		}
		if d.IsDir() {
			return os.MkdirAll(join(stage, rel), 0755)
		}
		if !d.Type().IsRegular() {
			return errors.New("В мире найдена ссылка или специальный файл. Копирование отменено")
		}
		if rel == "session.lock" {
			return nil
		}
		return importCopy(path, join(stage, rel))
	})
	if e != nil {
		return "", e
	}
	suffix := time.Now().Format("2006-01-02_15-04-05")
	if restore {
		suffix = "копия"
	}
	for i := 1; i <= 1000; i++ {
		leaf := name + " - " + suffix
		if i > 1 {
			leaf += fmt.Sprintf(" (%d)", i)
		}
		dst := join(dest, leaf)
		if _, err := os.Lstat(dst); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return "", err
		}
		return leaf, os.Rename(stage, dst)
	}
	return "", errors.New("Слишком много одноимённых копий")
}

func checkJar(path, loader string) error {
	z, e := zip.OpenReader(path)
	if e != nil {
		return errors.New("Не удалось прочитать JAR")
	}
	defer z.Close()
	meta := map[string]string{"Fabric": "fabric.mod.json", "Forge": "META-INF/mods.toml"}[loader]
	for _, f := range z.File {
		if f.Name == meta && f.UncompressedSize64 > 0 {
			return nil
		}
	}
	return fmt.Errorf("Нет метаданных %s. Проверь загрузчик мода", loader)
}
func installLocal(p Profile, raw string) error {
	if p.Loader != "Fabric" && p.Loader != "Forge" {
		return errors.New("Выбери профиль Fabric или Forge")
	}
	path, e := localSource(raw)
	if e != nil {
		return e
	}
	name := filepath.Base(path)
	info, e := os.Stat(path)
	if e != nil || !info.Mode().IsRegular() || !singleName(name) || !strings.EqualFold(filepath.Ext(name), ".jar") || info.Size() > 512<<20 {
		return errors.New("Выбери файл .jar до 512 МБ")
	}
	if strings.Contains(strings.ToLower(name), "senorbestia") {
		return errors.New("Для Señor Bestia используй отдельную кнопку в разделе «Мои профили»")
	}
	dir, e := os.MkdirTemp(root, "scan-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	tmp := join(dir, name)
	if e = importCopy(path, tmp); e != nil {
		return e
	}
	progress.Store("Проверка Microsoft Defender…")
	if e = defenderScan(tmp); e != nil {
		return e
	}
	if e = checkJar(tmp, p.Loader); e != nil {
		return e
	}
	target := localFolder(p, "mod", false)
	if e = safeDirectory(target); e != nil {
		return e
	}
	if exists(join(localFolder(p, "mod", true), name)) {
		return errors.New("Мод уже есть в отключённых")
	}
	return importCopy(tmp, join(target, name))
}
