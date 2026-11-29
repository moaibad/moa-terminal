//go:build !darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// Only macOS needs its backdrop adjusted after the window exists; Windows
// takes its Acrylic straight from the window options.
func platformAfterCreate(*application.WebviewWindow) {}
