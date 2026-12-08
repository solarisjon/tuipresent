package pptx

import (
	"strconv"
	"strings"
)

// relMap maps relationship ids to relationships, for one part.
type relMap map[string]relationship

func newRelMap(rels []relationship) relMap {
	m := relMap{}
	for _, r := range rels {
		m[r.id] = r
	}
	return m
}

func readParagraphs(txBody *node, rels relMap, chain styleChain) []Paragraph {
	var out []Paragraph
	for _, p := range txBody.children("p") {
		var para Paragraph
		pPr := p.child("pPr")
		para.Level, _ = strconv.Atoi(pPr.attr("lvl"))
		para.Level = min(max(para.Level, 0), 8) // a:lvl1pPr ... a:lvl9pPr are all there is
		levelProps := chain.levelProps(para.Level)
		para.Bullet = resolveBullet(pPr, levelProps)
		inherited := inheritedSize(levelProps)
		var textSizes []float64 // size of each run that has visible text
		addRun := func(k *node) {
			run := readRunProps(k.child("rPr"), rels)
			run.Text = k.child("t").content()
			para.Runs = append(para.Runs, run)
			if strings.TrimSpace(run.Text) != "" {
				size := hundredths(k.child("rPr").attr("sz"))
				if size == 0 {
					size = inherited
				}
				textSizes = append(textSizes, size)
			}
		}
		for _, k := range p.kids {
			switch k.local {
			case "r":
				addRun(k)
			case "fld":
				// A field is text, except the slide number and dates, whose
				// cached text is stale or meaningless.
				if typ := k.attr("type"); typ == "slidenum" || strings.HasPrefix(typ, "datetime") {
					continue
				}
				addRun(k)
			case "br":
				para.Runs = append(para.Runs, Run{Break: true})
			}
		}
		para.Size = paragraphSize(textSizes, inherited)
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

// resolveBullet returns the first bullet set on the paragraph itself, else on
// the first level properties in the chain that set one, else no bullet.
func resolveBullet(pPr *node, inherited []*node) Bullet {
	for _, p := range append([]*node{pPr}, inherited...) {
		if b, ok := bulletIn(p); ok {
			return b
		}
	}
	return Bullet{}
}

// bulletIn returns the bullet a paragraph-properties element sets (buNone,
// buChar or buAutoNum), and whether it sets one at all.
func bulletIn(pPr *node) (Bullet, bool) {
	if pPr == nil {
		return Bullet{}, false
	}
	for _, k := range pPr.kids {
		switch k.local {
		case "buNone":
			return Bullet{}, true
		case "buChar":
			return Bullet{Kind: BulletChar}, true
		case "buAutoNum":
			start, err := strconv.Atoi(k.attr("startAt"))
			if err != nil {
				start = 1
			}
			return Bullet{Kind: BulletAutoNum, StartAt: start}, true
		}
	}
	return Bullet{}, false
}

// hundredths parses a font size attribute (sz, in hundredths of a point) into
// points; 0 means absent or invalid.
func hundredths(v string) float64 {
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0
	}
	return float64(n) / 100
}

// inheritedSize is the font size the first level properties that set one give.
func inheritedSize(levelProps []*node) float64 {
	for _, p := range levelProps {
		if sz := hundredths(p.child("defRPr").attr("sz")); sz != 0 {
			return sz
		}
	}
	return 0
}

// paragraphSize is the largest size among a paragraph's text runs, or 0 if any
// of them could not be resolved. A paragraph with no text has the inherited size.
func paragraphSize(textSizes []float64, inherited float64) float64 {
	if len(textSizes) == 0 {
		return inherited
	}
	largest := 0.0
	for _, s := range textSizes {
		if s == 0 {
			return 0
		}
		largest = max(largest, s)
	}
	return largest
}
