package pptx

// Safety limits. A file that exceeds one fails Open (or Image) with an error
// wrapping ErrLimit. They are variables so that tests can lower them; nothing
// else should change them.
var (
	// MaxEntries is the most zip entries a package may have.
	MaxEntries = 20000
	// MaxXMLPartSize is the most bytes an XML part (a slide, a layout, a
	// relationships part) may declare. It is checked against the size the zip
	// header declares, before anything is decompressed.
	MaxXMLPartSize int64 = 32 << 20
	// MaxImageSize is the most bytes one image part may declare.
	MaxImageSize int64 = 64 << 20
	// MaxTotalRead is the most bytes, over all parts and all images read from
	// one Presentation (Open and every Image call together).
	MaxTotalRead int64 = 512 << 20
	// MaxXMLElements is the most elements one XML part may contain. It bounds
	// the memory a part can cost once parsed: 32 MiB of "<a/>" is the size
	// limit's worst case, millions of tree nodes.
	MaxXMLElements = 2000000
	// MaxGroupDepth is the deepest nesting of groups (p:grpSp inside p:grpSp)
	// a slide may have. Reading groups recurses once per level.
	MaxGroupDepth = 64
)
