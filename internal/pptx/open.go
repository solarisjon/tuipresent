package pptx

import (
	"fmt"
	"strconv"
)

// emuPerPoint is the number of EMU (English Metric Units) in a point.
const emuPerPoint = 12700

// Open reads the .pptx file at filename.
//
// Everything about the slides is read now; images are not, and are fetched
// with Presentation.Image, which reads the file again. The returned
// Presentation holds no open file.
//
// A file that is not a .pptx, or that is unsafe, fails with an error to test
// with errors.Is: ErrNotZip, ErrLegacyPPT, ErrStrict, ErrBadPackage and
// ErrLimit. Hidden slides are included (Slide.Hidden). A presentation with no
// slides is not an error here.
func Open(filename string) (*Presentation, error) {
	b := &budget{}
	k, err := openPackage(filename, b)
	if err != nil {
		return nil, err
	}
	defer k.close()

	pres := &Presentation{path: filename, budget: b}
	rd := &reader{k: k, parsed: map[string]*node{}}
	main, err := k.mainPart()
	if err != nil {
		return nil, err
	}
	root, err := k.xml(main)
	if err != nil {
		return nil, err
	}
	rd.defaults = root.child("defaultTextStyle")
	if sz := root.child("sldSz"); sz != nil {
		rd.slideW, rd.slideH = emu(sz.attr("cx")), emu(sz.attr("cy"))
		pres.SlideSize = Size{Width: rd.slideW / emuPerPoint, Height: rd.slideH / emuPerPoint}
	}
	rels, err := k.rels(main)
	if err != nil {
		return nil, err
	}
	byID := newRelMap(rels)
	for _, id := range root.child("sldIdLst").children("sldId") {
		r, ok := byID[id.relAttr("id")]
		if !ok || !r.is("slide") {
			return nil, fmt.Errorf("%w: slide list entry %q has no slide relationship", ErrBadPackage, id.relAttr("id"))
		}
		slidePart, err := resolve(main, r.target)
		if err != nil {
			return nil, err
		}
		s, err := rd.readSlide(slidePart)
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
			return resolve("", r.target)
		}
	}
	return "", fmt.Errorf("%w: no presentation part (not a PowerPoint file)", ErrBadPackage)
}

func emu(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func (rd *reader) readSlide(name string) (Slide, error) {
	k := rd.k
	root, err := k.xml(name) // not cached: a slide is read once, and a big deck must not stay in memory
	if err != nil {
		return Slide{}, err
	}
	rels, err := k.rels(name)
	if err != nil {
		return Slide{}, err
	}
	inh, err := rd.inheritanceOf(name, rels)
	if err != nil {
		return Slide{}, err
	}
	s := Slide{Hidden: hides(root.attr("show")), Layout: layoutKind(inh.layout)}
	sr := &slideReader{reader: rd, part: name, rels: newRelMap(rels), inh: inh, xf: identity}
	if err := sr.walk(root.child("cSld").child("spTree")); err != nil {
		return Slide{}, err
	}
	s.Shapes = sr.shapes
	for _, r := range rels {
		if r.is("notesSlide") && !r.external {
			notesPart, err := resolve(name, r.target)
			if err != nil {
				return Slide{}, err
			}
			if s.Notes, err = rd.readNotes(notesPart); err != nil {
				return Slide{}, err
			}
		}
	}
	return s, nil
}

// layoutKind classifies a slide layout by its type attribute.
func layoutKind(layout *node) LayoutKind {
	switch layout.attr("type") {
	case "title":
		return LayoutTitle
	case "secHead":
		return LayoutSectionHeader
	case "twoObj":
		return LayoutTwoObject
	case "twoTxTwoObj", "comparison":
		return LayoutComparison
	}
	return LayoutOther
}

// hides reports whether a p:sld show attribute hides the slide (xsd:boolean).
func hides(v string) bool { return v == "0" || v == "false" }

// readNotes returns the paragraphs of the body placeholder of a notes slide.
// The other placeholders (slide image, slide number) are not notes text.
func (rd *reader) readNotes(name string) ([]Paragraph, error) {
	root, err := rd.k.xml(name)
	if err != nil {
		return nil, err
	}
	rels, err := rd.k.rels(name)
	if err != nil {
		return nil, err
	}
	var out []Paragraph
	for _, sp := range root.child("cSld").child("spTree").children("sp") {
		if sp.child("nvSpPr").child("nvPr").child("ph").attr("type") == "body" {
			out = append(out, readParagraphs(sp.child("txBody"), newRelMap(rels), nil)...)
		}
	}
	return out, nil
}

// shapeKind decides what a p:sp is. It reports false for shapes that are not
// modelled: placeholders of other types, and shapes with no placeholder and no
// text.
func shapeKind(sp, ph *node) (ShapeKind, bool) {
	if ph == nil {
		return ShapeTextBox, sp.child("txBody") != nil
	}
	switch ph.attr("type") {
	case "title":
		return ShapeTitle, true
	case "ctrTitle":
		return ShapeCtrTitle, true
	case "subTitle":
		return ShapeSubTitle, true
	case "body":
		return ShapeBody, true
	case "dt":
		return ShapeDate, true
	case "ftr":
		return ShapeFooter, true
	case "sldNum":
		return ShapeSlideNumber, true
	case "", "obj":
		return ShapeObject, true
	}
	return 0, false
}

// placeholderInfo describes a p:ph element; nil for a shape that is not a placeholder.
func placeholderInfo(ph *node) *Placeholder {
	if ph == nil {
		return nil
	}
	idx, _ := strconv.Atoi(ph.attr("idx"))
	return &Placeholder{Type: ph.attr("type"), Idx: idx}
}
