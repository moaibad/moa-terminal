package ports

import (
	"encoding/binary"
	"reflect"
	"testing"

	"moa/proto"
)

func TestParseTCP4Table(t *testing.T) {
	b := make([]byte, 4+3*tcp4RowSize)
	binary.LittleEndian.PutUint32(b, 3)
	row := func(i int, state uint32, addr [4]byte, port int, pid uint32) {
		r := b[4+i*tcp4RowSize:]
		binary.LittleEndian.PutUint32(r[0:], state)
		copy(r[4:8], addr[:])
		r[8], r[9] = byte(port>>8), byte(port) // network byte order
		binary.LittleEndian.PutUint32(r[20:], pid)
	}
	row(0, tcpStateListen, [4]byte{127, 0, 0, 1}, 5173, 412)
	row(1, tcpStateListen, [4]byte{0, 0, 0, 0}, 3000, 7)
	row(2, 5, [4]byte{127, 0, 0, 1}, 9999, 8) // established: not a listener
	got, err := parseTCP4Table(b)
	if err != nil {
		t.Fatal(err)
	}
	want := []proto.ListeningPort{
		{Port: 5173, PID: 412, Address: "127.0.0.1"},
		{Port: 3000, PID: 7, Address: "0.0.0.0"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestParseTCP6Table(t *testing.T) {
	b := make([]byte, 4+2*tcp6RowSize)
	binary.LittleEndian.PutUint32(b, 2)
	row := func(i int, addr [16]byte, port int, pid uint32) {
		r := b[4+i*tcp6RowSize:]
		copy(r[0:16], addr[:])
		r[20], r[21] = byte(port>>8), byte(port)
		binary.LittleEndian.PutUint32(r[48:], tcpStateListen)
		binary.LittleEndian.PutUint32(r[52:], pid)
	}
	loop := [16]byte{15: 1}
	row(0, loop, 8080, 9)
	row(1, [16]byte{}, 443, 10)
	got, err := parseTCP6Table(b)
	if err != nil {
		t.Fatal(err)
	}
	want := []proto.ListeningPort{
		{Port: 8080, PID: 9, Address: "::1"},
		{Port: 443, PID: 10, Address: "::"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

// A count larger than the buffer must be an error, not an out-of-range read.
func TestParseTCPTableTruncated(t *testing.T) {
	b := make([]byte, 4+tcp4RowSize)
	binary.LittleEndian.PutUint32(b, 2)
	if _, err := parseTCP4Table(b); err == nil {
		t.Fatal("want error")
	}
	if _, err := parseTCP6Table([]byte{1}); err == nil {
		t.Fatal("want error")
	}
}
