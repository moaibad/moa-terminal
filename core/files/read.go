package files

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
	"unicode/utf8"

	"moa/proto"
)

// sniff is how much of a file decides whether it is text.
const sniff = 8 << 10

// Read hands back a file's text. Unless, when set, is the Modified the
// caller already has: a file untouched since then comes back Same and
// without its text, which is what the panel polls with while it shows.
func Read(root, rel string, unless time.Time) (proto.FileContent, error) {
	abs, clean, err := resolve(root, rel)
	if err != nil {
		return proto.FileContent{}, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return proto.FileContent{}, fmt.Errorf("files: %w", err)
	}
	if info.IsDir() {
		return proto.FileContent{}, errors.New("files: that is a folder")
	}
	out := proto.FileContent{Path: clean, Size: info.Size(), Modified: info.ModTime()}
	if !unless.IsZero() && !info.ModTime().After(unless) {
		out.Same = true
		return out, nil
	}
	f, err := os.Open(abs)
	if err != nil {
		return proto.FileContent{}, fmt.Errorf("files: %w", err)
	}
	defer f.Close()
	// One byte past the limit, so a file exactly at it is not called cut.
	buf, err := io.ReadAll(io.LimitReader(f, proto.MaxRead+1))
	if err != nil {
		return proto.FileContent{}, fmt.Errorf("files: %w", err)
	}
	if binary(buf) {
		out.Binary = true
		return out, nil
	}
	if len(buf) > proto.MaxRead {
		buf = buf[:proto.MaxRead]
		out.Truncated = true
	}
	out.Text = string(buf)
	return out, nil
}

// binary calls a file binary on a NUL byte or on bytes that are not UTF-8,
// looking only at the head: that is what every editor does, and reading
// the whole of a 2 MB file to decide costs more than it is worth.
func binary(buf []byte) bool {
	head := buf
	if len(head) > sniff {
		head = head[:sniff]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return true
	}
	// A multi-byte rune may straddle the end of what was sniffed, so drop
	// up to three trailing bytes rather than call a UTF-8 file binary for
	// a rune that was only cut in half.
	for i := 0; i < 3 && len(head) > 0 && !utf8.Valid(head); i++ {
		head = head[:len(head)-1]
	}
	return !utf8.Valid(head)
}
