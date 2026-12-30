package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func localSource(raw string) (string, error) {
	path := filepath.Clean(strings.Trim(strings.TrimSpace(raw), "\""))
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) {
		return "", errors.New("Укажи полный путь на локальном диске")
	}
	return filepath.EvalSymlinks(path)
}

func importCopy(src, dst string) error {
	in, e := os.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	if e = os.MkdirAll(filepath.Dir(dst), 0755); e != nil {
		return e
	}
	out, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	end := out.Close()
	if e != nil || end != nil {
		os.Remove(dst)
	}
	if e != nil {
		return e
	}
	return end
}

func importGame(r Request) (Profile, error) {
	var p Profile
	path, e := localSource(r.Query)
	if e != nil {
		return p, e
	}
	if r.Action == "bestia" {
		return bestia(path)
	}
	if r.Mods && r.Loader == "Vanilla" {
		return p, errors.New("Для модов выбери Forge или Fabric")
	}
	for _, sub := range []string{".minecraft", "minecraft"} {
		if f, err := os.Lstat(join(path, sub)); err == nil && f.IsDir() {
			path = join(path, sub)
			break
		}
	}
	if r.Name == "" {
		r.Name = "Импорт · " + r.Loader + " " + r.MC
	}
	p, e = newProfile(r.MC, r.Name, r.Loader, false)
	if e != nil {
		return p, e
	}
	done := false
	defer func() {
		if !done {
			os.RemoveAll(p.dir())
		}
	}()
	dst, e := filepath.EvalSymlinks(p.game())
	if e != nil {
		return p, e
	}
	if rel, err := filepath.Rel(path, dst); err == nil && filepath.IsLocal(rel) {
		return p, errors.New("Выбери папку игры, не содержащую Vayolaunch")
	}
	dirs := []string{"saves", "screenshots", "resourcepacks", "shaderpacks", "texturepacks", "options.txt", "servers.dat", "optionsof.txt", "optionsshaders.txt"}
	if r.Mods {
		dirs = append(dirs, "mods", "config", "defaultconfigs")
	}
	count := 0
	for _, sub := range dirs {
		base := join(path, sub)
		if _, err := os.Lstat(base); os.IsNotExist(err) {
			continue
		}
		progress.Store("Импорт · " + sub)
		e = filepath.WalkDir(base, func(file string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() {
				return fmt.Errorf("Не удалось перенести ссылку или специальный файл %s", file)
			}
			rel, err := filepath.Rel(path, file)
			if err != nil {
				return err
			}
			if !filepath.IsLocal(rel) {
				return errors.New("Недопустимый путь")
			}
			if sub == "mods" && !strings.EqualFold(filepath.Ext(file), ".jar") {
				return nil
			}
			count++
			return importCopy(file, join(dst, rel))
		})
		if e != nil {
			return p, e
		}
	}
	if count == 0 {
		return p, errors.New("Нет выбранных данных. Укажи папку с saves, options.txt или другими данными Minecraft")
	}
	done = true
	return p, nil
}

func bestia(path string) (Profile, error) {
	var p Profile
	info, e := os.Stat(path)
	if e != nil || !info.Mode().IsRegular() || info.Size() != 45207087 || !strings.EqualFold(filepath.Base(path), "senorbestia-1.0.0.jar") {
		return p, errors.New("Нужен оригинальный senorbestia-1.0.0.jar (45 207 087 байт)")
	}
	dir, e := os.MkdirTemp(root, "scan-")
	if e != nil {
		return p, e
	}
	defer os.RemoveAll(dir)
	tmp := join(dir, "senorbestia-1.0.0.jar")
	if e = importCopy(path, tmp); e != nil {
		return p, e
	}
	progress.Store("Проверка Microsoft Defender…")
	if e = defenderScan(tmp); e != nil {
		return p, e
	}
	z, e := zip.OpenReader(tmp)
	if e != nil {
		return p, e
	}
	defer z.Close()
	f, e := z.Open("META-INF/mods.toml")
	if e != nil {
		return p, errors.New("Нет описания мода Forge")
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 65536))
	if e != nil || !strings.Contains(strings.ToLower(string(b)), "bestia") {
		return p, errors.New("Не удалось распознать Señor Bestia")
	}
	p, e = newProfile("1.20.1", "Señor Bestia", "Forge", false)
	if e != nil {
		return p, e
	}
	if e = importCopy(tmp, join(p.game(), "mods", filepath.Base(tmp))); e != nil {
		os.RemoveAll(p.dir())
	}
	return p, e
}
