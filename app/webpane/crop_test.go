package webpane

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestCropPNGScalesAndClamps(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 100)) // a 100×50 CSS viewport at dpr 2
	img.Set(60, 40, color.RGBA{255, 0, 0, 255})
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	out, err := cropPNG(b.Bytes(), Rect{X: 25, Y: 15, Width: 10, Height: 10}, 2)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := png.Decode(bytes.NewReader(out))
	if got.Bounds().Dx() != 20 || got.Bounds().Dy() != 20 {
		t.Fatalf("size %v", got.Bounds())
	}
	if _, _, _, a := got.At(10, 10).RGBA(); a == 0 { // (60,40) minus the crop's corner (50,30)
		t.Fatal("the red pixel should be inside the crop")
	}
	// A clip running off the edge is cut to the picture.
	out, err = cropPNG(b.Bytes(), Rect{X: 90, Y: 40, Width: 50, Height: 50}, 2)
	if err != nil {
		t.Fatal(err)
	}
	got, _ = png.Decode(bytes.NewReader(out))
	if got.Bounds().Dx() != 20 || got.Bounds().Dy() != 20 {
		t.Fatalf("clamped size %v", got.Bounds())
	}
	if _, err := cropPNG(b.Bytes(), Rect{X: 500, Y: 500, Width: 5, Height: 5}, 2); err == nil {
		t.Fatal("a clip outside the picture should fail")
	}
}
