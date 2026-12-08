package pptx

import "strconv"

// reader is the state of one Open: the package plus the parsed parts shared by
// many slides (layouts, masters).
type reader struct {
	k        *pkg
	parsed   map[string]*node
	defaults *node // p:defaultTextStyle of the presentation, or nil

	slideW, slideH float64 // slide size in EMU
}

// xml returns a parsed part, parsing each part once. It is for the parts many
// slides share (layouts and masters); slides and notes are read once and not
// kept.
func (r *reader) xml(name string) (*node, error) {
	if n, ok := r.parsed[name]; ok {
		return n, nil
	}
	n, err := r.k.xml(name)
	if err != nil {
		return nil, err
	}
	r.parsed[name] = n
	return n, nil
}

// related returns the parsed part that rels (the relationships of the part
// named owner) point to with a relationship type ending in "/"+suffix. It
// returns nil if there is none.
func (r *reader) related(owner string, rels []relationship, suffix string) (*node, string, error) {
	for _, rel := range rels {
		if rel.is(suffix) && !rel.external {
			name, err := resolve(owner, rel.target)
			if err != nil {
				return nil, "", err
			}
			n, err := r.xml(name)
			return n, name, err
		}
	}
	return nil, "", nil
}

// inheritance is where a slide's text properties come from, apart from the
// slide itself: its layout, that layout's master, and the presentation's
// default text style.
type inheritance struct {
	layout, master, defaults *node
}

func (r *reader) inheritanceOf(slidePart string, slideRels []relationship) (*inheritance, error) {
	layout, layoutPart, err := r.related(slidePart, slideRels, "slideLayout")
	if err != nil {
		return nil, err
	}
	inh := &inheritance{layout: layout, defaults: r.defaults}
	if layout != nil {
		layoutRels, err := r.k.rels(layoutPart)
		if err != nil {
			return nil, err
		}
		if inh.master, _, err = r.related(layoutPart, layoutRels, "slideMaster"); err != nil {
			return nil, err
		}
	}
	return inh, nil
}

// styleChain is the list of elements that can carry list-level properties
// (a:lvl1pPr ... a:lvl9pPr) for a shape's text, highest priority first.
type styleChain []*node

// chain returns the style chain of a shape: its own list style, then, for a
// placeholder, the matching layout placeholder, the matching master
// placeholder and the master's text style for that kind of placeholder, and
// last the presentation's default text style. A shape that is not a
// placeholder inherits from the default text style only.
func (i *inheritance) chain(sp *node, ph *node) styleChain {
	c := styleChain{sp.child("txBody").child("lstStyle")}
	if ph != nil && i != nil {
		if lp := matchLayoutPlaceholder(i.layout, ph); lp != nil {
			c = append(c, lp.child("txBody").child("lstStyle"))
		}
		class := masterClass(ph.attr("type"))
		if mp := matchMasterPlaceholder(i.master, class); mp != nil {
			c = append(c, mp.child("txBody").child("lstStyle"))
		}
		if name := masterStyleName(class); name != "" {
			c = append(c, i.master.child("txStyles").child(name))
		}
	}
	if i != nil {
		c = append(c, i.defaults)
	}
	return c
}

// levelProps returns, in priority order, the a:lvlNpPr elements of the chain
// for a paragraph level (0-based).
func (c styleChain) levelProps(level int) []*node {
	name := "lvl" + strconv.Itoa(level+1) + "pPr"
	var out []*node
	for _, n := range c {
		if p := n.child(name); p != nil {
			out = append(out, p)
		}
	}
	return out
}

func spTreeShapes(root *node) []*node {
	return root.child("cSld").child("spTree").children("sp")
}

// placeholderOf returns the p:ph element of a shape, or nil. Shapes keep it in
// different wrappers: nvSpPr for p:sp, nvPicPr for p:pic, nvGraphicFramePr.
func placeholderOf(shape *node) *node {
	for _, wrapper := range []string{"nvSpPr", "nvPicPr", "nvGraphicFramePr"} {
		if nv := shape.child(wrapper); nv != nil {
			return nv.child("nvPr").child("ph")
		}
	}
	return nil
}

// matchLayoutPlaceholder finds the layout placeholder a slide placeholder
// inherits from: the one with the same idx if the slide placeholder has one,
// else (or if none has) the one of the same type.
func matchLayoutPlaceholder(layout, ph *node) *node {
	if idx := ph.attr("idx"); idx != "" {
		for _, sp := range spTreeShapes(layout) {
			if placeholderOf(sp).attr("idx") == idx {
				return sp
			}
		}
	}
	for _, sp := range spTreeShapes(layout) {
		if lp := placeholderOf(sp); lp != nil && phType(lp) == phType(ph) {
			return sp
		}
	}
	return nil
}

// phType is a placeholder's type, with the default ("obj") filled in.
func phType(ph *node) string {
	if t := ph.attr("type"); t != "" {
		return t
	}
	return "obj"
}

// masterClass groups placeholder types the way the master does: titles, body
// text (which includes subtitles and generic content), and everything else
// (date, footer, slide number), which keeps its own type.
func masterClass(typ string) string {
	switch typ {
	case "title", "ctrTitle":
		return "title"
	case "", "obj", "body", "subTitle":
		return "body"
	}
	return typ
}

func matchMasterPlaceholder(master *node, class string) *node {
	for _, sp := range spTreeShapes(master) {
		if mp := placeholderOf(sp); mp != nil && masterClass(mp.attr("type")) == class {
			return sp
		}
	}
	return nil
}

// masterStyleName is the element of p:txStyles that styles a class of
// placeholder; date, footer and slide number placeholders have none here.
func masterStyleName(class string) string {
	switch class {
	case "title":
		return "titleStyle"
	case "body":
		return "bodyStyle"
	}
	return ""
}
