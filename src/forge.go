package main

import (
	"archive/zip"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

//go:embed data/forge.json
var forgeCatalog []byte
var forgeBuilds map[string]struct{ Build, SHA1 string }
var forgeVersion = regexp.MustCompile(`^[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,4}$`)

func init() {
	if json.Unmarshal(forgeCatalog, &forgeBuilds) != nil {
		panic("Forge")
	}
}
func forgeMain(s string) bool {
	return s == "cpw.mods.bootstraplauncher.BootstrapLauncher" || s == "net.minecraftforge.bootstrap.ForgeBootstrap" || s == "net.minecraftforge.bootstrap.BootstrapLauncher"
}
func forgeInstaller(p Profile) (piece, error) {
	b, ok := forgeBuilds[p.MC]
	if !ok {
		return piece{}, errors.New("Для этой версии не добавлен Forge")
	}
	if p.Build == "" {
		p.Build = b.Build
	}
	if !forgeVersion.MatchString(p.Build) {
		return piece{}, errors.New("Неверная версия Forge")
	}
	v := p.MC + "-" + p.Build
	filename := "forge-" + v + "-installer.jar"
	target := join(root, "Game", "cache", "forge", filename)
	u := "https://maven.minecraftforge.net/net/minecraftforge/forge/" + v + "/" + filename
	// A Modrinth pack can request a different, exact Forge build.
	if p.Build != b.Build {
		checksum := target + ".sha1"
		raw, e := os.ReadFile(checksum)
		if e != nil {
			raw, e = get(u+".sha1", 2048)
			if e != nil {
				return piece{}, errf("Forge %s · %w", v, e)
			}
			if !shaPattern.MatchString(strings.TrimSpace(string(raw))) {
				return piece{}, errors.New("Не получена контрольная сумма Forge")
			}
			if e = write(checksum, raw); e != nil {
				return piece{}, e
			}
		}
		b.SHA1 = strings.TrimSpace(string(raw))
	}
	return piece{artifact{URL: u, SHA1: b.SHA1}, target}, nil
}

func forgeDescription(path, mc string) (*metadata, error) {
	z, e := zip.OpenReader(path)
	if e != nil {
		return nil, e
	}
	defer z.Close()
	f, e := z.Open("version.json")
	if e != nil {
		return nil, e
	}
	defer f.Close()
	var m metadata
	if json.NewDecoder(io.LimitReader(f, 4<<20)).Decode(&m) != nil || !validID(m.ID) || m.InheritsFrom != mc || !forgeMain(m.MainClass) {
		return nil, errors.New("Установщик Forge не подходит к этой версии")
	}
	return &m, nil
}

func forgeProfile(p Profile, mc metadata) (*metadata, error) {
	progress.Store("Проверяю установщик Forge " + p.Build)
	x, e := forgeInstaller(p)
	if e != nil {
		return nil, e
	}
	if e = obtain(x); e != nil {
		return nil, errf("Forge · %w", e)
	}
	m, e := forgeDescription(x.dest, p.MC)
	if e != nil {
		return nil, e
	}
	base := join(root, "Game", "cache")
	marker := x.dest + ".ready"
	ready, _ := os.ReadFile(marker)
	installed := string(ready) == x.a.SHA1 && exists(join(base, "versions", m.ID, m.ID+".json"))
	if installed {
		for _, l := range m.Libraries {
			a := l.Downloads.Artifact
			if a.URL == "" && (!safePath(a.Path) || !verifyFile(join(base, "libraries", a.Path), a)) {
				installed = false
				break
			}
		}
	}
	if installed {
		return m, nil
	}
	progress.Store("Подготавливаю клиент Minecraft для Forge")
	if e = obtain(piece{mc.Downloads.Client, join(base, "versions", p.MC, p.MC+".jar")}); e != nil {
		return nil, e
	}
	profile := join(base, "launcher_profiles.json")
	if !exists(profile) {
		if e = save(profile, Object{"profiles": Object{}, "settings": Object{}}); e != nil {
			return nil, e
		}
	}
	java, e := javaBin(mc.JavaVersion.MajorVersion)
	if e != nil {
		return nil, e
	}
	progress.Store("Устанавливаю Forge " + p.Build + " · первый запуск может занять несколько минут")
	logpath := join(base, "forge", "installation.log")
	log, e := os.Create(logpath)
	if e != nil {
		return nil, e
	}
	defer log.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, java, "-Djava.awt.headless=true", "-Djava.io.tmpdir="+join(root, "Temp"), "-Duser.home="+base, "-jar", x.dest, "--installClient", base)
	cmd.Dir = base
	cmd.Env = append(os.Environ(), "APPDATA="+base, "LOCALAPPDATA="+base)
	cmd.Stdout = log
	cmd.Stderr = log
	if e = cmd.Run(); e != nil {
		return nil, errf("Не удалось установить Forge · %v. Журнал в %s", e, logpath)
	}
	if !exists(join(base, "versions", m.ID, m.ID+".json")) {
		return nil, errf("Forge не создал профиль. Журнал в %s", logpath)
	}
	if e = write(marker, []byte(x.a.SHA1)); e != nil {
		return nil, e
	}
	return m, nil
}
