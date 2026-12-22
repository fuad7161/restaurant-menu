package qrmark

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"
)

func solid(c color.RGBA, w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	return img
}

// The middle of the code shows the badge: the brand colour behind the letter, or the logo.
// (That the result still scans was checked with zxing-cpp at 120-640 px; see the commit message.)
func TestRenderBadge(t *testing.T) {
	brand := color.RGBA{0x1f, 0x6f, 0x4a, 0xff}
	red := color.RGBA{0xff, 0, 0, 0xff}
	for name, c := range map[string]struct {
		logo image.Image
		want color.RGBA
	}{
		"letter":    {nil, brand},
		"wide logo": {solid(red, 300, 200), red},
	} {
		b, err := Render("https://bosho.food/t/0123456789abcdef", 640, c.logo, "ব", brand)
		if err != nil {
			t.Fatal(name, err)
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(name, err)
		}
		mid := img.Bounds().Dx() / 2
		// inside the badge, below-left of the letter
		if got := color.RGBAModel.Convert(img.At(mid-40, mid+40)).(color.RGBA); got != c.want {
			t.Errorf("%s: badge pixel = %v, want %v", name, got, c.want)
		}
	}
}

// The tab icon is the logo in a circle: the corners stay transparent, the middle is the logo.
func TestRoundIcon(t *testing.T) {
	logo := image.NewRGBA(image.Rect(0, 0, 90, 60)) // not square: the centre square is used
	draw.Draw(logo, logo.Bounds(), image.NewUniform(color.RGBA{0, 0x80, 0, 0xff}), image.Point{}, draw.Src)
	b, err := RoundIcon(logo, 64)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 64 {
		t.Fatalf("size %d", img.Bounds().Dx())
	}
	if _, _, _, a := img.At(1, 1).RGBA(); a != 0 {
		t.Error("corner is not transparent")
	}
	if r, g, _, a := img.At(32, 32).RGBA(); a == 0 || g>>8 < 0x70 || r>>8 > 0x10 {
		t.Error("middle is not the logo")
	}
}

// A logo whose header claims a huge picture is refused before it is decoded.
func TestDecodeLogoRefusesHugePictures(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 13000, 1)))
	if _, err := DecodeLogo(b.Bytes()); err == nil {
		t.Fatal("a 13000 px wide logo was decoded")
	}
	b.Reset()
	png.Encode(&b, solid(color.RGBA{200, 30, 30, 255}, 64, 64))
	if _, err := DecodeLogo(b.Bytes()); err != nil {
		t.Fatalf("a 64×64 logo refused: %v", err)
	}
}
