package pptx

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

// pkg is an open .pptx zip package. Parts are looked up by exact name in a map
// built once; zip entry names are never used as file system paths.
type pkg struct {
	file   *os.File
	files  map[string]*zip.File
	budget *budget
}

// budget counts the bytes read from a package, against MaxTotalRead.
type budget struct{ used int64 }

// oleSignature starts every OLE compound file: a legacy .ppt, or an
// encrypted .pptx.
var oleSignature = []byte{0xD0, 0xCF, 0x11, 0xE0}

func openPackage(filename string, b *budget) (*pkg, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	k, err := newPackage(f)
	if k != nil {
		k.budget = b
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return k, nil
}

func newPackage(f *os.File) (*pkg, error) {
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	head := make([]byte, len(oleSignature))
	if _, err := io.ReadFull(f, head); err == nil && bytes.Equal(head, oleSignature) {
		return nil, ErrLegacyPPT
	}
	zr, err := zip.NewReader(f, st.Size())
	if errors.Is(err, zip.ErrFormat) {
		return nil, ErrNotZip
	}
	// ErrInsecurePath (only under GODEBUG=zipinsecurepath=0) comes with a
	// usable reader. Entry names are only map keys here, never paths.
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, err
	}
	if len(zr.File) > MaxEntries {
		return nil, fmt.Errorf("%w: the archive has %d entries, the limit is %d", ErrLimit, len(zr.File), MaxEntries)
	}
	k := &pkg{file: f, files: map[string]*zip.File{}}
	for _, zf := range zr.File {
		k.files[zf.Name] = zf
	}
	return k, nil
}

func (k *pkg) close() { k.file.Close() }

// part returns the bytes of an XML part.
func (k *pkg) part(name string) ([]byte, error) {
	return k.read(name, MaxXMLPartSize, "an XML part")
}

// read returns the bytes of the named part. The size the zip header declares
// is checked against limit and against what is left of the total budget before
// anything is decompressed; archive/zip then refuses to deliver more than it
// declared.
func (k *pkg) read(name string, limit int64, what string) ([]byte, error) {
	f, ok := k.files[name]
	if !ok {
		return nil, &missingPartError{name}
	}
	if f.UncompressedSize64 > uint64(limit) {
		return nil, fmt.Errorf("%w: %s declares %d bytes, the limit for %s is %d", ErrLimit, name, f.UncompressedSize64, what, limit)
	}
	if left := MaxTotalRead - k.budget.used; int64(f.UncompressedSize64) > left {
		return nil, fmt.Errorf("%w: reading %s (%d bytes) would pass the total of %d bytes", ErrLimit, name, f.UncompressedSize64, MaxTotalRead)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	k.budget.used += int64(len(data))
	return data, err
}

// xml returns the parsed XML of the named part.
func (k *pkg) xml(name string) (*node, error) {
	data, err := k.part(name)
	if err != nil {
		return nil, err
	}
	root, err := parseXML(data)
	if errors.Is(err, ErrBadPackage) {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return root, err
}

type missingPartError struct{ name string }

func (e *missingPartError) Error() string { return ErrBadPackage.Error() + ": missing part " + e.name }

func (e *missingPartError) Unwrap() error { return ErrBadPackage }

// relationship is one entry of a .rels part.
type relationship struct {
	id, typ, target string
	external        bool
}

// is reports whether the relationship type ends in "/"+suffix. Types are
// matched by suffix, not by full URI, so that transitional and other URI
// prefixes behave the same.
func (r relationship) is(suffix string) bool { return strings.HasSuffix(r.typ, "/"+suffix) }

// relsName returns the name of the relationships part of a part ("" is the
// package itself).
func relsName(part string) string {
	dir, base := path.Split(part)
	return dir + "_rels/" + base + ".rels"
}

// rels returns the relationships of a part. A part without a .rels entry has none.
func (k *pkg) rels(part string) ([]relationship, error) {
	root, err := k.xml(relsName(part))
	if err != nil {
		var missing *missingPartError
		if errors.As(err, &missing) {
			return nil, nil
		}
		return nil, err
	}
	var out []relationship
	for _, r := range root.children("Relationship") {
		out = append(out, relationship{
			id:       r.attr("Id"),
			typ:      r.attr("Type"),
			target:   r.attr("Target"),
			external: strings.EqualFold(r.attr("TargetMode"), "External"),
		})
	}
	return out, nil
}

// resolve turns a relationship target into a part name, relative to the part
// that owns the relationship. A target that climbs out of the package root is
// an error; the name it would produce is never looked up.
func resolve(owner, target string) (string, error) {
	t := strings.ReplaceAll(target, `\`, "/")
	if strings.HasPrefix(t, "/") {
		return strings.TrimPrefix(path.Clean(t), "/"), nil
	}
	name := path.Join(path.Dir(owner), t)
	if name == ".." || strings.HasPrefix(name, "../") {
		return "", fmt.Errorf("%w: relationship target %q of %s escapes the package", ErrBadPackage, target, owner)
	}
	return name, nil
}
