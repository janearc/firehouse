// Package closing holds the picture every readme ends on.
package closing

import (
	"bytes"
	_ "embed" // the pictures
	"errors"
	"fmt"
	"path"
)

//go:embed janearc.png
var janearc []byte

//go:embed slayer-engine.png
var slayerEngine []byte

//go:embed the-vorrh.png
var theVorrh []byte

// pictures is each house's, by its name.
var pictures = map[string][]byte{
	"janearc":       janearc,
	"slayer-engine": slayerEngine,
	"the-vorrh":     theVorrh,
}

// file is what a repository's copy is called.
const file = "closing.png"

// ErrNoPicture is a house that has no picture.
var ErrNoPicture = errors.New("this house has no closing picture")

// Beside is where a repository keeps its copy: with its banner.
func Beside(banner string) string {
	return path.Join(path.Dir(banner), file)
}

// Picture is the current picture of a house, as a PNG.
func Picture(house string) ([]byte, error) {
	picture, made := pictures[house]
	if !made {
		return nil, fmt.Errorf("%s: %w", house, ErrNoPicture)
	}
	return bytes.Clone(picture), nil
}
