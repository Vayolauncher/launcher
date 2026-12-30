package main

import (
	"crypto/sha512"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var folders = map[string]string{"mod": "mods", "resourcepack": "resourcepacks", "shader": "shaderpacks"}
var exts = map[string]string{"mod": ".jar", "resourcepack": ".zip", "shader": ".zip", "modpack": ".mrpack"}

type File struct {
	Filename, URL string
	Primary       bool
	Hashes        struct{ SHA512 string }
}
type Dependency struct {
	Project string `json:"project_id"`
	Version string `json:"version_id"`
	Type    string `json:"dependency_type"`
}
type Version struct {
	ID, Name     string
	Project      string   `json:"project_id"`
	Type         string   `json:"version_type"`
	MC           []string `json:"game_versions"`
	Loaders      []string
	Dependencies []Dependency
	Files        []File
}

func (v Version) file(kind string) (File, error) {
	for _, primary := range []bool{true, false} {
		for _, f := range v.Files {
			if f.Primary == primary && strings.EqualFold(filepath.Ext(f.Filename), exts[kind]) && filepath.IsLocal(f.Filename) && !strings.ContainsAny(f.Filename, "/\\:*?\"<>|\x00") {
				return f, nil
			}
		}
	}
	return File{}, errf("У %s нет подходящего файла %s", v.Name, exts[kind])
}
func search(r Request) (any, error) {
	if exts[r.Kind] == "" || !validID(r.MC) || len(r.Query) > 200 || r.Offset < 0 || r.Offset > 10000 {
		return nil, errors.New("Проверь параметры поиска")
	}
	facets := [][]string{{"project_type:" + r.Kind}, {"versions:" + r.MC}}
	if r.Kind == "mod" {
		facets = append(facets, []string{"categories:" + modLoader(r.Loader)}, []string{"client_side!=unsupported"})
	}
	if r.Kind == "shader" {
		facets = append(facets, []string{"categories:iris"})
	}
	b, _ := json.Marshal(facets)
	q := url.Values{"query": {r.Query}, "facets": {string(b)}, "limit": {"12"}, "offset": {strconv.Itoa(r.Offset)}, "index": {"relevance"}}
	if r.Query == "" {
		q.Set("index", "downloads")
	}
	var results struct {
		Hits []struct {
			Project                    string `json:"project_id"`
			Icon                       string `json:"icon_url"`
			Title, Description, Author string
			Downloads                  int64
		} `json:"hits"`
		Total int `json:"total_hits"`
	}
	e := api("search?"+q.Encode(), &results)
	return results, e
}
func modLoader(loaders ...string) string {
	if len(loaders) > 0 && loaders[0] == "Forge" {
		return "forge"
	}
	return "fabric"
}
func fits(v Version, mc, kind string, loaders ...string) bool {
	if !slices.Contains(v.MC, mc) {
		return false
	}
	if kind == "mod" {
		return slices.Contains(v.Loaders, modLoader(loaders...))
	}
	if kind == "shader" {
		return slices.Contains(v.Loaders, "iris")
	}
	return true
}
func version(project, pin, mc, kind string, loaders ...string) (Version, error) {
	var v Version
	if (project == "customskinloader" || project == bundledSkin.Project) && (pin == "" || pin == bundledSkin.ID) && kind == "mod" && fits(bundledSkin, mc, kind, loaders...) {
		return bundledSkin, nil
	}
	if project == lanProject && pin == "" && kind == "mod" && len(loaders) > 0 {
		if bundled, ok := roomReleases[mc+" "+loaders[0]]; ok && fits(bundled, mc, kind, loaders...) {
			return bundled, nil
		}
	}
	if pin != "" {
		if !idPattern.MatchString(pin) {
			return v, errors.New("Недопустимый ID версии")
		}
		if e := api("version/"+pin, &v); e != nil {
			return v, e
		}
		if (project != "" && project != v.Project) || !fits(v, mc, kind, loaders...) {
			return v, errf("Зависимость %s несовместима с %s", v.Name, mc)
		}
		return v, nil
	}
	if !idPattern.MatchString(project) {
		return v, errors.New("Автор указал внешнюю зависимость без ссылки Modrinth")
	}
	q := url.Values{"game_versions": {`["` + mc + `"]`}}
	if kind == "mod" {
		q.Set("loaders", `["`+modLoader(loaders...)+`"]`)
	}
	if kind == "shader" {
		q.Set("loaders", `["iris"]`)
	}
	var versions []Version
	if e := api("project/"+project+"/version?"+q.Encode(), &versions); e != nil {
		return v, e
	}
	for _, t := range []string{"release", "beta", "alpha"} {
		for _, item := range versions {
			if item.Type == t && fits(item, mc, kind, loaders...) {
				if _, e := item.file(kind); e == nil {
					return item, nil
				}
			}
		}
	}
	return v, errf("Для %s нет подходящего файла под Minecraft %s", project, mc)
}

type record struct {
	Version, File, Kind, Hash string
	Conflicts                 []Dependency
}
type task struct {
	v    Version
	f    File
	kind string
}
type plan struct {
	loader string
	mc     string
	seen   map[string]record
	queue  []task
}

func (a *plan) add(project, pin, kind string) error {
	if len(a.queue) > 80 {
		return errors.New("Слишком много зависимостей")
	}
	if prev, ok := a.seen[project]; ok && project != "" {
		if pin != "" && prev.Version != pin {
			return errf("Конфликт версий %s. Выбери чистый профиль", prev.File)
		}
		return nil
	}
	v, e := version(project, pin, a.mc, kind, a.loader)
	if e != nil {
		return e
	}
	if !idPattern.MatchString(v.Project) {
		return errors.New("Проект не найден")
	}
	if _, ok := a.seen[v.Project]; ok {
		return a.add(v.Project, pin, kind)
	}
	f, e := v.file(kind)
	if e != nil {
		return e
	}
	progress.Store("Проверяю зависимости · " + f.Filename)
	cur := record{Version: v.ID, File: f.Filename, Kind: kind, Hash: f.Hashes.SHA512}
	for _, dep := range v.Dependencies {
		if dep.Type == "incompatible" {
			cur.Conflicts = append(cur.Conflicts, dep)
		}
	}
	a.seen[v.Project] = cur
	a.queue = append(a.queue, task{v, f, kind})
	for _, dep := range v.Dependencies {
		if dep.Type != "required" {
			continue
		}
		k := kind
		if k == "shader" {
			k = "mod"
		}
		if dep.Project != "" {
			if !idPattern.MatchString(dep.Project) {
				return errors.New("Неверный ID зависимости")
			}
			var info struct {
				Type string `json:"project_type"`
			}
			if e = api("project/"+dep.Project, &info); e != nil {
				return e
			}
			if folders[info.Type] == "" {
				return errf("Не поддерживается тип зависимости %s", info.Type)
			}
			k = info.Type
		}
		if e = a.add(dep.Project, dep.Version, k); e != nil {
			return e
		}
	}
	return nil
}
func (a *plan) check() error {
	for _, r := range a.seen {
		for _, c := range r.Conflicts {
			for project, other := range a.seen {
				if c.Version != "" && other.Version == c.Version || c.Version == "" && project == c.Project {
					return errf("По данным автора несовместимы %s и %s", r.File, other.File)
				}
			}
		}
	}
	return nil
}
func matches(path, hash string) bool {
	f, e := os.Open(path)
	if e != nil {
		return false
	}
	defer f.Close()
	h := sha512.New()
	_, e = io.Copy(h, f)
	return e == nil && fmt.Sprintf("%x", h.Sum(nil)) == hash
}
func install(p Profile, project, kind string, ely bool) (any, error) {
	progress.Store("Подбираю совместимые версии")
	a := plan{loader: p.Loader, mc: p.MC, seen: map[string]record{}}
	db := join(p.dir(), "vayolaunch.json")
	if e := read(db, &a.seen); e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	if a.seen == nil {
		a.seen = map[string]record{}
	}
	for id, r := range a.seen {
		if folders[r.Kind] == "" || !filepath.IsLocal(r.File) || filepath.Base(r.File) != r.File || !exists(join(p.game(), folders[r.Kind], r.File)) {
			delete(a.seen, id)
		}
	}
	if kind == "shader" {
		shader := "iris"
		if p.Loader == "Forge" {
			shader = "oculus"
		}
		if e := a.add(shader, "", "mod"); e != nil {
			return nil, e
		}
	}
	if e := a.add(project, "", kind); e != nil {
		return nil, e
	}
	if e := a.check(); e != nil {
		return nil, e
	}
	temp, e := os.MkdirTemp(root, ".mods-*")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(temp)
	var staged, placed []string
	names := []string{}
	for i, t := range a.queue {
		name := t.f.Filename
		dest := join(p.game(), folders[t.kind], name)
		if exists(join(localFolder(p, t.kind, true), name)) {
			return nil, errf("Сначала включи %s в разделе «Библиотека»", name)
		}
		if exists(dest) {
			if !matches(dest, t.f.Hashes.SHA512) {
				return nil, errf("Файл %s уже существует и отличается", name)
			}
			continue
		}
		if t.v.Project == "idMHQ4n2" {
			entries, _ := os.ReadDir(join(p.game(), "mods"))
			for _, f := range entries {
				if strings.Contains(strings.ToLower(f.Name()), "customskinloader") && strings.HasSuffix(f.Name(), ".jar") {
					return nil, errors.New("Уже есть другая версия CustomSkinLoader. Перенеси её из mods перед установкой")
				}
			}
		}
		progress.Store(fmt.Sprintf("Загрузка %d из %d · %s", i+1, len(a.queue), name))
		if t.v.Project == bundledSkin.Project && t.v.ID == bundledSkin.ID && name == bundledSkin.Files[0].Filename {
			e = write(join(temp, name), skinJar)
			if e == nil && !matches(join(temp, name), t.f.Hashes.SHA512) {
				return nil, errors.New("Нарушена целостность CustomSkinLoader")
			}
		} else {
			e = download(t.f.URL, join(temp, name), t.f.Hashes.SHA512)
		}
		if e != nil {
			return nil, e
		}
		staged = append(staged, dest)
		names = append(names, name)
	}
	ok := false
	defer func() {
		if !ok {
			for _, path := range placed {
				os.Remove(path)
			}
		}
	}()
	for _, path := range staged {
		if e = os.MkdirAll(filepath.Dir(path), 0755); e != nil {
			return nil, e
		}
		if exists(path) {
			return nil, errf("Путь уже занят · %s", path)
		}
		if e = os.Rename(join(temp, filepath.Base(path)), path); e != nil {
			return nil, e
		}
		placed = append(placed, path)
	}
	if e = save(db, a.seen); e != nil {
		return nil, e
	}
	if ely {
		if e = enableEly(p); e != nil {
			return nil, e
		}
	}
	ok = true
	return names, nil
}

const elyRoot = "https://skinsystem.ely.by/textures/"

func hasEly(p Profile) bool {
	var c struct{ Loadlist []struct{ Type, Root string } }
	return read(config(p), &c) == nil && len(c.Loadlist) > 0 && c.Loadlist[0].Type == "ElyByAPI" && c.Loadlist[0].Root == elyRoot
}
func enableEly(p Profile) error {
	path := config(p)
	if hasEly(p) {
		return nil
	}
	cfg := Object{"version": "15.0.0", "buildNumber": 0, "threadPoolSize": 8, "cacheExpiry": 30, "enableCape": true, "enableTransparentSkin": true, "forceLoadAllTextures": true}
	sites := []any{Object{"name": "Vayolaunch Ely.by", "type": "ElyByAPI", "root": elyRoot}}
	if exists(path) {
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		if json.Unmarshal(b, &cfg) != nil || cfg == nil {
			return errors.New("Проверь файл " + path)
		}
		if !exists(path + ".vayo-backup") {
			if e = write(path+".vayo-backup", b); e != nil {
				return e
			}
		}
		if list, ok := cfg["loadlist"].([]any); ok {
			for _, item := range list {
				m, _ := item.(map[string]any)
				if m["type"] != "ElyByAPI" || m["root"] != elyRoot {
					sites = append(sites, item)
				}
			}
		}
	} else {
		sites = append(sites, Object{"name": "GameProfile", "type": "GameProfile"})
	}
	cfg["loadlist"] = sites
	return save(path, cfg)
}
func importPack(id, mc string) (string, error) {
	progress.Store("Проверяю сборку")
	v, e := version(id, "", mc, "modpack")
	if e != nil {
		return "", e
	}
	f, e := v.file("modpack")
	if e != nil {
		return "", e
	}

	dir := join(root, "Packs")
	if e = os.MkdirAll(dir, 0755); e != nil {
		return "", e
	}
	file := join(dir, f.Filename)
	if !matches(file, f.Hashes.SHA512) {
		progress.Store("Загружаю " + f.Filename)
		tmp, e := os.MkdirTemp(root, ".pack-*")
		if e != nil {
			return "", e
		}
		defer os.RemoveAll(tmp)
		if e = download(f.URL, join(tmp, "pack"), f.Hashes.SHA512); e != nil {
			return "", e
		}
		if exists(file) {
			return "", errors.New("В папке Packs есть другой файл с таким же именем")
		}
		if e = os.Rename(join(tmp, "pack"), file); e != nil {
			return "", e
		}
	}
	return unpackPack(file, mc)
}
