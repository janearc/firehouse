package brand

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/janearc/firehouse/closing"
	"github.com/janearc/puzzlemouth/yamlfile"
)

// maxTagline is how many lines the lettering has room for.
const maxTagline = 2

// Camera is the view drawn when a file names none.
const Camera = "banner"

// The three accounts there are, each with what its closing picture says. The
// words are given as the picture's and not written under it.
var houses = []House{
	painted("janearc", "small. practical. miracles."),
	painted("slayer-engine", "a renderer for your universe."),
	painted("the-vorrh", "thinking. working. dreaming."),
}

// painted is a house in the colours they share.
func painted(name, says string) House {
	return House{Name: name, SignOff: says,
		Panel: "#1b1236", Title: "#f8cdfc", Tagline: "#dcd6e6",
		Tags: "#5fe3f7"}
}

// HouseOf is the house a file names.
func HouseOf(name string) (House, error) {
	at := slices.IndexFunc(houses, func(h House) bool {
		return h.Name == name
	})
	if at < 0 {
		return House{}, fmt.Errorf("house: %q is not janearc, "+
			"slayer-engine or the-vorrh", name)
	}
	return houses[at], nil
}

// Read is a firehouse.yaml, or every reason it cannot be used.
func Read(raw []byte) (File, error) {
	file := File{Camera: Camera}
	if err := yamlfile.Read(FilePath, raw, &file); err != nil {
		return File{}, err
	}
	if err := file.wrong(); err != nil {
		return File{}, fmt.Errorf("%s: %w", FilePath, err)
	}
	return file, nil
}

// wrong is everything that keeps a file from being used.
func (file File) wrong() error {
	_, house := HouseOf(file.House)
	errs := []error{house,
		inside("scene", file.Scene, ".yaml", ".yaz", ".png"),
		inside("banner", file.Banner, ".png")}
	if strings.TrimSpace(file.Name) == "" {
		errs = append(errs, errors.New("name: is empty"))
	}
	if n := len(file.Tagline); n == 0 || n > maxTagline {
		errs = append(errs, fmt.Errorf(
			"tagline: has %d lines, and takes one or %d", n,
			maxTagline))
	}
	if file.Lettering != "" {
		errs = append(errs, inside("lettering", file.Lettering, ".svg"))
	}
	if file.Banner == closing.Beside(file.Banner) {
		errs = append(errs, fmt.Errorf(
			"banner: %q is where the closing picture goes",
			file.Banner))
	}
	return errors.Join(errs...)
}

// inside refuses a path that leaves the repository or is not one of kinds.
func inside(field, name string, kinds ...string) error {
	if name == "" || path.IsAbs(name) || path.Clean(name) != name ||
		name == ".." || strings.HasPrefix(name, "../") {
		return fmt.Errorf("%s: %q is not a plain path inside the "+
			"repository", field, name)
	}
	if !slices.Contains(kinds, path.Ext(name)) {
		return fmt.Errorf("%s: %q does not end in %s", field, name,
			strings.Join(kinds, " or "))
	}
	return nil
}

// Stale is what in now differs from was, in words, or nothing.
func Stale(was, now Drawn) []string {
	var stale []string
	for _, part := range []struct{ was, now, says string }{
		{was.Scene, now.Scene, "the scene changed"},
		{was.Words, now.Words, "the words or the house changed"},
		{was.Banner, now.Banner, "the banner is not the one drawn"},
	} {
		if part.was != part.now {
			stale = append(stale, part.says)
		}
	}
	return stale
}
