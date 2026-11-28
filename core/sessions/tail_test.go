package sessions

import (
	"bytes"
	"testing"
)

func TestRingTail(t *testing.T) {
	r := newRing(8)
	if r.tail(4) != nil {
		t.Fatal("empty ring has a tail")
	}
	r.Write([]byte("abc"))
	if got := r.tail(10); string(got) != "abc" {
		t.Fatalf("%q", got)
	}
	r.Write([]byte("defghij")) // wraps: holds "cdefghij"
	if got := r.tail(5); string(got) != "fghij" {
		t.Fatalf("%q", got)
	}
	if got := r.tail(8); !bytes.Equal(got, r.Bytes()) {
		t.Fatalf("%q vs %q", got, r.Bytes())
	}
}
