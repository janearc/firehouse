package works

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"

	"github.com/janearc/firehouse/brand"
	"github.com/janearc/firehouse/guide"
)

// Where a repository keeps its assets: beside its docs, whichever of the
// two names it gives them.
const (
	docs = "docs"
	doc  = "doc"
)

// errStarted is a repository that has said what is its own.
var errStarted = errors.New(brand.FilePath + " is here already, and is " +
	"left alone; change it, then run firehouse build")

// Start writes the two files a first build needs, and is their names. A
// scene that is there already is kept. With dry it only says the names.
func Start(root *os.Root, name string, dry bool) ([]string, error) {
	there, err := has(root, brand.FilePath)
	if err != nil {
		return nil, err
	}
	if there {
		return nil, errStarted
	}
	assets := path.Join(doc, "assets")
	if there, err = has(root, docs); err != nil {
		return nil, err
	} else if there {
		assets = path.Join(docs, "assets")
	}
	file, err := guide.File(name, assets)
	if err != nil {
		return nil, err
	}
	var wrote []string
	for _, each := range []struct {
		name string
		raw  []byte
	}{{guide.ScenePath(assets), guide.Scene()}, {brand.FilePath, file}} {
		if there, err = has(root, each.name); err != nil {
			return wrote, err
		}
		if there {
			continue
		}
		if !dry {
			err = create(root, each.name, each.raw)
		}
		if err != nil {
			return wrote, err
		}
		wrote = append(wrote, each.name)
	}
	return wrote, nil
}

// has is whether a name is there.
func has(root *os.Root, name string) (bool, error) {
	_, err := root.Stat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// create writes a file that is not there. It cannot write over one.
func create(root *os.Root, name string, raw []byte) error {
	if err := root.MkdirAll(path.Dir(name), dirMode); err != nil {
		return err
	}
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		fileMode)
	if err != nil {
		return err
	}
	_, err = file.Write(raw)
	if err = errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
