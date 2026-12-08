package convert

import (
	"fmt"
	"strings"

	"github.com/solarisjon/tuipresent/internal/pptx"
)

// listWriter writes list items as markdown lists. A nested item is indented by
// the width of its parent's marker, and its level is at most one deeper than the
// item before it (CommonMark would read a bigger jump as code). Numbered items
// carry explicit numbers: they continue across nested items and restart when the
// item before them at their level was not numbered or had another startAt. A
// list of another kind at the top level starts a new block.
type listWriter struct {
	blocks []string // finished lists
	lines  []string // the list being written
	open   []listItem
}

// listItem is the item last written at a level: where its children go, and what
// number it had.
type listItem struct {
	indent, markerWidth int
	kind                pptx.BulletKind
	startAt, number     int
}

// item writes an item whose text is already escaped, at the given level.
func (w *listWriter) item(level int, b pptx.Bullet, text string) {
	level = min(level, len(w.open))
	if level == 0 && len(w.lines) > 0 && w.open[0].kind != b.Kind {
		w.endList()
	}
	var prev *listItem
	if level < len(w.open) {
		prev = &w.open[level]
	}
	w.open = w.open[:level]

	it := listItem{kind: b.Kind, startAt: b.StartAt}
	marker := "* "
	if b.Kind == pptx.BulletAutoNum {
		it.number = max(b.StartAt, 1)
		if prev != nil && prev.kind == pptx.BulletAutoNum && prev.startAt == b.StartAt {
			it.number = prev.number + 1
		}
		marker = fmt.Sprintf("%d. ", it.number)
	}
	if level > 0 {
		parent := w.open[level-1]
		it.indent = parent.indent + parent.markerWidth
	}
	it.markerWidth = len(marker)
	w.lines = append(w.lines, strings.Repeat(" ", it.indent)+marker+text)
	w.open = append(w.open, it)
}

func (w *listWriter) endList() {
	if len(w.lines) > 0 {
		w.blocks = append(w.blocks, strings.Join(w.lines, "\n"))
	}
	w.lines, w.open = nil, nil
}

// finish ends the list being written and returns every block written so far.
func (w *listWriter) finish() []string {
	w.endList()
	b := w.blocks
	w.blocks = nil
	return b
}
