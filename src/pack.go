package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type packEntry struct {
	Path      string
	Hashes    struct{ SHA512 string }
	Downloads []string
	Env       struct{ Client string }
}
type packIndex struct {
	Game, Name    string
	FormatVersion int
	Dependencies  map[string]string
	Files         []packEntry
}

func unpackPack(path, mc string) (string, error) {
	z, e := zip.OpenReader(path)
	if e != nil {
		return "", e
	}
	defer z.Close()
	index, e := z.Open("modrinth.index.json")
	if e != nil {
		return "", e
	}
	defer index.Close()
	var spec packIndex
	if json.NewDecoder(io.LimitReader(index, 16<<20)).Decode(&spec) != nil || spec.Game != "minecraft" || spec.FormatVersion != 1 || spec.Dependencies["minecraft"] != mc || len(spec.Files) > 5000 {
		return "", errors.New("Неподходящий формат или версия сборки")
	}
	build := spec.Dependencies["fabric-loader"]
	loader := "Vanilla"
	for k := range spec.Dependencies {
		if k != "minecraft" && k != "fabric-loader" && k != "forge" {
			return "", errors.New("Эта сборка требует другого загрузчика. Выбери сборку Forge, Fabric или Vanilla")
		}
	}
	if build != "" {
		if !validID(build) {
			return "", errors.New("Неизвестная версия Fabric")
		}
		loader = "Fabric"
	}
	if fv, has := spec.Dependencies["forge"]; has {
		if build != "" || !forgeVersion.MatchString(fv) || forgeBuilds[mc].Build == "" {
			return "", errors.New("Эта сборка требует неподдерживаемой версии Forge")
		}
		build, loader = fv, "Forge"
	}
	name := strings.NewReplacer("#", "", "\\", "", "\r", "", "\n", "").Replace(spec.Name)
	p, e := newProfile(mc, name, loader, false)
	if e != nil {
		return "", e
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(p.dir())
		}
	}()
	p.Build = build
	seen := map[string]bool{}
	for _, f := range spec.Files {
		key := strings.ToLower(f.Path)
		if !safePath(f.Path) || seen[key] {
			return "", errors.New("Некорректный путь в сборке")
		}
		seen[key] = true
	}
	e = parallel("Установка сборки", len(spec.Files), func(i int) error {
		f := spec.Files[i]
		if f.Env.Client == "unsupported" || f.Env.Client == "optional" {
			return nil
		}
		dest := join(p.game(), f.Path)
		if e := os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
			return e
		}
		var last error
		for _, link := range f.Downloads {
			u, err := url.Parse(link)
			if err != nil || u.Scheme != "https" || u.User != nil || u.Host != "cdn.modrinth.com" && u.Host != "cdn-raw.modrinth.com" {
				continue
			}
			if last = download(link, dest, f.Hashes.SHA512); last == nil {
				return nil
			}
			os.Remove(dest)
		}
		if last != nil {
			return errf("%s · %w", f.Path, last)
		}
		return fmt.Errorf("Для %s нужен сторонний источник вне каталога Modrinth", f.Path)
	})
	if e != nil {
		return "", e
	}
	var sum uint64
	for _, prefix := range []string{"overrides/", "client-overrides/"} {
		for _, f := range z.File {
			if !strings.HasPrefix(f.Name, prefix) || f.FileInfo().IsDir() {
				continue
			}
			rel := strings.TrimPrefix(f.Name, prefix)
			if !safePath(rel) || f.Mode()&os.ModeSymlink != 0 || f.UncompressedSize64 > 128<<20 {
				return "", errors.New("Неподдерживаемый файл сборки")
			}
			sum += f.UncompressedSize64
			if sum > 1<<30 {
				return "", errors.New("Слишком большой объём дополнительных файлов")
			}
			in, e := f.Open()
			if e != nil {
				return "", e
			}
			b, e := io.ReadAll(io.LimitReader(in, 128<<20))
			in.Close()
			if e != nil {
				return "", e
			}
			if e = write(join(p.game(), rel), b); e != nil {
				return "", e
			}
		}
	}
	if e = save(join(p.dir(), "profile.json"), p); e != nil {
		return "", e
	}
	ok = true
	return p.ID, nil
}
