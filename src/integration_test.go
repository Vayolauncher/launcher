package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestLive(t *testing.T) {
	if os.Getenv("LIVE") != "1" {
		t.Skip()
	}
	root = t.TempDir()
	var wg sync.WaitGroup
	for _, k := range []string{"shader", "resourcepack", "mod", "modpack"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, e := search(Request{Kind: k, MC: "1.21.1"})
			if e != nil {
				t.Error(k, e)
			} else {
				if r == nil {
					t.Error(k)
				} else {
					t.Log(k, "OK")
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		p, e := create("1.21.1", "Тест")
		if e != nil {
			t.Error(e)
			return
		}
		for _, item := range []struct{ id, k string }{{"customskinloader", "mod"}, {"iris", "mod"}, {"faithful-32x", "resourcepack"}, {"complementary-reimagined", "shader"}} {
			r, e := install(p, item.id, item.k, item.id == "customskinloader")
			if e != nil {
				t.Error(item, e)
			} else {
				t.Log(r)
			}
		}
		if !hasEly(p) {
			t.Error("Ely config")
		}
		t.Log(list())
	}()
	wg.Wait()
}
func TestProfile(t *testing.T) {
	root = t.TempDir()
	p, e := create("1.21.1", "Первый")
	if e != nil {
		t.Fatal(e)
	}
	if len(list()) != 1 || list()[0].Name != "Первый" {
		t.Fatal(list())
	}
	if e = enableEly(p); e != nil || !hasEly(p) {
		t.Fatal(e)
	}
	if _, e = create("../bad", "abc"); e == nil {
		t.Fatal("path")
	}
	if _, e = (Version{Files: []File{{Filename: "../test.jar"}}}).file("mod"); e == nil {
		t.Fatal("bad filename")
	}
	if !exists(filepath.Join(p.dir(), "profile.json")) {
		t.Fatal("profile")
	}
}

func TestConflicts(t *testing.T) {
	a := plan{seen: map[string]record{"A": {Version: "x", File: "a.jar", Conflicts: []Dependency{{Project: "B", Type: "incompatible"}}}, "B": {Version: "y", File: "b.jar"}}}
	if a.check() == nil || a.add("A", "z", "mod") == nil {
		t.Fatal("missing version conflict")
	}
	if a.add("A", "x", "mod") != nil || len(a.queue) != 0 {
		t.Fatal("same version selected twice")
	}
}
func TestLivePack(t *testing.T) {
	if os.Getenv("LIVE") != "1" {
		t.Skip()
	}
	v, e := version("1KVo5zza", "", "1.21.1", "modpack")
	if e != nil {
		t.Fatal(e)
	}
	f, e := v.file("modpack")
	if e != nil {
		t.Fatal(e)
	}
	dest := filepath.Join(t.TempDir(), f.Filename)
	if e = download(f.URL, dest, f.Hashes.SHA512); e != nil {
		t.Fatal(e)
	}
	if !matches(dest, f.Hashes.SHA512) {
		t.Fatal("unexpected hash")
	}
	t.Log(f.Filename)
}

func TestBundled(t *testing.T) {
	dir := os.Getenv("VAYO_RUNTIME")
	if dir == "" {
		t.Skip()
	}
	root = t.TempDir()
	for _, c := range components {
		for range 2 {
			if e := unpackLocal(dir, c); e != nil {
				t.Fatal(e)
			}
		}
	}
}
func TestCatalog(t *testing.T) {
	root = t.TempDir()
	ids := map[string]bool{}
	skins := 0
	for _, v := range catalog {
		if !validID(v.Version) || ids[v.Version] {
			t.Fatal(v.Version)
		}
		ids[v.Version] = true
		if v.Skins {
			skins++
			if !v.Fabric {
				t.Fatal(v.Version)
			}
		}
	}
	t.Log("versions", len(ids), "Ely", skins)
	if len(ids) < 936 || skins < 45 {
		t.Fatal("incomplete")
	}
	for _, id := range []string{"1.21.1", "1.20.1", "26.4.1", "rd-132211", "b1.7.3", "3D Shareware v1.34", "1.14 Pre-Release 3"} {
		v, _ := edition(id)
		p, e := newProfile(id, "", "auto", v.Skins)
		if e != nil {
			t.Fatal(id, e)
		}
		if (p.Loader == "Fabric") != v.Fabric || p.Ely != v.Skins {
			t.Fatal(p)
		}
		if v.Skins && (!hasEly(p) || !matches(filepath.Join(p.game(), "mods", bundledSkin.Files[0].Filename), bundledSkin.Files[0].Hashes.SHA512)) {
			t.Fatal("CSL", id)
		}
	}
	if _, e := newProfile("rd-132211", "", "Fabric", true); e == nil {
		t.Fatal("unsupported")
	}
	if _, e := newProfile("1.21.1", "", "Vanilla", false); e != nil {
		t.Fatal(e)
	}
}
func TestEveryVersion(t *testing.T) {
	if os.Getenv("FULL") != "1" {
		t.Skip()
	}
	root = t.TempDir()
	for _, v := range catalog {
		if _, e := newProfile(v.Version, "", "auto", v.Skins); e != nil {
			t.Fatal(v, e)
		}
	}
	if len(list()) != len(catalog) {
		t.Fatal(len(list()))
	}
}
func TestFreshList(t *testing.T) {
	if os.Getenv("LIVE") != "1" {
		t.Skip()
	}
	root = t.TempDir()
	if e := updateList(); e != nil {
		t.Fatal(e)
	}
	loadCached()
	t.Log("Updated", len(catalog))
}
