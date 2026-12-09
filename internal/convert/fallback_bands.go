package convert

import "sort"

// extent is how far down the slide, and how far left, a thing starts and ends:
// all reading order by bands needs to know.
type extent struct{ top, bottom, left float64 }

// bandOrder returns the indexes of ext in reading order. The things are sorted by
// top. One starts a new band when its top is at or below the bottom of the
// current band, which is the largest bottom so far; else it joins the band. A
// band is read left to right. So a number badge that sits a
// little lower than the heading beside it is read first when it is left of it.
func bandOrder(ext []extent) []int {
	idx := make([]int, len(ext))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return ext[idx[a]].top < ext[idx[b]].top })
	var out []int
	for start := 0; start < len(idx); {
		end, bottom := start+1, ext[idx[start]].bottom
		for end < len(idx) && ext[idx[end]].top < bottom {
			bottom = max(bottom, ext[idx[end]].bottom)
			end++
		}
		band := idx[start:end] // already in order of top, which a stable sort keeps among equal left edges
		sort.SliceStable(band, func(a, b int) bool { return ext[band[a]].left < ext[band[b]].left })
		out = append(out, band...)
		start = end
	}
	return out
}

// inBands puts items in reading order by the bands of their text boxes. The items
// of a box stay together, in order.
func inBands(items []*placed) []*placed {
	var boxes []*textBox
	byBox := map[*textBox][]*placed{}
	for _, p := range items {
		if _, seen := byBox[p.box]; !seen {
			boxes = append(boxes, p.box)
		}
		byBox[p.box] = append(byBox[p.box], p)
	}
	ext := make([]extent, len(boxes))
	for i, b := range boxes {
		ext[i] = extent{top: b.top, bottom: b.top + b.height, left: b.left}
	}
	var out []*placed
	for _, i := range bandOrder(ext) {
		out = append(out, byBox[boxes[i]]...)
	}
	return out
}
