package pptx

import (
	"bytes"
	"image"
	_ "image/gif" // decoders for image.DecodeConfig
	_ "image/jpeg"
	_ "image/png"
	"strings"
)

// Image returns the bytes of an image and its format, sniffed from those
// bytes and never from the part's name: "png", "jpg", "gif", "svg", "emf",
// "wmf", "tiff", "bmp", "webp", or "other" for anything else, including a PNG,
// JPEG or GIF whose header cannot be decoded. It enforces MaxImageSize per
// image and, with everything else read from p, MaxTotalRead. Image reads the
// file again; p holds no open file. A Presentation is not safe for concurrent
// use: Image updates the shared read budget.
func (p *Presentation) Image(ref ImageRef) (data []byte, ext string, err error) {
	k, err := openPackage(p.path, p.budget)
	if err != nil {
		return nil, "", err
	}
	defer k.close()
	data, err = k.read(string(ref), MaxImageSize, "an image")
	if err != nil {
		return nil, "", err
	}
	return data, sniffImage(data), nil
}

// sniffImage names the format of image data from its leading bytes. PNG, JPEG
// and GIF must also decode as far as their header.
func sniffImage(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return decodable(b, "png")
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return decodable(b, "jpg")
	case bytes.HasPrefix(b, []byte("GIF87a")), bytes.HasPrefix(b, []byte("GIF89a")):
		return decodable(b, "gif")
	case isSVG(b):
		return "svg"
	case len(b) >= 44 && bytes.Equal(b[:4], []byte{1, 0, 0, 0}) && bytes.Equal(b[40:44], []byte(" EMF")):
		return "emf"
	case bytes.HasPrefix(b, []byte{0xD7, 0xCD, 0xC6, 0x9A}):
		return "wmf"
	case bytes.HasPrefix(b, []byte("II*\x00")), bytes.HasPrefix(b, []byte("MM\x00*")):
		return "tiff"
	case len(b) >= 14 && bytes.HasPrefix(b, []byte("BM")):
		return "bmp"
	case len(b) >= 12 && bytes.HasPrefix(b, []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "webp"
	}
	return "other"
}

// decodable returns ext if the standard library can read the image header
// (the formats it knows), else "other".
func decodable(b []byte, ext string) string {
	if _, _, err := image.DecodeConfig(bytes.NewReader(b)); err != nil {
		return "other"
	}
	return ext
}

// isSVG reports whether the data is an XML document whose root is svg: it
// looks for "<svg" in the first kilobyte, after an optional XML declaration.
func isSVG(b []byte) bool {
	head := string(b[:min(len(b), 1024)])
	head = strings.TrimSpace(strings.TrimPrefix(head, "\ufeff"))
	return (strings.HasPrefix(head, "<?xml") || strings.HasPrefix(head, "<svg")) && strings.Contains(head, "<svg")
}
