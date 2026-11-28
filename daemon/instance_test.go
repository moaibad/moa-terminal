package daemon

import (
	"errors"
	"testing"
)

func TestInstanceLockIsExclusivePerHome(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	release, err := AcquireInstance(a)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AcquireInstance(a); !errors.Is(err, ErrRunning) {
		t.Fatalf("second lock on the same home: %v", err)
	}
	other, err := AcquireInstance(b)
	if err != nil {
		t.Fatalf("another home must not be blocked: %v", err)
	}
	other()
	release()
	again, err := AcquireInstance(a)
	if err != nil {
		t.Fatalf("lock not released: %v", err)
	}
	again()
}
