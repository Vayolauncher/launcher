package main

import (
	"archive/zip"
	"os"
	"testing"
)

func libraryFixture(t *testing.T) Profile {
	t.Helper()
	prev := root
	root = t.TempDir()
	t.Cleanup(func() { root = prev })
	p, e := newProfile("1.20.1", "Профиль", "Forge", false)
	if e != nil {
		t.Fatal(e)
	}
	if e = save(settings(), Settings{ID: p.ID}); e != nil {
		t.Fatal(e)
	}
	return p
}
func TestLocalManager(t *testing.T) {
	p := libraryFixture(t)
	for _, k := range []string{"mod", "shader", "resourcepack"} {
		name := "Тест" + exts[k]
		file := join(localFolder(p, k, false), name)
		if e := write(file, []byte("original")); e != nil {
			t.Fatal(e)
		}
		r := Request{Action: "toggle", Kind: k, ID: p.ID, Name: name}
		if _, e := action(r); e != nil || exists(file) {
			t.Fatal(k, e)
		}
		if _, e := action(r); e == nil {
			t.Fatal("stale click")
		}
		r.Off = true
		if e := write(file, []byte("collision")); e != nil {
			t.Fatal(e)
		}
		if _, e := action(r); e == nil {
			t.Fatal("overwrite")
		}
		os.Remove(file)
		if _, e := action(r); e != nil {
			t.Fatal(e)
		}
		if b, _ := os.ReadFile(file); string(b) != "original" {
			t.Fatal("contents")
		}
	}
	if entries, e := localList(p); e != nil || len(entries) != 3 {
		t.Fatal(entries, e)
	}
	for _, name := range []string{"../a.jar", "..", "/a.jar", "x\\y.jar", "file:1.jar"} {
		if singleName(name) {
			t.Fatal(name)
		}
	}
	if _, e := action(Request{Action: "editProfile", Name: "Дом", Memory: 6}); e != nil {
		t.Fatal(e)
	}
	if got := list()[0]; got.Memory != 6 || got.Name != "Дом" || got.Build != p.Build {
		t.Fatal(got)
	}
	if _, e := action(Request{Action: "editProfile", Name: "Дом", Memory: 99}); e == nil {
		t.Fatal("ram")
	}
}
func TestBackupAndRestore(t *testing.T) {
	p := libraryFixture(t)
	world := join(p.game(), "saves", "Лес")
	for _, file := range []string{"level.dat", "session.lock", "region/r.0.0.mca"} {
		if e := write(join(world, file), []byte("abc")); e != nil {
			t.Fatal(e)
		}
	}
	copyName, e := copyWorld(p, "Лес", false)
	if e != nil {
		t.Fatal(e)
	}
	if e = write(join(world, "level.dat"), []byte("changed")); e != nil {
		t.Fatal(e)
	}
	n, e := copyWorld(p, copyName, true)
	if e != nil {
		t.Fatal(e)
	}
	restored := join(p.game(), "saves", n)
	if b, _ := os.ReadFile(join(restored, "level.dat")); string(b) != "abc" || exists(join(restored, "session.lock")) || !exists(join(restored, "region/r.0.0.mca")) {
		t.Fatal("invalid copy")
	}
	if b, _ := os.ReadFile(join(world, "level.dat")); string(b) != "changed" {
		t.Fatal("original")
	}
	if _, e = copyWorld(p, "../Лес", false); e == nil {
		t.Fatal("invalid name")
	}
	if e = os.Symlink(root, join(world, "link")); e == nil {
		if _, e = copyWorld(p, "Лес", false); e == nil {
			t.Fatal("symlink")
		}
	}
	files, _ := os.ReadDir(join(p.dir(), "backups"))
	if len(files) != 1 {
		t.Fatal("partial backup")
	}
}
func TestLocalJarType(t *testing.T) {
	f, e := os.CreateTemp(t.TempDir(), "mod*.jar")
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	w, _ := z.Create("fabric.mod.json")
	w.Write([]byte("{}"))
	z.Close()
	f.Close()
	if checkJar(f.Name(), "Fabric") != nil || checkJar(f.Name(), "Forge") == nil {
		t.Fatal("loader")
	}
}
