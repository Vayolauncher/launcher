package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestForgeProfiles(t *testing.T) {
	root = t.TempDir()
	if _, e := newProfile("1.8.9", "", "Forge", false); e == nil {
		t.Fatal("unavailable Forge accepted")
	}
	if fits(Version{MC: []string{"1.20.1"}, Loaders: []string{"fabric"}}, "1.20.1", "mod", "Forge") {
		t.Fatal("loader mismatch")
	}
	for mc, b := range forgeBuilds {
		t.Run(mc, func(t *testing.T) {
			v, ok := edition(mc)
			if !ok {
				t.Fatal("unknown game version")
			}
			p, e := newProfile(mc, "", "Forge", v.Skins)
			if e != nil {
				t.Fatal(e)
			}
			x, e := forgeInstaller(p)
			if e != nil || !permitted(x.a.URL) || !shaPattern.MatchString(x.a.SHA1) || p.Build != b.Build {
				t.Fatal("invalid installer", e)
			}
			if dir := os.Getenv("FORGE_TEST"); dir != "" {
				jar := join(dir, mc+"-"+b.Build+".jar")
				if !verifyFile(jar, x.a) {
					t.Fatal("installer hash")
				}
				m, e := forgeDescription(jar, mc)
				if e != nil {
					t.Fatal(e)
				}
				var base metadata
				file := join(dir, "metaf", mc+".json")
				if !verifyFile(file, artifact{SHA1: v.SHA1}) || read(file, &base) != nil {
					t.Fatal("game metadata")
				}
				for _, l := range m.Libraries {
					a := l.Downloads.Artifact
					if a.URL == "" && safePath(a.Path) {
						if e := write(join(root, "Game", "cache", "libraries", a.Path), []byte("mock generated client")); e != nil {
							t.Fatal(e)
						}
					}
				}
				pl, e := makePlan(p, base, m)
				if e != nil {
					t.Fatal(e)
				}
				for _, item := range pl.files {
					if !permitted(item.a.URL) || !shaPattern.MatchString(item.a.SHA1) {
						t.Error(item.a.URL)
					}
				}
				args := strings.Join(pl.command(localIdentity("VayoTest")), " ")
				if strings.Contains(args, "${") || !strings.Contains(args, "--launchTarget") || !strings.Contains(args, m.MainClass) {
					t.Error("wrong args")
				}
				t.Log("Forge", p.Build, "libraries", len(pl.classpath), "java", pl.java, "args length", len(args))
			}
		})
	}
}
func TestRooms(t *testing.T) {
	root = t.TempDir()
	for pair, rel := range roomReleases {
		mc, loader, _ := strings.Cut(pair, " ")
		p, e := newProfile(mc, pair, loader, true)
		if e != nil {
			t.Fatal(e)
		}
		if rel.Project != lanProject || !fits(rel, mc, "mod", loader) {
			t.Fatal(pair)
		}
		if os.Getenv("LIVE") != "1" {
			continue
		}
		if e = save(settings(), Settings{ID: p.ID}); e != nil {
			t.Fatal(e)
		}
		if _, e = action(Request{Action: "rooms", ID: p.ID}); e != nil {
			t.Error(pair, e)
			continue
		}
		if _, e = action(Request{Action: "rooms", ID: p.ID}); e != nil {
			t.Error(pair, e)
		}
		for _, q := range list() {
			if q.ID == p.ID {
				t.Log(pair, q.Rooms, q.Counts)
				if !q.Rooms || q.Counts["mod"] < 2 || loader == "Fabric" && q.Counts["mod"] < 3 {
					t.Error(q)
				}
			}
		}
	}
}
func TestFriends(t *testing.T) {
	var mu sync.Mutex
	topics := map[string]chan string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		topic := strings.TrimSuffix(r.URL.Path, "/json")
		if r.Method == "POST" {
			if r.Header.Get("X-Cache") != "no" || r.Header.Get("X-Firebase") != "no" {
				t.Error("cache")
			}
			raw, _ := io.ReadAll(r.Body)
			mu.Lock()
			c := topics[topic]
			mu.Unlock()
			if c != nil {
				c <- string(raw)
			}
			w.WriteHeader(200)
			return
		}
		c := make(chan string, 8)
		mu.Lock()
		topics[topic] = c
		mu.Unlock()
		defer func() { mu.Lock(); delete(topics, topic); mu.Unlock() }()
		enc := json.NewEncoder(w)
		enc.Encode(Object{"event": "open"})
		w.(http.Flusher).Flush()
		for {
			select {
			case <-r.Context().Done():
				return
			case s := <-c:
				enc.Encode(Object{"event": "message", "message": s})
				w.(http.Flusher).Flush()
			}
		}
	}))
	prev := relay
	relay = srv.URL
	defer func() { srv.Close(); relay = prev }()
	var user presence
	defer user.hide()
	if e := user.start("Someone", Profile{MC: "1.20.1", Loader: "Forge"}); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 100 && user.get() != "visible"; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if user.get() != "visible" {
		t.Fatal("presence")
	}
	got, e := findFriend("SOMEONE", "Other", time.Second)
	if e != nil || got["found"] != true || got["loader"] != "Forge" || got["mc"] != "1.20.1" {
		t.Fatal(got, e)
	}
	user.hide()
	got, e = findFriend("Someone", "Other", 120*time.Millisecond)
	if e != nil || got["found"] != false {
		t.Fatal(got, e)
	}
	if _, e = findFriend("Me", "me", time.Second); e == nil {
		t.Fatal("self")
	}
	srv.Close()
	if _, e = findFriend("Someone", "Other", time.Second); e == nil {
		t.Fatal("network failure should not result in absence")
	}
}
