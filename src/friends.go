package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed data/rooms.json
var roomCatalog []byte
var roomReleases map[string]Version

const lanProject = "Oa7hwPmG"

func init() {
	if json.Unmarshal(roomCatalog, &roomReleases) != nil {
		panic("LAN+")
	}
}
func roomVersion(p Profile) Version { return roomReleases[p.MC+" "+p.Loader] }

type presence struct {
	mu      sync.Mutex
	stop    context.CancelFunc
	epoch   int
	status  string
	profile string
}

var visibility presence
var relay = "https://ntfy.sh"
var discoveryClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var noncePattern = regexp.MustCompile("^[0-9a-f]{32}$")
var unavailable = errors.New("Поиск недоступен. Проверь интернет или попробуй позже. Войти по приглашению LAN+ можно без поиска.")

func presenceTopic(nick string) string {
	sha := sha256.Sum256([]byte("vayolaunch4/" + strings.ToLower(nick)))
	return fmt.Sprintf("vayo4_%x", sha[:24])
}
func sendSignal(ctx context.Context, topic, message string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "POST", relay+"/"+topic, strings.NewReader(message))
	if e != nil {
		return e
	}
	req.Header.Set("X-Cache", "no")
	req.Header.Set("X-Firebase", "no")
	req.Header.Set("User-Agent", "Vayolaunch/0.4.0")
	res, e := discoveryClient.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return unavailable
	}
	return nil
}

// Subscribe before publishing a request so a fast response is never lost.
func listenSignals(ctx context.Context, topic string, open func() error, message func(string) bool) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", relay+"/"+topic+"/json", nil)
	if e != nil {
		return e
	}
	req.Header.Set("User-Agent", "Vayolaunch/0.4.0")
	idle := time.AfterFunc(12*time.Second, cancel)
	defer idle.Stop()
	res, e := discoveryClient.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return unavailable
	}
	lines := bufio.NewScanner(res.Body)
	ready := false
	for lines.Scan() {
		var ev struct{ Event, Message string }
		if json.Unmarshal(lines.Bytes(), &ev) != nil {
			return unavailable
		}
		idle.Reset(90 * time.Second)
		if ev.Event == "open" && !ready {
			if e = open(); e != nil {
				return e
			}
			ready = true
		} else if ev.Event == "message" && ready && message(ev.Message) {
			return nil
		}
	}
	return unavailable
}
func (v *presence) get() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.status == "" {
		return "off"
	}
	return v.status
}
func (v *presence) update(p Profile) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.profile = p.MC + "|" + p.Loader
}
func (v *presence) hide() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.stop != nil {
		v.stop()
		v.stop = nil
	}
	v.epoch++
	v.status = "off"
}
func (v *presence) start(nick string, p Profile) error {
	if !nickPattern.MatchString(nick) {
		return errors.New("Сначала укажи свой ник")
	}
	v.hide()
	v.mu.Lock()
	defer v.mu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	v.stop = cancel
	epoch := v.epoch
	v.status = "connecting"
	v.profile = p.MC + "|" + p.Loader
	set := func(s string) {
		v.mu.Lock()
		defer v.mu.Unlock()
		if v.epoch == epoch {
			v.status = s
		}
	}
	go func() {
		var last time.Time
		for ctx.Err() == nil {
			listenSignals(ctx, presenceTopic(nick), func() error { set("visible"); return nil }, func(nonce string) bool {
				if !noncePattern.MatchString(nonce) || time.Since(last) < time.Second {
					return false
				}
				last = time.Now()
				v.mu.Lock()
				reply := v.profile
				v.mu.Unlock()
				return sendSignal(ctx, "vayo4_reply_"+nonce, reply) != nil
			})
			set("retry")
			select {
			case <-ctx.Done():
				return
			case <-time.After(20 * time.Second):
			}
		}
	}()
	return nil
}
func findFriend(nick, self string, wait time.Duration) (Object, error) {
	if !nickPattern.MatchString(nick) {
		return nil, errors.New("Введи ник из 1–16 латинских букв, цифр или знаков _")
	}
	if strings.EqualFold(nick, self) {
		return nil, errors.New("Это твой ник. У друга должен быть другой ник")
	}
	var id [16]byte
	rand.Read(id[:])
	nonce := fmt.Sprintf("%x", id)
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	var found Object
	var deadline *time.Timer
	expired := make(chan struct{})
	e := listenSignals(ctx, "vayo4_reply_"+nonce, func() error {
		if err := sendSignal(ctx, presenceTopic(nick), nonce); err != nil {
			return err
		}
		deadline = time.AfterFunc(wait, func() { close(expired); cancel() })
		return nil
	}, func(reply string) bool {
		mc, loader, ok := strings.Cut(reply, "|")
		if !ok || !validID(mc) || (loader != "Vanilla" && loader != "Forge" && loader != "Fabric") {
			return false
		}
		found = Object{"found": true, "mc": mc, "loader": loader}
		return true
	})
	if deadline != nil {
		deadline.Stop()
	}
	if found != nil && e == nil {
		return found, nil
	}
	select {
	case <-expired:
		return Object{"found": false}, nil
	default:
		return nil, unavailable
	}
}
