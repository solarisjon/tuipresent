package pptx

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// node is one element of a parsed XML part. The tree is built from the token
// stream, so children keep document order, which typed encoding/xml structs
// lose (runs, breaks and fields inside a paragraph).
type node struct {
	space, local string
	attrs        []xml.Attr
	kids         []*node
	text         string // character data directly inside the element
}

// nsMC is the markup compatibility namespace, home of mc:AlternateContent.
const nsMC = "http://schemas.openxmlformats.org/markup-compatibility/2006"

// alternative returns the children of the branch of an mc:AlternateContent
// that is read: the first mc:Choice, else the mc:Fallback. (The tree is built
// from the inside out, so nested wrappers are already resolved.)
func (n *node) alternative() []*node {
	for _, k := range n.kids {
		if k.space == nsMC && k.local == "Choice" {
			return k.kids
		}
	}
	for _, k := range n.kids {
		if k.space == nsMC && k.local == "Fallback" {
			return k.kids
		}
	}
	return nil
}

// nsStrictPrefix starts every Strict OOXML namespace. Matching elements by
// their Transitional namespace would find nothing in such a file and make it
// look like an empty deck, so a Strict part is refused instead.
const nsStrictPrefix = "http://purl.oclc.org/ooxml/"

// parseXML builds the element tree of an XML part.
func parseXML(data []byte) (*node, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var root *node
	var stack []*node
	elements := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: not well-formed XML: %v", ErrBadPackage, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if elements++; elements > MaxXMLElements {
				return nil, fmt.Errorf("%w: an XML part has more than %d elements", ErrLimit, MaxXMLElements)
			}
			n := &node{space: t.Name.Space, local: t.Name.Local, attrs: t.Attr}
			if len(stack) == 0 {
				root = n
			} else {
				top := stack[len(stack)-1]
				top.kids = append(top.kids, n)
			}
			stack = append(stack, n)
		case xml.EndElement:
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if n.space == nsMC && n.local == "AlternateContent" && len(stack) > 0 {
				// Replace the wrapper by the content a consumer would use.
				parent := stack[len(stack)-1]
				parent.kids = append(parent.kids[:len(parent.kids)-1], n.alternative()...)
			}
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(t)
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("%w: not well-formed XML: no root element", ErrBadPackage)
	}
	if strings.HasPrefix(root.space, nsStrictPrefix) {
		return nil, ErrStrict
	}
	return root, nil
}

// child returns the first child element with the given local name, or nil.
func (n *node) child(local string) *node {
	if n == nil {
		return nil
	}
	for _, k := range n.kids {
		if k.local == local {
			return k
		}
	}
	return nil
}

// children returns the child elements with the given local name.
func (n *node) children(local string) []*node {
	if n == nil {
		return nil
	}
	var out []*node
	for _, k := range n.kids {
		if k.local == local {
			out = append(out, k)
		}
	}
	return out
}

// attr returns an unprefixed attribute, such as id or type.
func (n *node) attr(local string) string {
	if n == nil {
		return ""
	}
	for _, a := range n.attrs {
		if a.Name.Space == "" && a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// relAttr returns an attribute in the relationships namespace (r:id, r:embed).
func (n *node) relAttr(local string) string {
	if n == nil {
		return ""
	}
	for _, a := range n.attrs {
		if a.Name.Local == local && strings.HasSuffix(a.Name.Space, "/relationships") {
			return a.Value
		}
	}
	return ""
}

// content returns the character data of an element; it is empty for nil.
func (n *node) content() string {
	if n == nil {
		return ""
	}
	return n.text
}
