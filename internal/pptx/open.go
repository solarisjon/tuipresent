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
	byID := map[string]relationship{}
	for _, r := range rels {
		byID[r.id] = r
	}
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
	var s Slide
	for _, sp := range root.child("cSld").child("spTree").children("sp") {
		if ph := sp.child("nvSpPr").child("nvPr").child("ph"); ph.attr("type") == "title" {
			s.Shapes = append(s.Shapes, Shape{Kind: ShapeTitle, Paragraphs: readParagraphs(sp.child("txBody"))})
		}
	}
	return s, nil
}

func readParagraphs(txBody *node) []Paragraph {
	var out []Paragraph
	for _, p := range txBody.children("p") {
		var para Paragraph
		for _, r := range p.children("r") {
			para.Runs = append(para.Runs, Run{Text: r.child("t").text})
		}
		out = append(out, para)
	}
	return out
}
