package sessions

// ring keeps the last N bytes of terminal output so a reconnecting window
// can repaint the screen.
type ring struct {
	buf   []byte
	size  int
	start int
	n     int
}

func newRing(size int) *ring { return &ring{buf: make([]byte, size), size: size} }

func (r *ring) Write(p []byte) {
	if len(p) >= r.size {
		copy(r.buf, p[len(p)-r.size:])
		r.start, r.n = 0, r.size
		return
	}
	for len(p) > 0 {
		end := (r.start + r.n) % r.size
		if r.n == r.size { // full: overwrite oldest
			k := copy(r.buf[r.start:min(r.size, r.start+len(p))], p)
			r.start = (r.start + k) % r.size
			p = p[k:]
			continue
		}
		limit := r.size
		if end < r.start {
			limit = r.start
		}
		k := copy(r.buf[end:limit], p)
		r.n += k
		p = p[k:]
	}
}

// Bytes returns the buffered output, oldest first.
func (r *ring) Bytes() []byte {
	out := make([]byte, r.n)
	if r.start+r.n <= r.size {
		copy(out, r.buf[r.start:r.start+r.n])
	} else {
		k := copy(out, r.buf[r.start:])
		copy(out[k:], r.buf[:r.n-k])
	}
	return out
}
