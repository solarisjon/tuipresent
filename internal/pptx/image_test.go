package pptx_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"reflect"
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// tinyImage is a 2x2 image to encode with the standard library encoders.
func tinyImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 200, A: 255})
	img.Set(1, 1, color.RGBA{B: 200, A: 255})
	return img
}

func encodePNG(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, tinyImage()); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func encodeJPEG(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, tinyImage(), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func encodeGIF(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := gif.Encode(&b, tinyImage(), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// withHeader returns n bytes, zero except for the given bytes at the given offsets.
func withHeader(n int, at map[int][]byte) []byte {
	b := make([]byte, n)
	for off, v := range at {
		copy(b[off:], v)
	}
	return b
}

// oneImage builds a deck with one picture whose media part is called name and
// holds data, opens it, and returns the presentation and the picture.
func oneImage(t *testing.T, name string, data []byte) (*pptx.Presentation, *pptx.Picture) {
	t.Helper()
	d := pptxtest.New()
	m := d.Media(name, data)
	d.AddSlide("titleOnly").Add(pptxtest.Picture(pptxtest.Frame{X: 914400, Y: 914400, W: 914400, H: 914400}, "alt", m))
	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, sh := range p.Slides[0].Shapes {
		if sh.Kind == pptx.ShapePicture {
			return p, sh.Picture
		}
	}
	t.Fatalf("no picture shape: %+v", p.Slides[0].Shapes)
	return nil, nil
}

func TestImageBytesAndFormatAreSniffedFromContentNotFromThePartName(t *testing.T) {
	for _, c := range []struct {
		name string // the media part's name: deliberately not always the truth
		data []byte
		want string
	}{
		{"photo.jpg", encodePNG(t), "png"},
		{"image1.png", encodeJPEG(t), "jpg"},
		{"anim.png", encodeGIF(t), "gif"},
		{"logo.bin", []byte(`<?xml version="1.0" encoding="UTF-8"?><svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`), "svg"},
		{"drawing.png", withHeader(88, map[int][]byte{0: {1, 0, 0, 0}, 40: []byte(" EMF")}), "emf"},
		{"clip.png", withHeader(40, map[int][]byte{0: {0xD7, 0xCD, 0xC6, 0x9A}}), "wmf"},
		{"scan.png", withHeader(32, map[int][]byte{0: []byte("II*\x00")}), "tiff"},
		{"scan2.png", withHeader(32, map[int][]byte{0: []byte("MM\x00*")}), "tiff"},
		{"paint.png", withHeader(30, map[int][]byte{0: []byte("BM")}), "bmp"},
		{"web.png", withHeader(30, map[int][]byte{0: []byte("RIFF"), 8: []byte("WEBPVP8 ")}), "webp"},
		{"mystery.png", []byte("hello, this is not an image"), "other"},
		{"broken.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("but no IHDR chunk follows")...), "other"},
	} {
		t.Run(c.want+"/"+c.name, func(t *testing.T) {
			p, pic := oneImage(t, c.name, c.data)

			data, ext, err := p.Image(pic.Ref)

			if err != nil {
				t.Fatal(err)
			}
			if ext != c.want {
				t.Errorf("ext = %q, want %q", ext, c.want)
			}
			if !bytes.Equal(data, c.data) {
				t.Errorf("got %d bytes back, want the %d bytes that were stored", len(data), len(c.data))
			}
		})
	}
}

// Fixture C, second slide ("Architecture"): a picture that is itself a content
// placeholder (idx 1, alt "Architecture diagram: A -> B", no frame of its own,
// image2.emf), a logo (alt "Company logo", at 9800000,365125, 1500000x1000000
// EMU, an 8x8 PNG) and a screenshot with no alt text (a 12x6 PNG).
func TestFixtureCPictures(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-c-mixed.pptx")
	if err != nil {
		t.Fatal(err)
	}
	var pics []pptx.Shape
	for _, sh := range p.Slides[1].Shapes {
		if sh.Kind == pptx.ShapePicture {
			pics = append(pics, sh)
		}
	}
	if len(pics) != 3 {
		t.Fatalf("got %d pictures, want 3: %+v", len(pics), p.Slides[1].Shapes)
	}

	for i, want := range []struct {
		alt      string
		ph       *pptx.Placeholder
		hasFrame bool
		ext      string
		width    int // pixels, 0 for formats the standard library cannot measure
	}{
		{"Architecture diagram: A -> B", &pptx.Placeholder{Idx: 1}, false, "emf", 0},
		{"Company logo", nil, true, "png", 8},
		{"", nil, true, "png", 12},
	} {
		sh := pics[i]
		if sh.Picture.Alt != want.alt {
			t.Errorf("picture %d alt = %q, want %q", i, sh.Picture.Alt, want.alt)
		}
		if !reflect.DeepEqual(sh.Placeholder, want.ph) {
			t.Errorf("picture %d placeholder = %+v, want %+v", i, sh.Placeholder, want.ph)
		}
		if sh.HasFrame != want.hasFrame {
			t.Errorf("picture %d HasFrame = %v, want %v", i, sh.HasFrame, want.hasFrame)
		}
		data, ext, err := p.Image(sh.Picture.Ref)
		if err != nil {
			t.Fatalf("picture %d: %v", i, err)
		}
		if ext != want.ext {
			t.Errorf("picture %d ext = %q, want %q", i, ext, want.ext)
		}
		if want.width != 0 {
			cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
			if err != nil || cfg.Width != want.width {
				t.Errorf("picture %d decodes as %+v (%v), want width %d", i, cfg, err, want.width)
			}
		}
	}
	// <a:off x="9800000" y="365125"/><a:ext cx="1500000" cy="1000000"/> on a 12192000 x 6858000 slide
	if f := pics[1].Frame; !approx(f.X, 9800000.0/12192000) || !approx(f.Y, 365125.0/6858000) ||
		!approx(f.Width, 1500000.0/12192000) || !approx(f.Height, 1000000.0/6858000) {
		t.Errorf("logo frame = %+v", f)
	}
}

func TestInsertedSVGReadsAsItsPNGFallback(t *testing.T) {
	d := pptxtest.New()
	fallback := d.Media("image1.png", encodePNG(t))
	svg := d.Media("image2.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`))
	d.AddSlide("titleOnly").Add(pptxtest.PictureWithSVG(pptxtest.Frame{X: 914400, Y: 914400, W: 914400, H: 914400}, "chart", fallback, svg))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	data, ext, err := p.Image(p.Slides[0].Shapes[0].Picture.Ref)
	if err != nil {
		t.Fatal(err)
	}
	if ext != "png" || !bytes.Equal(data, encodePNG(t)) {
		t.Errorf("got ext %q (%d bytes), want the PNG fallback", ext, len(data))
	}
}

func TestThePartShownTwiceHasOneRefAndADifferentPartAnother(t *testing.T) {
	d := pptxtest.New()
	logo := d.Media("logo.png", encodePNG(t))
	other := d.Media("other.png", encodeJPEG(t))
	f := pptxtest.Frame{X: 914400, Y: 914400, W: 914400, H: 914400}
	d.AddSlide("titleOnly").Add(pptxtest.Picture(f, "", logo), pptxtest.Picture(f, "", logo), pptxtest.Picture(f, "", other))
	d.AddSlide("titleOnly").Add(pptxtest.Picture(f, "", logo))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	ref := func(slide, shape int) pptx.ImageRef { return p.Slides[slide].Shapes[shape].Picture.Ref }
	if ref(0, 0) == "" || ref(0, 0) != ref(0, 1) || ref(0, 0) != ref(1, 0) {
		t.Errorf("the same part has refs %q, %q, %q, want one", ref(0, 0), ref(0, 1), ref(1, 0))
	}
	if ref(0, 2) == ref(0, 0) {
		t.Errorf("a different part has the same ref %q", ref(0, 2))
	}
}

func TestImageRefusesAPartThatDeclaresMoreThanTheImageLimitWithoutReadingIt(t *testing.T) {
	d := pptxtest.New()
	m := d.Media("big.png", nil)
	d.AddSlide("titleOnly").Add(pptxtest.Picture(pptxtest.Frame{X: 914400, Y: 914400, W: 914400, H: 914400}, "", m))
	// Four bytes that are not valid deflate data, declared as a gigabyte.
	d.RawEntryHeader(zip.FileHeader{
		Name:               "ppt/media/big.png",
		Method:             zip.Deflate,
		CompressedSize64:   4,
		UncompressedSize64: 1 << 30,
	}, []byte{0xFF, 0xFF, 0xFF, 0xFF})
	p, err := pptx.Open(d.Write(t)) // images are read on demand: opening is fine
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = p.Image(p.Slides[0].Shapes[0].Picture.Ref)

	if !errors.Is(err, pptx.ErrLimit) || !strings.Contains(err.Error(), "ppt/media/big.png") {
		t.Fatalf("err = %v, want pptx.ErrLimit naming ppt/media/big.png", err)
	}
}

func TestImageReadsCountAgainstTheTotalBudgetOpenStarted(t *testing.T) {
	// Opening this deck reads well under 20000 bytes of XML; each image is 30000.
	lower(t, &pptx.MaxTotalRead, 50000)
	d := pptxtest.New()
	f := pptxtest.Frame{X: 914400, Y: 914400, W: 914400, H: 914400}
	one := d.Media("one.bin", bytes.Repeat([]byte("1"), 30000))
	two := d.Media("two.bin", bytes.Repeat([]byte("2"), 30000))
	d.AddSlide("titleOnly").Add(pptxtest.Picture(f, "", one), pptxtest.Picture(f, "", two))
	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := p.Image(p.Slides[0].Shapes[0].Picture.Ref); err != nil {
		t.Fatalf("first image: %v, want success", err)
	}
	_, _, err = p.Image(p.Slides[0].Shapes[1].Picture.Ref)

	if !errors.Is(err, pptx.ErrLimit) || !strings.Contains(err.Error(), "total") {
		t.Fatalf("second image: err = %v, want pptx.ErrLimit mentioning the total", err)
	}
}

func TestImageLimitIsItsOwnLimitNotTheXMLOne(t *testing.T) {
	lower(t, &pptx.MaxImageSize, 1000) // MaxXMLPartSize stays at 32 MiB
	p, pic := oneImage(t, "two-kilobytes.bin", bytes.Repeat([]byte("x"), 2000))

	_, _, err := p.Image(pic.Ref)

	if !errors.Is(err, pptx.ErrLimit) {
		t.Fatalf("err = %v, want pptx.ErrLimit for a 2000 byte image over a 1000 byte limit", err)
	}
}

func TestAPictureWhoseImageIsMissingHasNoRefAndImageFailsForIt(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(pptxtest.PictureMissingImage(pptxtest.Frame{X: 914400, Y: 914400, W: 914400, H: 914400}, "lost"))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	pic := p.Slides[0].Shapes[0].Picture
	if pic.Alt != "lost" || pic.Ref != "" {
		t.Errorf("picture = %+v, want alt \"lost\" and no ref", pic)
	}
	if _, _, err := p.Image(pic.Ref); !errors.Is(err, pptx.ErrBadPackage) {
		t.Errorf("Image(no ref) err = %v, want pptx.ErrBadPackage", err)
	}
}

// PowerPoint stores some icons as an SVG only: the a:blip has no r:embed, and
// the SVG is in the svgBlip extension. The picture is that SVG, not a missing image.
func TestAPictureThatIsOnlyAnSVGReadsAsThatSVG(t *testing.T) {
	svgData := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`)
	d := pptxtest.New()
	svg := d.Media("icon.svg", svgData)
	d.AddSlide("titleOnly").Add(pptxtest.PictureWithSVG(pptxtest.Frame{X: 914400, Y: 914400, W: 304800, H: 304800}, "", nil, svg))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	var pic *pptx.Shape
	for i, s := range p.Slides[0].Shapes {
		if s.Kind == pptx.ShapePicture {
			pic = &p.Slides[0].Shapes[i]
		}
	}
	if pic == nil || pic.Picture == nil || pic.Picture.Ref == "" {
		t.Fatalf("picture = %+v, want a picture whose Ref is the SVG part", pic)
	}
	data, ext, err := p.Image(pic.Picture.Ref)
	if err != nil || ext != "svg" || !bytes.Equal(data, svgData) {
		t.Errorf("Image = %q, %q, %v; want the SVG bytes and ext svg", data, ext, err)
	}
}
