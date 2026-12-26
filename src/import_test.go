package main

import (
	"os"
	"testing"
)

func TestImportGame(t *testing.T) {
	old := root
	defer func() { root = old }()
	root = t.TempDir()
	from := t.TempDir()
	base := join(from, ".minecraft")
	world := "saves/Мой мир/level.dat"
	for _, name := range []string{world, "options.txt", "servers.dat", "mods/abc.jar", "mods/x.exe", "config/demo.toml", "launcher_accounts.json", "shaderpacks/test.zip", "resourcepacks/a.zip", "screenshots/123.png"} {
		if err := write(join(base, name), []byte("abc")); err != nil {
			t.Fatal(err)
		}
	}
	r := Request{Action: "import", Query: from, MC: "1.20.1", Loader: "Forge"}
	first, err := importGame(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{world, "servers.dat", "options.txt", "shaderpacks/test.zip", "resourcepacks/a.zip", "screenshots/123.png"} {
		if b, e := os.ReadFile(join(first.game(), name)); e != nil || string(b) != "abc" {
			t.Fatal(name)
		}
	}
	if exists(join(first.game(), "mods")) || exists(join(first.game(), "launcher_accounts.json")) {
		t.Fatal("extra data")
	}
	r.Mods = true
	r.Query = base
	second, err := importGame(r)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID || !exists(join(second.game(), "mods/abc.jar")) || !exists(join(second.game(), "config/demo.toml")) || exists(join(second.game(), "mods/x.exe")) || !exists(join(base, world)) {
		t.Fatal("copy")
	}
	if err = os.Symlink(from, join(base, "saves/link")); err == nil {
		if _, err = importGame(r); err == nil {
			t.Fatal("link")
		}
	}
	r.Query = t.TempDir()
	if _, err = importGame(r); err == nil {
		t.Fatal("empty")
	}
	if files, _ := os.ReadDir(instances()); len(files) != 2 {
		t.Fatal("rollback")
	}
	r.Action = "bestia"
	r.Query = join(base, "mods/abc.jar")
	if _, err = importGame(r); err == nil {
		t.Fatal("fake mod")
	}
}
