package main

import (
	"bytes"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type identity struct {
	Name, UUID, Type, Client, XUID, Token string
	Online                                bool
}

var session identity

func localIdentity(name string) identity {
	// Minecraft's standard UUID v3 format for a local player.
	id := md5.Sum([]byte("OfflinePlayer:" + name))
	id[6] = id[6]&15 | 48
	id[8] = id[8]&63 | 128
	return identity{Name: name, UUID: fmt.Sprintf("%x", id), Type: "legacy", Token: "0", XUID: "0", Client: "0"}
}

var appID = regexp.MustCompile("(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")

func clientID() string {
	path, e := os.Executable()
	if e != nil {
		return ""
	}
	b, _ := os.ReadFile(join(filepath.Dir(path), "client-id.txt"))
	s := strings.TrimSpace(string(b))
	if !appID.MatchString(s) {
		return ""
	}
	return s
}

const msBase = "https://login.microsoftonline.com/consumers/oauth2/v2.0/"

func loginRequest(endpoint string, data any, bearer string, out any) error {
	method := "POST"
	ct := "application/json"
	var body io.Reader
	switch v := data.(type) {
	case nil:
		method = "GET"
	case url.Values:
		ct = "application/x-www-form-urlencoded"
		body = strings.NewReader(v.Encode())
	default:
		b, e := json.Marshal(v)
		if e != nil {
			return e
		}
		body = bytes.NewReader(b)
	}
	req, e := http.NewRequest(method, endpoint, body)
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", ct)
	req.Header.Set("Accept", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	hc := http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := hc.Do(req)
	if e != nil {
		return errors.New("Сервис входа недоступен")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return errf("%s · %s. Проверь доступ приложения и наличие Minecraft Java на аккаунте.", req.URL.Host, res.Status)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out)
}
func signIn() error {
	id := clientID()
	if id == "" {
		return errors.New("Вход Microsoft для этой сборки не настроен")
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	defer l.Close()
	callback := "http://localhost:" + fmt.Sprint(l.Addr().(*net.TCPAddr).Port) + "/callback"
	verifier := rand.Text() + rand.Text()
	state := rand.Text()
	challenge := sha256.Sum256([]byte(verifier))
	params := url.Values{"client_id": {id}, "redirect_uri": {callback}, "scope": {"XboxLive.signin"}, "response_type": {"code"}, "state": {state}, "code_challenge_method": {"S256"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])}}
	codeChan := make(chan string, 1)
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/callback" || r.URL.Query().Get("state") != state {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, "Вернись в Vayolaunch. Эту вкладку можно закрыть.")
		select {
		case codeChan <- r.URL.Query().Get("code"):
		default:
		}
	})}
	go server.Serve(l)
	defer server.Close()
	progress.Store("Заверши вход Microsoft в браузере")
	if e = openPath(msBase + "authorize?" + params.Encode()); e != nil {
		return e
	}
	var code string
	select {
	case code = <-codeChan:
	case <-time.After(4 * time.Minute):
		return errors.New("Время ожидания входа истекло")
	}
	if code == "" {
		return errors.New("Вход отменён")
	}
	progress.Store("Проверяю профиль Minecraft Java")
	var ms struct {
		Access string `json:"access_token"`
	}
	if e = loginRequest(msBase+"token", url.Values{"client_id": {id}, "redirect_uri": {callback}, "grant_type": {"authorization_code"}, "code": {code}, "code_verifier": {verifier}}, "", &ms); e != nil {
		return e
	}
	var xbox struct{ Token string }
	if e = loginRequest("https://user.auth.xboxlive.com/user/authenticate", Object{"Properties": Object{"AuthMethod": "RPS", "SiteName": "user.auth.xboxlive.com", "RpsTicket": "d=" + ms.Access}, "RelyingParty": "http://auth.xboxlive.com", "TokenType": "JWT"}, "", &xbox); e != nil {
		return e
	}
	var xsts struct {
		Token         string
		DisplayClaims struct{ Xui []struct{ Uhs, Xid string } }
	}
	if e = loginRequest("https://xsts.auth.xboxlive.com/xsts/authorize", Object{"Properties": Object{"SandboxId": "RETAIL", "UserTokens": []string{xbox.Token}}, "RelyingParty": "rp://api.minecraftservices.com/", "TokenType": "JWT"}, "", &xsts); e != nil {
		return e
	}
	if len(xsts.DisplayClaims.Xui) == 0 {
		return errors.New("Не найден профиль Xbox")
	}
	x := xsts.DisplayClaims.Xui[0]
	var mc struct {
		Access string `json:"access_token"`
	}
	if e = loginRequest("https://api.minecraftservices.com/authentication/login_with_xbox", Object{"identityToken": "XBL3.0 x=" + x.Uhs + ";" + xsts.Token}, "", &mc); e != nil {
		return e
	}
	var prof struct{ Name, ID string }
	if e = loginRequest("https://api.minecraftservices.com/minecraft/profile", nil, mc.Access, &prof); e != nil {
		return e
	}
	if prof.ID == "" || prof.Name == "" || mc.Access == "" {
		return errors.New("Нет профиля Minecraft Java")
	}
	session = identity{Name: prof.Name, UUID: prof.ID, Token: mc.Access, Type: "msa", XUID: x.Xid, Client: id, Online: true}
	return nil
}
