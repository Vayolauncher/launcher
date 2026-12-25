package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestManifestPlans(t *testing.T) {
	dir := os.Getenv("METADATA")
	if dir == "" {
		t.Skip()
	}
	root = t.TempDir()
	for _, id := range []string{"1.21.1", "1.8.9", "1.16.5", "1.12.2", "1.20.1", "26.4.1", "rd-132211", "b1.7.3", "1.14 Pre-Release 3", "1.17.1"} {
		t.Run(id, func(t *testing.T) {
			p := Profile{MC: id, ID: "Test"}
			var a metadata
			var loader *metadata
			version, ok := edition(id)
			if !ok {
				t.Fatal("missing")
			}
			path := join(dir, id+".json")
			if !verifyFile(path, artifact{SHA1: version.SHA1}) {
				t.Fatal("metadata hash")
			}
			if e := read(path, &a); e != nil {
				t.Fatal(e)
			}
			if id == "1.21.1" {
				if e := read(join(dir, "fabric.json"), &loader); e != nil {
					t.Fatal(e)
				}
			}
			pl, e := makePlan(p, a, loader)
			if e != nil {
				t.Fatal(e)
			}
			for _, x := range pl.files {
				if !permitted(x.a.URL) || (!shaPattern.MatchString(x.a.SHA1) && !strings.Contains(x.a.URL, "maven.fabricmc.net")) {
					t.Error(x.a.URL)
				}
			}
			args := strings.Join(pl.command(localIdentity("VayoTest")), " ")
			if !strings.Contains(args, "VayoTest") || strings.Contains(args, "${") || !strings.Contains(args, " -cp ") || strings.Contains(args, "natives-linux") || strings.Contains(args, "natives-macos") {
				t.Error("wrong args", args[:min(250, len(args))])
			}
			if loader != nil && !strings.Contains(args, "KnotClient") {
				t.Fatal("Fabric")
			}
			t.Log("libraries", len(pl.classpath), "java", pl.java, "native jars", len(pl.nativeJars))
		})
	}
}

type offlineAssets map[string][]byte

func (m offlineAssets) RoundTrip(r *http.Request) (*http.Response, error) {
	b, ok := m[r.URL.String()]
	if !ok {
		return nil, fmt.Errorf("unexpected request %s", r.URL)
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b))}, nil
}
func TestStandalone(t *testing.T) {
	root = t.TempDir()
	old := client
	orig := catalog
	defer func() { client = old; catalog = orig }()
	cache := offlineAssets{}
	client = &http.Client{Transport: cache}
	file := func(name string, b []byte) artifact {
		address := "https://piston-data.mojang.com/" + name
		cache[address] = b
		return artifact{ID: name, URL: address, SHA1: fmt.Sprintf("%x", sha1.Sum(b)), Size: int64(len(b))}
	}

	obj := []byte("test resource")
	h := fmt.Sprintf("%x", sha1.Sum(obj))
	cache["https://resources.download.minecraft.net/"+h[:2]+"/"+h] = obj
	index := file("example", []byte(fmt.Sprintf(`{"virtual":true,"objects":{"fixture":{"hash":"%s","size":13}}}`, h)))
	// Keep the mock payloads at distinct paths.
	clientFile := file("local.jar", []byte("fixture"))
	b, _ := json.Marshal(Object{"id": "test", "type": "release", "assetIndex": index, "mainClass": "demo.Main", "downloads": Object{"client": clientFile}, "minecraftArguments": "--username ${auth_player_name} --gameDir ${game_directory}"})
	m := file("metadata", b)
	catalog = []Edition{{Version: "test", URL: m.URL, SHA1: m.SHA1}}
	p, e := newProfile("test", "Local", "Vanilla", false)
	if e != nil {
		t.Fatal(e)
	}
	for range 2 {
		pl, e := prepareGame(p)
		if e != nil {
			t.Fatal(e)
		}
		if !exists(join(pl.legacy, "fixture")) || !strings.Contains(strings.Join(pl.command(localIdentity("Vayo")), " "), "demo.Main --username Vayo") {
			t.Fatal("preparation")
		}
		clear(cache)
	}
}
func TestUnpack(t *testing.T) {
	root = t.TempDir()
	for _, rel := range []string{"overrides/config/a.txt", "overrides/../../escape"} {
		file := join(root, "test.mrpack")
		out, _ := os.Create(file)
		z := zip.NewWriter(out)
		w, _ := z.Create("modrinth.index.json")
		io.WriteString(w, `{"name":"Sample","formatVersion":1,"game":"minecraft","dependencies":{"minecraft":"1.21.1","fabric-loader":"0.20.1"}}`)
		w, _ = z.Create(rel)
		io.WriteString(w, "test")
		z.Close()
		out.Close()
		id, e := unpackPack(file, "1.21.1")
		if strings.Contains(rel, "..") {
			if e == nil {
				t.Fatal("invalid path")
			}
		} else if e != nil || !exists(join(instances(), id, "minecraft", "config", "a.txt")) {
			t.Fatal("import", e)
		}
	}
}

func TestOldProfiles(t *testing.T) {
	root = t.TempDir()
	dir := join(instances(), "Vayo-1.21.1")
	if e := write(join(dir, "mmc-pack.json"), []byte(`{"components":[{"uid":"net.minecraft","version":"1.21.1"},{"uid":"net.fabricmc.fabric-loader","version":"0.20.1"}]}`)); e != nil {
		t.Fatal(e)
	}
	if e := write(join(dir, "instance.cfg"), []byte("[General]\nname=С друзьями\n")); e != nil {
		t.Fatal(e)
	}
	world := join(dir, "minecraft", "saves", "Test", "level.dat")
	if e := write(world, []byte("world")); e != nil {
		t.Fatal(e)
	}
	profiles := list()
	if len(profiles) != 1 || profiles[0].Name != "С друзьями" || profiles[0].Build != "0.20.1" {
		t.Fatal(profiles)
	}
	if _, e := action(Request{Action: "choose", MC: "1.21.1", Loader: "Fabric"}); e != nil {
		t.Fatal(e)
	}
	if len(list()) != 1 || !exists(world) {
		t.Fatal("old profile")
	}
}
