package pptx

import (
	"fmt"
	"strconv"
)

// emuPerPoint is the number of EMU (English Metric Units) in a point.
const emuPerPoint = 12700

// Open reads the .pptx file at path.
func Open(filename string) (*Presentation, error) {
	k, err := openPackage(filename)
	if err != nil {
		return nil, err
	}
	defer k.close()

	pres := &Presentation{}
	main, err := k.mainPart()
	if err != nil {
		return nil, err
	}
	root, err := k.xml(main)
	if err != nil {
		return nil, err
	}
	if sz := root.child("sldSz"); sz != nil {
		pres.SlideSize = Size{Width: emu(sz.attr("cx")) / emuPerPoint, Height: emu(sz.attr("cy")) / emuPerPoint}
	}
	rels, err := k.rels(main)
	if err != nil {
		return nil, err
	}
	byID := newRelMap(rels)
	for _, id := range root.child("sldIdLst").children("sldId") {
		r, ok := byID[id.relAttr("id")]
		if !ok || !r.is("slide") {
			return nil, fmt.Errorf("slide list entry %q has no slide relationship", id.relAttr("id"))
		}
		s, err := readSlide(k, resolve(main, r.target))
		if err != nil {
			return nil, err
		}
		pres.Slides = append(pres.Slides, s)
	}
	return pres, nil
}

// mainPart returns the name of the presentation part, from the package relationships.
func (k *pkg) mainPart() (string, error) {
	rels, err := k.rels("")
	if err != nil {
		return "", err
	}
	for _, r := range rels {
		if r.is("officeDocument") {
			return resolve("", r.target), nil
		}
	}
	return "", fmt.Errorf("not a PowerPoint file: no presentation part")
}

func emu(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func readSlide(k *pkg, name string) (Slide, error) {
	root, err := k.xml(name)
	if err != nil {
		return Slide{}, err
	}
	rels, err := k.rels(name)
	if err != nil {
		return Slide{}, err
	}
	var s Slide
	for _, sp := range root.child("cSld").child("spTree").children("sp") {
		ph := sp.child("nvSpPr").child("nvPr").child("ph")
		if kind, ok := placeholderKind(ph); ok {
			s.Shapes = append(s.Shapes, Shape{Kind: kind, Paragraphs: readParagraphs(sp.child("txBody"), newRelMap(rels))})
		}
	}
	return s, nil
}

// placeholderKind maps a p:ph element to a shape kind. It reports false for
// anything that is not a placeholder or not yet modelled.
func placeholderKind(ph *node) (ShapeKind, bool) {
	if ph == nil {
		return 0, false
	}
	switch ph.attr("type") {
	case "title":
		return ShapeTitle, true
	case "", "obj":
		return ShapeObject, true
	}
	return 0, false
}
