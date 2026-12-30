package main

import (
	"archive/zip"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var running atomic.Bool
var gameMessage atomic.Value

type artifact struct {
	URL, SHA1, Path, ID string
	Size                int64
}
type rule struct {
	Action   string
	OS       struct{ Name, Arch, Version string }
	Features map[string]bool
}
type library struct {
	Name, URL, SHA1 string
	Rules           []rule
	Downloads       struct {
		Artifact    artifact
		Classifiers map[string]artifact
	}
	Natives map[string]string
}
type metadata struct {
	ID, MainClass, MinecraftArguments, Type, InheritsFrom string
	JavaVersion                                           struct{ MajorVersion int }
	AssetIndex                                            artifact
	Downloads                                             struct{ Client artifact }
	Logging                                               struct {
		Client struct {
			File     artifact
			Argument string
		}
	}
	Libraries []library
	Arguments struct{ JVM, Game []json.RawMessage }
}
type assetList struct {
	Virtual   bool
	Resources bool `json:"map_to_resources"`
	Objects   map[string]struct {
		Hash string
		Size int64
	}
}
type piece struct {
	a    artifact
	dest string
}
type launchPlan struct {
	main, base, game, natives, assets, index, legacy, version, kind, logArg string
	java                                                                    int
	files                                                                   []piece
	classpath, nativeJars, jvm, args                                        []string
}

func safePath(s string) bool {
	return filepath.IsLocal(s) && !strings.ContainsAny(s, "\\:\x00") && !strings.HasPrefix(s, "/") && !strings.Contains("/"+s+"/", "/../") && !strings.Contains("/"+s+"/", "/./")
}
func permitted(address string) bool {
	u, e := url.Parse(address)
	if e != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	switch u.Host {
	case "piston-meta.mojang.com", "piston-data.mojang.com", "launchermeta.mojang.com", "launcher.mojang.com", "resources.download.minecraft.net", "libraries.minecraft.net", "maven.fabricmc.net", "maven.minecraftforge.net", "meta.fabricmc.net", "repo.maven.apache.org":
		return true
	}
	return false
}

var shaPattern = regexp.MustCompile("^[a-f0-9]{40}$")

func verifyFile(path string, a artifact) bool {
	f, e := os.Open(path)
	if e != nil {
		return false
	}
	defer f.Close()
	if a.Size > 0 {
		if st, e := f.Stat(); e != nil || st.Size() != a.Size {
			return false
		}
	}
	h := sha1.New()
	_, e = io.Copy(h, f)
	return e == nil && fmt.Sprintf("%x", h.Sum(nil)) == a.SHA1
}
func obtain(x piece) error {
	a := x.a
	if !permitted(a.URL) {
		return errf("Неизвестный адрес загрузки · %s", a.URL)
	}
	if a.SHA1 == "" && strings.HasPrefix(a.URL, "https://maven.fabricmc.net/") {
		hashfile := x.dest + ".sha1"
		b, e := os.ReadFile(hashfile)
		if e != nil {
			b, e = get(a.URL+".sha1", 2048)
			if e != nil {
				return e
			}
			if e = write(hashfile, b); e != nil {
				return e
			}
		}
		if fields := strings.Fields(string(b)); len(fields) > 0 {
			a.SHA1 = fields[0]
		}
	}
	if !shaPattern.MatchString(a.SHA1) {
		return errf("Нет контрольной суммы для %s", filepath.Base(x.dest))
	}
	if verifyFile(x.dest, a) {
		return nil
	}
	if e := os.MkdirAll(filepath.Dir(x.dest), 0755); e != nil {
		return e
	}
	stream, e := fetch(a.URL)
	if e != nil {
		return e
	}
	defer stream.Close()
	tmp, e := os.CreateTemp(filepath.Dir(x.dest), ".part-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	hash := sha1.New()
	n, e := io.Copy(io.MultiWriter(tmp, hash), io.LimitReader(stream, 1<<30))
	ce := tmp.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if a.Size > 0 && n != a.Size || fmt.Sprintf("%x", hash.Sum(nil)) != a.SHA1 {
		return errf("Не совпала контрольная сумма %s", filepath.Base(x.dest))
	}
	return os.Rename(tmp.Name(), x.dest)
}
func parallel(label string, total int, fn func(int) error) error {
	if total == 0 {
		return nil
	}
	var next, done atomic.Int64
	var failure error
	var once sync.Once
	var wg sync.WaitGroup
	var stopped atomic.Bool
	for range min(total, 10) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for !stopped.Load() {
				i := int(next.Add(1) - 1)
				if i >= total {
					return
				}
				if e := fn(i); e != nil {
					once.Do(func() { failure = e; stopped.Store(true) })
					return
				}
				progress.Store(fmt.Sprintf("%s · %d / %d", label, done.Add(1), total))
			}
		}()
	}
	wg.Wait()
	return failure
}
func files(label string, items []piece) error {
	unique := []piece{}
	seen := map[string]bool{}
	for _, x := range items {
		if !seen[x.dest] {
			unique = append(unique, x)
			seen[x.dest] = true
		}
	}
	return parallel(label, len(unique), func(i int) error {
		var e error
		for k := 0; k < 3; k++ {
			if k > 0 {
				time.Sleep(time.Second * time.Duration(k))
			}
			e = obtain(unique[i])
			if e == nil {
				return nil
			}
		}
		return errf("%s · %s · %w", label, filepath.Base(unique[i].dest), e)
	})
}
func allowed(rules []rule) bool {
	ok := len(rules) == 0
outer:
	for _, r := range rules {
		if r.OS.Name != "" && r.OS.Name != "windows" || r.OS.Arch != "" && r.OS.Arch != "amd64" && r.OS.Arch != "x86_64" {
			continue
		}
		if r.OS.Version != "" {
			matched, _ := regexp.MatchString(r.OS.Version, "10.0")
			if !matched {
				continue
			}
		}
		for _, v := range r.Features {
			if v {
				continue outer
			}
		}
		ok = r.Action == "allow"
	}
	return ok
}
func unpackArgs(items []json.RawMessage) []string {
	var out []string
	for _, b := range items {
		var s string
		if json.Unmarshal(b, &s) == nil {
			out = append(out, s)
			continue
		}
		var obj struct {
			Rules []rule
			Value json.RawMessage
		}
		if json.Unmarshal(b, &obj) != nil || !allowed(obj.Rules) {
			continue
		}
		if json.Unmarshal(obj.Value, &s) == nil {
			out = append(out, s)
		} else {
			var values []string
			if json.Unmarshal(obj.Value, &values) == nil {
				out = append(out, values...)
			}
		}
	}
	return out
}
func maven(lib library) (artifact, error) {
	a := lib.Downloads.Artifact
	if a.Path != "" {
		return a, nil
	}
	tokens := strings.Split(lib.Name, ":")
	if len(tokens) < 3 || len(tokens) > 4 {
		return a, errors.New("Неизвестная библиотека")
	}
	file := tokens[1] + "-" + tokens[2]
	if len(tokens) == 4 {
		file += "-" + tokens[3]
	}
	a.Path = strings.ReplaceAll(tokens[0], ".", "/") + "/" + tokens[1] + "/" + tokens[2] + "/" + file + ".jar"
	base := lib.URL
	if base == "" {
		base = "https://libraries.minecraft.net/"
	}
	a.URL = strings.TrimSuffix(base, "/") + "/" + a.Path
	a.SHA1 = lib.SHA1
	return a, nil
}
func makePlan(p Profile, mc metadata, loader *metadata) (launchPlan, error) {
	base := join(root, "Game", "cache")
	pl := launchPlan{main: mc.MainClass, base: base, game: p.game(), natives: join(p.dir(), "natives", p.MC), assets: join(base, "assets"), index: mc.AssetIndex.ID, version: p.MC, kind: mc.Type, java: mc.JavaVersion.MajorVersion}
	if mc.ID != p.MC || !validID(p.MC) || !validID(pl.index) || pl.main == "" {
		return pl, errors.New("Некорректное описание игры")
	}
	pl.args = unpackArgs(mc.Arguments.Game)
	pl.jvm = unpackArgs(mc.Arguments.JVM)
	if len(pl.args) == 0 {
		pl.args = strings.Fields(mc.MinecraftArguments)
	}
	if len(pl.jvm) == 0 {
		pl.jvm = []string{"-Djava.library.path=${natives_directory}", "-cp", "${classpath}"}
	}
	libs := mc.Libraries
	patchedClient := false
	if loader != nil {
		valid := strings.HasPrefix(loader.MainClass, "net.fabricmc.")
		if p.Loader == "Forge" {
			valid = forgeMain(loader.MainClass)
		}
		if loader.InheritsFrom != p.MC || !valid {
			return pl, errors.New("Профиль загрузчика не соответствует версии")
		}
		pl.main = loader.MainClass
		libs = append(loader.Libraries, libs...)
		pl.jvm = append(pl.jvm, unpackArgs(loader.Arguments.JVM)...)
		pl.args = append(pl.args, unpackArgs(loader.Arguments.Game)...)
	}
	seen := map[string]bool{}
	for _, lib := range libs {
		if !allowed(lib.Rules) || strings.Contains(lib.Name, ":natives-windows-arm64") || strings.Contains(lib.Name, ":natives-windows-x86") {
			continue
		}
		if native, ok := lib.Natives["windows"]; ok {
			n := lib.Downloads.Classifiers[strings.ReplaceAll(native, "${arch}", "64")]
			if !safePath(n.Path) {
				return pl, errf("Не найдена библиотека Windows · %s", lib.Name)
			}
			path := join(base, "libraries", n.Path)
			pl.files = append(pl.files, piece{n, path})
			pl.nativeJars = append(pl.nativeJars, path)
		}
		if lib.Downloads.Artifact.Path == "" && len(lib.Downloads.Classifiers) > 0 {
			continue
		}
		a, e := maven(lib)
		if e != nil {
			return pl, e
		}
		if !safePath(a.Path) {
			return pl, errf("Неизвестный путь · %s", lib.Name)
		}
		path := join(base, "libraries", a.Path)
		key := path
		if p.Loader == "Forge" {
			parts := strings.Split(lib.Name, ":")
			if len(parts) >= 3 {
				parts[2] = ""
				key = strings.Join(parts, ":")
			}
			if strings.HasPrefix(lib.Name, "net.minecraftforge:forge:") && strings.HasSuffix(lib.Name, ":client") {
				patchedClient = true
			}
		}
		if !seen[key] {
			if p.Loader == "Forge" && a.URL == "" {
				if !exists(path) {
					return pl, errf("Не найден файл Forge %s", a.Path)
				}
			} else {
				pl.files = append(pl.files, piece{a, path})
			}
			pl.classpath = append(pl.classpath, path)
			seen[key] = true
		}
	}
	jar := join(base, "versions", mc.ID, mc.ID+".jar")
	if !patchedClient {
		pl.classpath = append(pl.classpath, jar)
	}
	pl.files = append(pl.files, piece{mc.Downloads.Client, jar})
	log := mc.Logging.Client
	if log.Argument != "" && validID(log.File.ID) {
		file := join(pl.assets, "log_configs", log.File.ID)
		pl.files = append(pl.files, piece{log.File, file})
		pl.logArg = strings.ReplaceAll(log.Argument, "${path}", file)
	}
	pl.legacy = join(pl.assets, "virtual", pl.index)
	return pl, nil
}
func (pl launchPlan) installAssets(index artifact) error {
	file := join(pl.assets, "indexes", pl.index+".json")
	progress.Store("Проверяю индекс ресурсов")
	if e := obtain(piece{index, file}); e != nil {
		return e
	}
	var assets assetList
	if e := read(file, &assets); e != nil {
		return e
	}
	copies := map[string]string{}
	items := []piece{}
	for name, obj := range assets.Objects {
		h := obj.Hash
		if !shaPattern.MatchString(h) || !safePath(name) {
			return errors.New("Неверная запись индекса ресурсов")
		}
		rel := h[:2] + "/" + h
		path := join(pl.assets, "objects", rel)
		items = append(items, piece{artifact{URL: "https://resources.download.minecraft.net/" + rel, SHA1: h, Size: obj.Size}, path})
		if assets.Virtual {
			copies[join(pl.legacy, name)] = path
		}
		if assets.Resources || pl.index == "pre-1.6" {
			copies[join(pl.game, "resources", name)] = path
		}
	}
	if e := files("Ресурсы", items); e != nil {
		return e
	}
	for dest, from := range copies {
		if !exists(dest) {
			b, e := os.ReadFile(from)
			if e != nil {
				return e
			}
			if e = write(dest, b); e != nil {
				return e
			}
		}
	}
	return nil
}
func natives(jar, dir string) error {
	z, e := zip.OpenReader(jar)
	if e != nil {
		return e
	}
	defer z.Close()
	for _, f := range z.File {
		if !strings.HasSuffix(strings.ToLower(f.Name), ".dll") || !safePath(f.Name) || f.UncompressedSize64 > 64<<20 {
			continue
		}
		in, e := f.Open()
		if e != nil {
			return e
		}
		b, e := io.ReadAll(io.LimitReader(in, 64<<20))
		in.Close()
		if e != nil {
			return e
		}
		if e = write(join(dir, filepath.Base(f.Name)), b); e != nil {
			return e
		}
	}
	return nil
}
func (pl launchPlan) command(user identity) []string {
	cp := strings.Join(pl.classpath, ";")
	legacy := "0"
	if user.Online {
		legacy = "token:" + user.Token + ":" + user.UUID
	}
	sub := strings.NewReplacer("${auth_player_name}", user.Name, "${auth_uuid}", user.UUID, "${auth_access_token}", user.Token, "${auth_session}", legacy, "${version_name}", pl.version, "${version_type}", pl.kind, "${game_directory}", pl.game, "${assets_root}", pl.assets, "${assets_index_name}", pl.index, "${game_assets}", pl.legacy, "${user_properties}", "{}", "${user_type}", user.Type, "${clientid}", user.Client, "${auth_xuid}", user.XUID, "${classpath}", cp, "${classpath_separator}", ";", "${library_directory}", join(pl.base, "libraries"), "${natives_directory}", pl.natives, "${launcher_name}", "Vayolaunch", "${launcher_version}", "0.5.0")
	args := []string{"-Xmx3G", "-Djava.io.tmpdir=" + join(root, "Temp"), "-Dlog4j2.formatMsgNoLookups=true"}
	if pl.logArg != "" {
		args = append(args, pl.logArg)
	}
	for _, a := range pl.jvm {
		args = append(args, sub.Replace(a))
	}
	args = append(args, pl.main)
	for _, a := range pl.args {
		args = append(args, sub.Replace(a))
	}
	return args
}
func prepareGame(p Profile) (launchPlan, error) {
	var empty launchPlan
	v, ok := edition(p.MC)
	if !ok {
		return empty, errors.New("Этой версии нет в списке Mojang. Выбери другую версию")
	}
	if p.Loader != "Fabric" && p.Loader != "Vanilla" && p.Loader != "Forge" {
		return empty, errors.New("Поддерживаются Forge, Fabric и Vanilla")
	}
	versionDir := join(root, "Game", "cache", "versions", p.MC)
	progress.Store("Проверяю Minecraft " + p.MC)
	path := join(versionDir, p.MC+".json")
	if e := obtain(piece{artifact{URL: v.URL, SHA1: v.SHA1}, path}); e != nil {
		return empty, e
	}
	var mc metadata
	if e := read(path, &mc); e != nil {
		return empty, e
	}
	var loader *metadata
	if p.Loader == "Forge" {
		var err error
		loader, err = forgeProfile(p, mc)
		if err != nil {
			return empty, err
		}
	}
	if p.Loader == "Fabric" {
		if p.Build == "" {
			p.Build = "0.20.1"
		}
		if !validID(p.Build) {
			return empty, errors.New("Неверная версия Fabric")
		}
		path = join(versionDir, "fabric-"+p.Build+".json")
		if !exists(path) {
			b, e := get("https://meta.fabricmc.net/v2/versions/loader/"+url.PathEscape(p.MC)+"/"+url.PathEscape(p.Build)+"/profile/json", 4<<20)
			if e != nil {
				return empty, errf("Fabric · %w", e)
			}
			if !json.Valid(b) {
				return empty, errors.New("Нет описания Fabric")
			}
			if e = write(path, b); e != nil {
				return empty, e
			}
		}
		if e := read(path, &loader); e != nil || loader == nil {
			return empty, errors.New("Не удалось прочитать профиль Fabric")
		}
	}
	pl, e := makePlan(p, mc, loader)
	if e != nil {
		return empty, e
	}
	if e = os.MkdirAll(pl.natives, 0755); e != nil {
		return empty, e
	}
	if e = files("Клиент и библиотеки", pl.files); e != nil {
		return empty, e
	}
	for _, jar := range pl.nativeJars {
		if e = natives(jar, pl.natives); e != nil {
			return empty, e
		}
	}
	if e = pl.installAssets(mc.AssetIndex); e != nil {
		return empty, e
	}
	return pl, nil
}
func play(p Profile, nick string) error {
	if running.Load() {
		return errors.New("Игра уже запущена")
	}
	user := session
	if !user.Online {
		if !nickPattern.MatchString(nick) {
			return errors.New("Сначала укажи свой игровой ник")
		}
		user = localIdentity(nick)
	}
	pl, e := prepareGame(p)
	if e != nil {
		return e
	}
	java, e := javaBin(pl.java)
	if e != nil {
		return e
	}
	args := pl.command(user)
	if p.Memory >= 1 && p.Memory <= 16 {
		args[0] = fmt.Sprintf("-Xmx%dG", p.Memory)
	}
	cmd := exec.Command(java, args...)
	cmd.Dir = p.game()
	// Keep early clients that still resolve %APPDATA% inside this profile.
	appdata := join(p.dir(), "local-data")
	if e = os.MkdirAll(appdata, 0755); e != nil {
		return e
	}
	cmd.Env = append(os.Environ(), "APPDATA="+appdata, "LOCALAPPDATA="+appdata)
	gameMessage.Store("")
	if e = cmd.Start(); e != nil {
		return e
	}
	running.Store(true)
	go func() {
		e := cmd.Wait()
		if e != nil {
			gameMessage.Store("Игра завершилась с ошибкой. Проверь logs/latest.log в папке игры.")
		} else {
			gameMessage.Store("Игра закрыта")
		}
		running.Store(false)
	}()
	return nil
}
