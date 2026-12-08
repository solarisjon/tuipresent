package pptx

import (
	"archive/zip"
	"io"
	"path"
	"strings"
)

// pkg is an open .pptx zip package. Parts are looked up by exact name in a map
// built once; zip entry names are never used as file system paths.
type pkg struct {
	zr    *zip.ReadCloser
	files map[string]*zip.File
}

func openPackage(filename string) (*pkg, error) {
	zr, err := zip.OpenReader(filename)
	if err != nil {
		return nil, err
	}
	k := &pkg{zr: zr, files: map[string]*zip.File{}}
	for _, f := range zr.File {
		k.files[f.Name] = f
	}
	return k, nil
}

func (k *pkg) close() { k.zr.Close() }

// part returns the bytes of the named part.
func (k *pkg) part(name string) ([]byte, error) {
	f, ok := k.files[name]
	if !ok {
		return nil, &missingPartError{name}
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// xml returns the parsed XML of the named part.
func (k *pkg) xml(name string) (*node, error) {
	data, err := k.part(name)
	if err != nil {
		return nil, err
	}
	return parseXML(data)
}

type missingPartError struct{ name string }

func (e *missingPartError) Error() string { return "missing part " + e.name }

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
		if _, ok := err.(*missingPartError); ok {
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
// that owns the relationship.
func resolve(owner, target string) string {
	if strings.HasPrefix(target, "/") {
		return strings.TrimPrefix(path.Clean(target), "/")
	}
	return path.Join(path.Dir(owner), target)
}
