package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

//go:embed data/versions.json
var builtIn []byte

//go:embed data/csl.json
var bundledMeta []byte

//go:embed data/CustomSkinLoader_Universal-15.2.jar
var skinJar []byte

type Edition struct {
	Version, Type, Date, URL, SHA1 string
	Fabric, Skins                  bool
}

var catalog []Edition
var bundledSkin Version
var editionID = regexp.MustCompile(`^[a-zA-Z0-9][A-Za-z0-9_. ~-]{0,80}$`)

func validID(s string) bool {
	return editionID.MatchString(s) && !strings.HasSuffix(s, ".") && !strings.HasSuffix(s, " ") && !strings.Contains(s, "..")
}
func init() {
	if json.Unmarshal(builtIn, &catalog) != nil || json.Unmarshal(bundledMeta, &bundledSkin) != nil {
		panic("metadata")
	}
}
func edition(id string) (Edition, bool) {
	for _, v := range catalog {
		if v.Version == id {
			return v, true
		}
	}
	return Edition{}, false
}
func collect(index, inter []byte) ([]Edition, error) {
	var m struct {
		Versions []struct{ ID, Type, ReleaseTime, URL, SHA1 string }
	}
	var f []struct{ Version string }
	if json.Unmarshal(index, &m) != nil || json.Unmarshal(inter, &f) != nil || len(f) < 400 {
		return nil, errors.New("Не удалось прочитать каталог")
	}
	fabric := map[string]bool{}
	for _, v := range f {
		fabric[v.Version] = true
	}
	seen := map[string]bool{}
	out := []Edition{}
	for _, v := range m.Versions {
		key := strings.ToLower(v.ID)
		if !validID(v.ID) || seen[key] || len(v.ReleaseTime) < 10 {
			continue
		}
		seen[key] = true
		out = append(out, Edition{v.ID, v.Type, v.ReleaseTime[:10], v.URL, v.SHA1, fabric[v.ID], fabric[v.ID] && slices.Contains(bundledSkin.MC, v.ID)})
	}
	if len(out) < 900 {
		return nil, errors.New("Неполный список версий")
	}
	return out, nil
}
func loadCached() {
	var data []Edition
	if read(join(root, "mojang-versions.json"), &data) != nil || len(data) < len(catalog) {
		return
	}
	for _, v := range data {
		if !validID(v.Version) {
			return
		}
	}
	catalog = data
}
func updateList() error {
	progress.Store("Обновляю список версий Minecraft")
	a, e := get("https://piston-meta.mojang.com/mc/game/version_manifest_v2.json", 4<<20)
	if e != nil {
		return e
	}
	b, e := get("https://meta.fabricmc.net/v2/versions/intermediary", 2<<20)
	if e != nil {
		return e
	}
	values, e := collect(a, b)
	if e != nil {
		return e
	}
	known := map[string]bool{}
	for _, v := range values {
		known[v.Version] = true
	}
	for _, v := range catalog {
		if !known[v.Version] {
			values = append(values, v)
		}
	}
	if e = save(join(root, "mojang-versions.json"), values); e != nil {
		return e
	}
	catalog = values
	return nil
}
func create(mc, name string) (Profile, error) { return newProfile(mc, name, "auto", false) }
func newProfile(mc, name, loader string, skin bool) (Profile, error) {
	p := Profile{MC: mc, Name: strings.TrimSpace(name), Loader: "Vanilla"}
	v, ok := edition(mc)
	if !ok || !validID(mc) || len(name) > 160 || strings.ContainsAny(name, "\r\n\x00#\\") {
		return p, errors.New("Проверь название и версию")
	}
	if loader == "auto" || loader == "" {
		if v.Fabric {
			loader = "Fabric"
		} else {
			loader = "Vanilla"
		}
	}
	if loader != "Vanilla" && (loader != "Fabric" || !v.Fabric) && (loader != "Forge" || forgeBuilds[mc].Build == "") {
		return p, errors.New("Выбери Vanilla для этой версии")
	}
	if skin && (loader == "Vanilla" || !v.Skins) {
		return p, errors.New("Для этой версии нет встроенного мода Ely.by")
	}
	p.Loader = loader
	if loader == "Forge" {
		p.Build = forgeBuilds[mc].Build
	}
	if p.Name == "" {
		p.Name = loader + " " + mc
	}
	p.ID = "Vayo-" + strings.ReplaceAll(mc, " ", "_")
	base := p.ID
	for i := 2; exists(p.dir()); i++ {
		p.ID = fmt.Sprintf("%s-%d", base, i)
	}
	if e := os.MkdirAll(instances(), 0755); e != nil {
		return p, e
	}
	if e := os.Mkdir(p.dir(), 0755); e != nil {
		return p, e
	}
	done := false
	defer func() {
		if !done {
			os.RemoveAll(p.dir())
		}
	}()
	if e := os.MkdirAll(p.game(), 0755); e != nil {
		return p, e
	}
	if loader == "Fabric" {
		p.Build = "0.20.1"
	}
	if skin {
		if _, e := install(p, "customskinloader", "mod", true); e != nil {
			return p, e
		}
		p.Ely = true
	}
	if e := save(join(p.dir(), "profile.json"), p); e != nil {
		return p, e
	}
	done = true
	return p, nil
}
