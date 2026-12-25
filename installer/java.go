// Download unmodified Temurin Windows x64 JRE archives for the web setup.
package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type runtimeFile struct {
	version, sha, url string
	size              int64
}

var files = []runtimeFile{
	{"8", "24c1162da5716dc261a57544a9a97ab302f5b3bd425ebea68769a39a29af3efe", "https://github.com/adoptium/temurin8-binaries/releases/download/jdk8u514-b01/OpenJDK8U-jre_x64_windows_hotspot_8u514b01.zip", 40149424},
	{"17", "739d8f2fd286dc2736d55cc8c9260980baefd275ad48cda242335bb0f08e0795", "https://github.com/adoptium/temurin17-binaries/releases/download/jdk-17.0.21.1%2B2/OpenJDK17U-jre_x64_windows_hotspot_17.0.21.1_2.zip", 43874958},
	{"21", "e15ee1e54a5a3b38027a09cedfa87bc3348d7dd3ce50866dd3d9671d7fffc6c1", "https://github.com/adoptium/temurin21-binaries/releases/download/jdk-21.0.13.1%2B2/OpenJDK21U-jre_x64_windows_hotspot_21.0.13.1_2.zip", 49108427},
	{"25", "3260a1b9899f30ac80d737daafc053042c525249f52d066101fbf81d78d73f25", "https://github.com/adoptium/temurin25-binaries/releases/download/jdk-25.0.5.1%2B2/OpenJDK25U-jre_x64_windows_hotspot_25.0.5.1_2.zip", 58599439},
}
var httpClient = http.Client{Timeout: 20 * time.Minute, CheckRedirect: func(r *http.Request, prev []*http.Request) error {
	if len(prev) > 8 || r.URL.Scheme != "https" {
		return fmt.Errorf("redirect rejected")
	}
	return nil
}}

func valid(name string, item runtimeFile) bool {
	f, err := os.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, item.size+1))
	return e == nil && n == item.size && fmt.Sprintf("%x", h.Sum(nil)) == item.sha
}
func fetchOne(name string, item runtimeFile) error {
	res, e := httpClient.Get(item.url)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("HTTP %s", res.Status)
	}
	f, e := os.CreateTemp(filepath.Dir(name), ".temurin-*.part")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(res.Body, item.size+1))
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if n != item.size || fmt.Sprintf("%x", h.Sum(nil)) != item.sha {
		return fmt.Errorf("SHA-256 mismatch")
	}
	return os.Rename(f.Name(), name)
}
func install(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	for _, item := range files {
		name := filepath.Join(dir, "java"+item.version+".zip")
		fmt.Printf("Eclipse Temurin Java %s / %.1f MB\r\n", item.version, float64(item.size)/1e6)
		if valid(name, item) {
			continue
		}
		var err error
		for i := 0; i < 3; i++ {
			if i != 0 {
				time.Sleep(time.Second * time.Duration(i*2))
			}
			err = fetchOne(name, item)
			if err == nil {
				break
			}
			fmt.Printf("Retry %d/3\r\n", i+1)
		}
		if err != nil {
			return fmt.Errorf("Java %s installation failed", item.version)
		}
	}
	return nil
}
func main() {
	if len(os.Args) != 2 || !filepath.IsAbs(os.Args[1]) {
		os.Exit(2)
	}
	if err := install(os.Args[1]); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
