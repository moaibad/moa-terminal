package webpane

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"math"
)

// cropPNG cuts clip (CSS pixels of the page's viewport) out of a viewport
// capture in device pixels, dpr device pixels per CSS pixel. The clip is
// kept inside the picture.
func cropPNG(shot []byte, clip Rect, dpr float64) ([]byte, error) {
	img, err := png.Decode(bytes.NewReader(shot))
	if err != nil {
		return nil, err
	}
	if dpr <= 0 {
		dpr = 1
	}
	b := img.Bounds()
	r := image.Rect(
		int(math.Floor(clip.X*dpr)), int(math.Floor(clip.Y*dpr)),
		int(math.Ceil((clip.X+clip.Width)*dpr)), int(math.Ceil((clip.Y+clip.Height)*dpr)),
	).Add(b.Min).Intersect(b)
	if r.Empty() {
		return nil, errors.New("the element is outside the visible page")
	}
	sub, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		return nil, errors.New("can't crop this picture")
	}
	var out bytes.Buffer
	if err := png.Encode(&out, sub.SubImage(r)); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
