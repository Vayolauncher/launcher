package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownload(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "archive") }))
	defer s.Close()
	item := runtimeFile{"17", fmt.Sprintf("%x", sha256.Sum256([]byte("archive"))), s.URL, 7}
	file := filepath.Join(t.TempDir(), "java17.zip")
	if fetchOne(file, item) != nil || !valid(file, item) {
		t.Fatal("download")
	}
	bad := item
	bad.sha = "incorrect"
	if fetchOne(file, bad) == nil || !valid(file, item) {
		t.Fatal("bad file replaced original")
	}
	if dir := os.Getenv("OFFLINE"); dir != "" {
		for _, f := range files {
			if !valid(filepath.Join(dir, "java"+f.version+".zip"), f) {
				t.Fatal(f.version)
			}
		}
	}
}
