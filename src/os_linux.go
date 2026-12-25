package main

import (
	"errors"
	"fmt"
)

func showError(s string)       { panic(s) }
func approve(path string) bool { fmt.Println(path); return true }
func openPath(p string) error  { return errors.New("Только Windows") }
func lockData() error          { return nil }
