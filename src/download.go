package main

import (
	"archive/zip"

	"crypto/sha512"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	"path/filepath"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(r *http.Request, prev []*http.Request) error {
	if r.URL.Scheme == "http" && (r.URL.Host == "ely.by" || r.URL.Host == "www.ely.by" || r.URL.Host == "skinsystem.ely.by" || r.URL.Host == "textures.minecraft.net") {
		r.URL.Scheme = "https"
	}
	if len(prev) > 6 || r.URL.Scheme != "https" {
		return errors.New("Перенаправление недоступно")
	}
	return nil
}}

func fetch(address string) (io.ReadCloser, error) {
	q, e := http.NewRequest("GET", address, nil)
	if e != nil {
		return nil, e
	}
	q.Header.Set("User-Agent", "Vayolaunch/0.4.1 (Windows; personal Minecraft launcher)")
	res, e := client.Do(q)
	if e != nil {
		return nil, e
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, errf("%s · %s", q.URL.Host, res.Status)
	}
	return res.Body, nil
}
func get(address string, limit int64) ([]byte, error) {
	f, e := fetch(address)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(b)) > limit {
		return nil, errors.New("Слишком большой ответ")
	}
	return b, e
}
func api(path string, v any) error {
	b, e := get("https://api.modrinth.com/v2/"+path, 32<<20)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func download(address, dest, hash string) error {
	u, e := url.Parse(address)
	if e != nil || u.Scheme != "https" || !(u.Host == "cdn.modrinth.com" || u.Host == "cdn-raw.modrinth.com") {
		return errors.New("Неизвестный источник файла")
	}
	h := sha512.New()
	if len(hash) != h.Size()*2 {
		return errors.New("Отсутствует контрольная сумма")
	}
	f, e := fetch(address)
	if e != nil {
		return e
	}
	defer f.Close()
	out, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if e != nil {
		return e
	}
	_, e = io.Copy(io.MultiWriter(out, h), io.LimitReader(f, 2<<30))
	err := out.Close()
	if e != nil {
		return e
	}
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != strings.ToLower(hash) {
		return errors.New("Контрольная сумма файла не совпала. Установка прервана")
	}
	return nil
}
func extract(path, folder string) error {
	z, e := zip.OpenReader(path)
	if e != nil {
		return e
	}
	defer z.Close()
	for _, f := range z.File {
		if !filepath.IsLocal(f.Name) || strings.ContainsAny(f.Name, "\\:") || f.Mode()&os.ModeSymlink != 0 {
			return errors.New("Недопустимый путь в архиве")
		}
		if f.FileInfo().IsDir() {
			continue
		}
		dest := join(folder, f.Name)
		if e = os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
			return e
		}
		in, e := f.Open()
		if e != nil {
			return e
		}
		out, e := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if e != nil {
			in.Close()
			return e
		}
		_, e = io.Copy(out, in)
		in.Close()
		ec := out.Close()
		if e != nil {
			return e
		}
		if ec != nil {
			return ec
		}
	}
	return nil
}
