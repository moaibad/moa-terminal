//go:build windows

package agy

import "testing"

func TestNormDir(t *testing.T) {
	if normDir("/C:/Users/acerf") != normDir(`c:\users\acerf\`) {
		t.Fatal("normDir mismatch")
	}
	if normDir("file:///d%3A/Code/x") != normDir(`D:\Code\x`) {
		t.Fatal("file uri mismatch")
	}
}
