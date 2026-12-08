package pptx

import "errors"

// Errors Open returns, wrapped with detail where useful. Test for them with errors.Is.
var (
	// ErrNotZip means the file is not a zip archive, so it cannot be a .pptx.
	ErrNotZip = errors.New("not a .pptx file: it is not a zip archive")

	// ErrLegacyPPT means the file is an OLE compound file: a legacy .ppt, or
	// a password-protected .pptx (which Office stores in the same container).
	ErrLegacyPPT = errors.New("legacy .ppt and password-protected files are not supported; save as a regular .pptx")

	// ErrStrict means the file uses Strict OOXML namespaces, which are not read.
	ErrStrict = errors.New("Strict OOXML is not supported; save as a regular .pptx")

	// ErrBadPackage means the package is malformed or unsafe: a relationship
	// that points outside the package, a part that is missing, or a part that
	// is not well-formed XML.
	ErrBadPackage = errors.New("malformed .pptx package")

	// ErrLimit means the package exceeds one of the safety limits (see
	// MaxEntries, MaxXMLPartSize, MaxXMLElements, MaxGroupDepth, MaxImageSize and MaxTotalRead).
	ErrLimit = errors.New("the .pptx exceeds a safety limit")
)
