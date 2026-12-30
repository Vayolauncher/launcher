package main

import (
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed ui/*
var web embed.FS
var join = filepath.Join
var errf = fmt.Errorf
var idPattern = regexp.MustCompile("^[A-Za-z0-9_-]{1,100}$")

var nickPattern = regexp.MustCompile("^[a-zA-Z0-9_]{1,16}$")
var root string
var work sync.Mutex
var activity atomic.Int64
var closed atomic.Int64
var busy atomic.Int32
var progress atomic.Value

type Object = map[string]any
type Request struct {
	Off                                             bool
	Memory                                          int
	Mods                                            bool
	Action, ID, Nick, Query, Kind, MC, Name, Loader string
	Skins                                           bool
	Offset                                          int
}
type Profile struct {
	Memory                      int
	ID, Name, MC, Loader, Build string
	Counts                      map[string]int
	Ely, Rooms                  bool
}
type Settings struct{ ID, Nick, Player string }

func exists(p string) bool { _, e := os.Stat(p); return e == nil }
func write(p string, b []byte) error {
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(p), ".vayo-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	ec := f.Close()
	if e != nil {
		return e
	}
	if ec != nil {
		return ec
	}
	return os.Rename(f.Name(), p)
}
func save(p string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	return write(p, b)
}
func read(p string, v any) error {
	b, e := os.ReadFile(p)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func instances() string       { return join(root, "Game", "instances") }
func (p Profile) dir() string { return join(instances(), p.ID) }
func (p Profile) game() string {
	g := join(p.dir(), "minecraft")
	if !exists(g) && exists(join(p.dir(), ".minecraft")) {
		return join(p.dir(), ".minecraft")
	}
	return g
}
func settings() string        { return join(root, "settings.json") }
func config(p Profile) string { return join(p.game(), "CustomSkinLoader", "CustomSkinLoader.json") }
func list() []Profile {
	out := []Profile{}
	dirs, _ := os.ReadDir(instances())
	for _, d := range dirs {
		if !d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			continue
		}
		p := Profile{ID: d.Name(), Name: d.Name(), Counts: map[string]int{}, Loader: "Vanilla"}
		if exists(join(p.dir(), "profile.json")) {
			var stored Profile
			if read(join(p.dir(), "profile.json"), &stored) != nil || !validID(stored.MC) {
				continue
			}
			p.Memory = stored.Memory
			p.Name, p.MC, p.Loader, p.Build = stored.Name, stored.MC, stored.Loader, stored.Build
		} else {
			var info struct {
				Components []struct{ UID, Version, CachedVersion string }
			}
			if read(join(p.dir(), "mmc-pack.json"), &info) != nil {
				continue
			}
			for _, c := range info.Components {
				switch c.UID {
				case "net.minecraft":
					p.MC = c.Version
					if p.MC == "" {
						p.MC = c.CachedVersion
					}
				case "net.fabricmc.fabric-loader":
					p.Loader = "Fabric"
					p.Build = c.Version
				case "net.minecraftforge":
					p.Loader = "Forge"
					p.Build = c.Version
				case "org.quiltmc.quilt-loader":
					p.Loader = "Quilt"
				case "net.neoforged":
					p.Loader = "NeoForge"
				}
			}
			if p.MC == "" {
				continue
			}
			b, _ := os.ReadFile(join(p.dir(), "instance.cfg"))
			for _, s := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(s, "name=") {
					p.Name = strings.TrimSpace(s[5:])
					break
				}
			}
		}
		if p.Memory < 1 || p.Memory > 16 {
			p.Memory = 3
		}
		for k, sub := range folders {
			entries, _ := os.ReadDir(join(p.game(), sub))
			for _, f := range entries {
				if strings.EqualFold(filepath.Ext(f.Name()), exts[k]) || f.IsDir() && k != "mod" {
					p.Counts[k]++
				}
				if k == "mod" && strings.HasPrefix(strings.ToLower(f.Name()), "lanplus") && strings.HasSuffix(f.Name(), ".jar") {
					p.Rooms = true
				}
				if k == "mod" && strings.Contains(strings.ToLower(f.Name()), "customskinloader") && strings.HasSuffix(f.Name(), ".jar") {
					p.Ely = hasEly(p)
				}
			}
		}
		out = append(out, p)
	}
	return out
}
func state(s Settings) Object {
	ps := list()
	for _, p := range ps {
		if p.ID == s.ID {
			visibility.update(p)
		}
	}
	return Object{"profiles": ps, "forge": forgeBuilds, "visibility": visibility.get(), "rooms": roomReleases, "active": s.ID, "nick": s.Nick, "player": s.Player, "online": session.Name, "ms": clientID() != "", "path": root, "count": len(catalog)}
}
func action(r Request) (any, error) {
	if r.Action == "ping" {
		msg, _ := progress.Load().(string)
		return Object{"visibility": visibility.get(), "message": msg, "run": running.Load(), "status": gameMessage.Load()}, nil
	}
	if r.Action == "search" {
		return search(r)
	}
	if r.Action == "skin" {
		if !nickPattern.MatchString(r.Nick) {
			return nil, errors.New("Введи игровой ник, до 16 латинских букв, цифр или подчёркиваний")
		}
		b, e := get("https://skinsystem.ely.by/skins/"+r.Nick+".png", 1<<20)
		if e != nil {
			return nil, errf("Скин не получен для %s. Проверь ник и доступность Ely.by. %w", r.Nick, e)
		}
		if !strings.HasPrefix(string(b), "\x89PNG") {
			return nil, errors.New("Ely.by не вернул PNG")
		}
		return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b), nil
	}
	if !work.TryLock() {
		return nil, errors.New("Дождись завершения текущей операции")
	}
	defer work.Unlock()
	defer progress.Store("")
	var s Settings
	if e := read(settings(), &s); e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	profiles := list()
	if len(profiles) == 0 {
		p, e := newProfile("1.21.1", "Основной", "Fabric", true)
		if e != nil {
			return nil, e
		}
		s.ID = p.ID
		profiles = []Profile{p}
		if e = save(settings(), s); e != nil {
			return nil, e
		}
	}
	p := profiles[0]
	for _, it := range profiles {
		if it.ID == s.ID {
			p = it
		}
	}
	s.ID = p.ID
	if r.Action != "select" && r.Action != "state" && r.ID != "" && r.ID != s.ID {
		return nil, errors.New("Профиль изменился. Обнови окно")
	}
	self := s.Player
	if session.Name != "" {
		self = session.Name
	}
	if running.Load() && (r.Action == "toggle" || r.Action == "backup" || r.Action == "restore" || r.Action == "localJar" || r.Action == "editProfile") {
		return nil, errors.New("Сначала закрой игру")
	}
	switch r.Action {
	case "browseJar":
		return browseJar()
	case "library":
		return localList(p)
	case "toggle":
		if e := toggleLocal(p, r); e != nil {
			return nil, e
		}
	case "backup", "restore":
		return copyWorld(p, r.Name, r.Action == "restore")
	case "backups":
		dir := localFolder(p, "backup", false)
		if e := safeDirectory(dir); e != nil {
			return nil, e
		}
		return nil, openPath(dir)
	case "localJar":
		if e := installLocal(p, r.Query); e != nil {
			return nil, e
		}
	case "editProfile":
		name := strings.TrimSpace(r.Name)
		if name == "" || len(name) > 160 || strings.ContainsAny(name, "\r\n\x00#\\") || r.Memory < 1 || r.Memory > 16 {
			return nil, errors.New("Проверь имя и объём памяти")
		}
		file := join(p.dir(), "profile.json")
		var orig Profile
		if e := read(file, &orig); e != nil {
			return nil, errors.New("Для старого профиля сначала используй импорт папки")
		}
		orig.Memory = r.Memory
		orig.Name = name
		if e := save(file, orig); e != nil {
			return nil, e
		}
	case "browseGame":
		return browseGame()
	case "bestiaLink":
		return nil, openPath("https://terabox.com/s/1sqbheAZ6f-gbLktdFVGafw")
	case "import", "bestia":
		if running.Load() {
			return nil, errors.New("Сначала закрой игру")
		}
		n, e := importGame(r)
		if e != nil {
			return nil, e
		}
		s.ID = n.ID
	case "visible":
		if e := visibility.start(self, p); e != nil {
			return nil, e
		}
		return state(s), nil
	case "hide":
		visibility.hide()
		return state(s), nil
	case "findFriend":
		return findFriend(strings.TrimSpace(r.Nick), self, 9*time.Second)
	case "rooms":
		if running.Load() {
			return nil, errors.New("Закрой игру перед установкой LAN+")
		}
		if roomVersion(p).ID == "" {
			return nil, errors.New("Выбери совместимый профиль для LAN+")
		}
		if p.Rooms {
			return state(s), nil
		}
		if _, e := install(p, lanProject, "mod", false); e != nil {
			return nil, e
		}
		return state(s), nil
	case "versions":
		return catalog, nil
	case "updateList":
		if e := updateList(); e != nil {
			return nil, e
		}
		return catalog, nil
	case "state":
		return state(s), nil
	case "select":
		found := false
		for _, it := range profiles {
			if it.ID == r.ID {
				found = true
				s.ID = r.ID
			}
		}
		if !found {
			return nil, errors.New("Профиль не найден")
		}
	case "choose":
		for _, a := range profiles {
			if a.MC == r.MC && a.Loader == r.Loader && a.Ely == r.Skins {
				s.ID = a.ID
				if e := save(settings(), s); e != nil {
					return nil, e
				}
				return state(s), nil
			}
		}
		fallthrough
	case "create":
		n, e := newProfile(r.MC, r.Name, r.Loader, r.Skins)
		if e != nil {
			return nil, e
		}
		s.ID = n.ID
	case "nick":
		if !nickPattern.MatchString(r.Nick) {
			return nil, errors.New("Проверь ник")
		}
		s.Nick = r.Nick
	case "folder", "storage":
		path := p.game()
		if r.Action == "storage" {
			path = root
		}
		if e := os.MkdirAll(path, 0755); e != nil {
			return nil, e
		}
		return nil, openPath(path)
	case "register":
		return nil, openPath("https://account.ely.by/register")
	case "ely":
		return nil, openPath("https://ely.by/skins")
	case "player":
		if !nickPattern.MatchString(r.Nick) {
			return nil, errors.New("Ник должен содержать от 1 до 16 латинских букв, цифр или знаков _")
		}
		visibility.hide()
		s.Player = r.Nick
		s.Nick = r.Nick
		session = identity{}
	case "signin":
		visibility.hide()
		return nil, signIn()
	case "signout":
		visibility.hide()
		session = identity{}
	case "play":
		return nil, play(p, s.Player)
	case "install", "enable":
		if running.Load() {
			return nil, errors.New("Сначала закрой игру")
		}
		if r.Action == "enable" {
			r.Kind = "mod"
			r.Name = "customskinloader"
		}
		if !idPattern.MatchString(r.Name) {
			return nil, errors.New("Неизвестный проект")
		}
		if r.Kind == "modpack" {
			newID, e := importPack(r.Name, p.MC)
			if e != nil {
				return nil, e
			}
			s.ID = newID
			if e = save(settings(), s); e != nil {
				return nil, e
			}
			return newID, nil
		}
		if folders[r.Kind] == "" || !validID(p.MC) {
			return nil, errors.New("Эта версия не поддерживается")
		}
		if p.Loader != "Fabric" && p.Loader != "Forge" && r.Kind != "resourcepack" {
			return nil, errors.New("Для модов и шейдеров выбери профиль Fabric или Forge")
		}
		return install(p, r.Name, r.Kind, r.Action == "enable")
	default:
		return nil, errors.New("Неизвестная команда")
	}
	if e := save(settings(), s); e != nil {
		return nil, e
	}
	return state(s), nil
}
func main() {
	if e := run(); e != nil {
		showError(e.Error())
	}
}
func run() error {
	path, e := os.Executable()
	if e != nil {
		return e
	}
	root = join(filepath.Dir(path), "VayolaunchData")
	if len(os.Args) == 3 && os.Args[1] == "--dir" && filepath.IsAbs(os.Args[2]) {
		root = join(os.Args[2], "VayolaunchData")
	}
	if !approve(root) {
		return nil
	}
	tmp := join(root, "Temp")
	if e = os.MkdirAll(tmp, 0755); e != nil {
		return e
	}
	for _, key := range []string{"TEMP", "TMP", "TMPDIR"} {
		os.Setenv(key, tmp)
	}
	if e = lockData(); e != nil {
		return e
	}
	loadCached()
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	defer l.Close()
	host := l.Addr().String()
	origin := "http://" + host
	secret := rand.Text()
	files, _ := fs.Sub(web, "ui")
	static := http.FileServer(http.FS(files))
	handler := http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: https://cdn.modrinth.com https://cdn-raw.modrinth.com; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if q.Host != host {
			http.Error(w, "Host", 403)
			return
		}
		if q.URL.Path != "/api" {
			static.ServeHTTP(w, q)
			return
		}
		if q.Method != "POST" || q.Header.Get("Origin") != origin || q.Header.Get("X-Vayo") != secret {
			http.Error(w, "Forbidden", 403)
			return
		}
		busy.Add(1)
		defer busy.Add(-1)
		defer func() { activity.Store(time.Now().Unix()) }()
		var r Request
		if json.NewDecoder(io.LimitReader(q.Body, 8192)).Decode(&r) != nil {
			http.Error(w, "JSON", 400)
			return
		}
		if r.Action == "close" {
			visibility.hide()
			closed.Store(time.Now().Unix())
			w.WriteHeader(204)
			return
		}
		if r.Action == "ping" || r.Action == "state" {
			closed.Store(0)
		}
		result, e := action(r)
		msg := ""
		if e != nil {
			msg = e.Error()
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Object{"data": result, "error": msg})
	})
	server := http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	activity.Store(time.Now().Unix())
	go func() {
		for range time.Tick(time.Second) {
			t := closed.Load()
			if time.Now().Unix()-activity.Load() > 180 && visibility.get() != "off" {
				visibility.hide()
			}
			if !running.Load() && busy.Load() == 0 && ((t > 0 && time.Now().Unix()-t >= 3) || time.Now().Unix()-activity.Load() > 180) {
				server.Close()
				return
			}
		}
	}()
	target := origin + "/#" + url.QueryEscape(secret)
	if runtime.GOOS == "windows" {
		ok := false
		for _, dir := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
			if dir == "" {
				continue
			}
			for _, part := range []string{"Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe"} {
				bin := join(dir, part)
				if exists(bin) {
					cmd := exec.Command(bin, "--user-data-dir="+join(root, "Window"), "--no-first-run", "--no-default-browser-check", "--app="+target, "--window-size=1280,840")
					if cmd.Start() == nil {
						ok = true
						break
					}
				}
			}
			if ok {
				break
			}
		}
		if !ok {
			return errors.New("Для окна Vayolaunch требуется Microsoft Edge или Google Chrome")
		}
	} else {
		fmt.Println(target)
	}
	e = server.Serve(l)
	if e == http.ErrServerClosed {
		return nil
	}
	return e
}
