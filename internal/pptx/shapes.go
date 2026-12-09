package pptx

import (
	"fmt"
	"strings"
)

// slideReader collects the shapes of one slide, in z-order.
type slideReader struct {
	*reader
	part   string // the slide's part name, for resolving relationship targets
	rels   relMap
	inh    *inheritance
	shapes []Shape
	xf     transform // child space of the group being read -> slide EMU
	depth  int       // groups the walk is inside
}

// transform maps coordinates in the space a group's children are written in to
// slide EMU: slide = offset + scale * child, per axis.
type transform struct{ sx, sy, tx, ty float64 }

var identity = transform{sx: 1, sy: 1}

// group returns the transform for the children of a p:grpSp: its a:off/a:ext
// frame on the parent, and a:chOff/a:chExt, the child space mapped onto it. A
// child space with no extent cannot be scaled and is left at scale 1.
func (xf transform) group(grpSp *node) transform {
	x := grpSp.child("grpSpPr").child("xfrm")
	scale := func(ext, chExt string) float64 {
		if c := emu(chExt); c != 0 {
			return emu(ext) / c
		}
		return 1
	}
	gsx := scale(x.child("ext").attr("cx"), x.child("chExt").attr("cx"))
	gsy := scale(x.child("ext").attr("cy"), x.child("chExt").attr("cy"))
	return transform{
		sx: xf.sx * gsx,
		sy: xf.sy * gsy,
		tx: xf.tx + xf.sx*(emu(x.child("off").attr("x"))-gsx*emu(x.child("chOff").attr("x"))),
		ty: xf.ty + xf.sy*(emu(x.child("off").attr("y"))-gsy*emu(x.child("chOff").attr("y"))),
	}
}

// walk reads the children of a shape tree in document order.
func (sr *slideReader) walk(parent *node) error {
	for _, k := range parent.kids {
		switch k.local {
		case "sp":
			sr.readSp(k)
		case "cxnSp":
			sr.readOutline(k, ShapeConnector)
		case "pic":
			if err := sr.readPic(k); err != nil {
				return err
			}
		case "graphicFrame":
			sr.readGraphicFrame(k)
		case "grpSp":
			// Flatten in place: the children replace the group in z-order,
			// with frames transformed to slide coordinates.
			if sr.depth++; sr.depth > MaxGroupDepth {
				return fmt.Errorf("%w: groups are nested more than %d deep", ErrLimit, MaxGroupDepth)
			}
			outer := sr.xf
			sr.xf = outer.group(k)
			err := sr.walk(k)
			sr.xf = outer
			sr.depth--
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (sr *slideReader) readSp(sp *node) {
	ph := placeholderOf(sp)
	if ph == nil && !hasText(sp.child("txBody")) {
		sr.readOutline(sp, ShapeDecoration)
		return
	}
	kind, ok := shapeKind(sp, ph)
	if !ok {
		return
	}
	shape := Shape{
		Kind:        kind,
		Placeholder: placeholderInfo(ph),
		Paragraphs:  readParagraphs(sp.child("txBody"), sr.rels, sr.inh.chain(sp, ph)),
	}
	shape.Frame, shape.HasFrame = sr.frameOf(sp.child("spPr").child("xfrm"))
	sr.shapes = append(sr.shapes, shape)
}

// hasText reports whether a text body holds any text other than whitespace. A
// shape with an empty body (python-pptx and PowerPoint give every autoshape one)
// is as good as one with none.
func hasText(n *node) bool {
	if n == nil {
		return false
	}
	if n.local == "t" && strings.TrimSpace(n.text) != "" {
		return true
	}
	for _, k := range n.kids {
		if hasText(k) {
			return true
		}
	}
	return false
}

// readOutline reads a shape that has no text: its frame, preset geometry and,
// for a decoration, whether it has an explicit fill. A fill that only a
// p:style reference supplies is not seen.
func (sr *slideReader) readOutline(sp *node, kind ShapeKind) {
	spPr := sp.child("spPr")
	shape := Shape{Kind: kind, Geometry: spPr.child("prstGeom").attr("prst")}
	shape.Frame, shape.HasFrame = sr.frameOf(spPr.child("xfrm"))
	if kind == ShapeDecoration {
		for _, f := range []string{"solidFill", "gradFill", "pattFill", "blipFill"} {
			shape.Filled = shape.Filled || spPr.child(f) != nil
		}
	}
	sr.shapes = append(sr.shapes, shape)
}

// readPic reads a p:pic, which can itself be a placeholder.
func (sr *slideReader) readPic(pic *node) error {
	picture := &Picture{Alt: pic.child("nvPicPr").child("cNvPr").attr("descr")}
	// The picture is what a:blip itself embeds. An inserted SVG keeps the
	// SVG in an extension inside a:blip; what a:blip embeds is its PNG fallback.
	if r, ok := sr.rels[blipEmbed(pic.child("blipFill").child("blip"))]; ok && r.is("image") && !r.external {
		name, err := resolve(sr.part, r.target)
		if err != nil {
			return err
		}
		picture.Ref = ImageRef(name)
	}
	shape := Shape{Kind: ShapePicture, Placeholder: placeholderInfo(placeholderOf(pic)), Picture: picture}
	shape.Frame, shape.HasFrame = sr.frameOf(pic.child("spPr").child("xfrm"))
	sr.shapes = append(sr.shapes, shape)
	return nil
}

// blipEmbed is the relationship id of what a:blip shows: the image it embeds,
// or, for an icon PowerPoint stored as an SVG only, the SVG in its svgBlip
// extension (the blip then has no r:embed of its own).
func blipEmbed(blip *node) string {
	if id := blip.relAttr("embed"); id != "" {
		return id
	}
	for _, ext := range blip.child("extLst").children("ext") {
		if svg := ext.child("svgBlip"); svg != nil {
			return svg.relAttr("embed")
		}
	}
	return ""
}

// readGraphicFrame reads a p:graphicFrame: a table, or something (a chart,
// SmartArt, an OLE object) that is not modelled.
func (sr *slideReader) readGraphicFrame(gf *node) {
	data := gf.child("graphic").child("graphicData")
	if tbl := data.child("tbl"); tbl != nil {
		shape := Shape{Kind: ShapeTable, Placeholder: placeholderInfo(placeholderOf(gf)), Table: sr.readTable(tbl)}
		shape.Frame, shape.HasFrame = sr.frameOf(gf.child("xfrm"))
		sr.shapes = append(sr.shapes, shape)
		return
	}
	shape := Shape{Kind: ShapeSkipped, Placeholder: placeholderInfo(placeholderOf(gf)), SkipReason: skipReason(data.attr("uri"))}
	shape.Frame, shape.HasFrame = sr.frameOf(gf.child("xfrm"))
	sr.shapes = append(sr.shapes, shape)
}

// skipReason names what a graphic frame holds, from its graphicData uri.
func skipReason(uri string) string {
	switch {
	case strings.HasSuffix(uri, "/chart"):
		return "chart"
	case strings.HasSuffix(uri, "/diagram"):
		return "SmartArt"
	case strings.HasSuffix(uri, "/ole"):
		return "OLE object"
	}
	return "graphic frame"
}

func (sr *slideReader) readTable(tbl *node) *Table {
	t := &Table{}
	for _, tr := range tbl.children("tr") {
		var row []Cell
		for _, tc := range tr.children("tc") {
			if isTrue(tc.attr("hMerge")) || isTrue(tc.attr("vMerge")) {
				row = append(row, Cell{}) // merged into a neighbour: present, empty
				continue
			}
			row = append(row, Cell{Paragraphs: readParagraphs(tc.child("txBody"), sr.rels, sr.inh.chain(tc, nil))})
		}
		t.Rows = append(t.Rows, row)
	}
	return t
}

// frameOf converts an a:xfrm (offset and extent in EMU, in the space of the
// group being read) into slide-relative units. It reports false when there is
// no usable one.
func (sr *slideReader) frameOf(xfrm *node) (Frame, bool) {
	off, ext := xfrm.child("off"), xfrm.child("ext")
	if off == nil || ext == nil || sr.slideW == 0 || sr.slideH == 0 {
		return Frame{}, false
	}
	xf := sr.xf
	return Frame{
		X:      (xf.tx + xf.sx*emu(off.attr("x"))) / sr.slideW,
		Y:      (xf.ty + xf.sy*emu(off.attr("y"))) / sr.slideH,
		Width:  xf.sx * emu(ext.attr("cx")) / sr.slideW,
		Height: xf.sy * emu(ext.attr("cy")) / sr.slideH,
	}, true
}
