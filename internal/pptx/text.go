package pptx

import "strings"

// relMap maps relationship ids to relationships, for one part.
type relMap map[string]relationship

func newRelMap(rels []relationship) relMap {
	m := relMap{}
	for _, r := range rels {
		m[r.id] = r
	}
	return m
}

func readParagraphs(txBody *node, rels relMap) []Paragraph {
	var out []Paragraph
	for _, p := range txBody.children("p") {
		var para Paragraph
		for _, k := range p.kids {
			switch k.local {
			case "r":
				run := readRunProps(k.child("rPr"), rels)
				run.Text = k.child("t").content()
				para.Runs = append(para.Runs, run)
			case "fld":
				// A field is text, except the slide number and dates, whose
				// cached text is stale or meaningless.
				if typ := k.attr("type"); typ == "slidenum" || strings.HasPrefix(typ, "datetime") {
					continue
				}
				run := readRunProps(k.child("rPr"), rels)
				run.Text = k.child("t").content()
				para.Runs = append(para.Runs, run)
			case "br":
				para.Runs = append(para.Runs, Run{Break: true})
			}
		}
		out = append(out, para)
	}
	return out
}

func readRunProps(rPr *node, rels relMap) Run {
	strike := rPr.attr("strike")
	run := Run{
		Bold:   isTrue(rPr.attr("b")),
		Italic: isTrue(rPr.attr("i")),
		Strike: strike == "sngStrike" || strike == "dblStrike",
	}
	// Only a relationship to an external target is a URL; a link to another
	// slide has an internal target, and a PowerPoint action has no id.
	if r, ok := rels[rPr.child("hlinkClick").relAttr("id")]; ok && r.external {
		run.Link = r.target
	}
	return run
}

func isTrue(v string) bool { return v == "1" || v == "true" }
