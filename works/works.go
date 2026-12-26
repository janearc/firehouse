// Package works builds and checks one repository's branding: its banner,
// its closing picture, the ends of its readme and the record of them.
package works

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/janearc/firehouse/brand"
	"github.com/janearc/firehouse/closing"
)

// readme is the file whose ends are written.
const readme = "README.md"

// Modes for what is written.
const (
	dirMode  = 0o755
	fileMode = 0o644
)

// Hands are the outside programs a build needs. Tests give their own.
type Hands struct {
	// Scene draws a camera of a scene file, as a PNG.
	Scene func(scene, camera string) ([]byte, error)
	// Raster turns lettering, an SVG, into a PNG of its own size.
	Raster func(svg []byte) ([]byte, error)
	// Slayer says which slayer Scene uses.
	Slayer func() string
}

// Plan is what a repository should hold, and what it does.
type Plan struct {
	root  *os.Root
	file  brand.File
	house brand.House
	was   brand.Drawn
	now   brand.Drawn
	words []byte            // the SVG lettering given by hand, or none
	want  map[string][]byte // files whose whole content is known
	stale []string
}

// Look reads a repository and says what is stale. It draws nothing.
func Look(root *os.Root) (*Plan, error) {
	raw, err := needed(root, brand.FilePath, "run firehouse start to "+
		"write one")
	if err != nil {
		return nil, err
	}
	file, err := brand.Read(raw)
	if err != nil {
		return nil, fmt.Errorf("%w\nmend that; firehouse guide says "+
			"what each key takes", err)
	}
	house, err := brand.HouseOf(file.House)
	if err != nil {
		return nil, err
	}
	p := &Plan{root: root, file: file, house: house}
	if err := errors.Join(p.ends(), p.drawn()); err != nil {
		return nil, err
	}
	return p, nil
}

// needed is a file that must be there. next is what to do if it is not.
func needed(root *os.Root, name, next string) ([]byte, error) {
	raw, err := root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("there is no %s here; %s", name, next)
	}
	return raw, err
}

// Stale is why each thing out of date is so, or nothing.
func (p *Plan) Stale() []string { return p.stale }

// ends finds whether the readme and the closing picture are current.
func (p *Plan) ends() error {
	picture, err := closing.Picture(p.file.House)
	if err != nil {
		return err
	}
	old, err := needed(p.root, readme, "write one whose first line is a "+
		"# title")
	if err != nil {
		return err
	}
	text, err := brand.Ends(string(old), p.file, p.house)
	if err != nil {
		return err
	}
	last := closing.Beside(p.file.Banner)
	p.want = map[string][]byte{last: picture, readme: []byte(text)}
	have, err := p.maybe(last)
	if err != nil {
		return err
	}
	if !bytes.Equal(have, picture) {
		p.stale = append(p.stale,
			"the closing picture is not the current one")
	}
	if text != string(old) {
		p.stale = append(p.stale,
			"the ends of the readme are not current")
	}
	return nil
}

// drawn finds whether the banner is the one its sources make.
func (p *Plan) drawn() error {
	scene, err := needed(p.root, p.file.Scene, "scene names it; draw it, "+
		"or begin from the small set in firehouse guide")
	if err != nil {
		return err
	}
	if err := seen(p.file.Scene, p.file.Camera, scene); err != nil {
		return err
	}
	words := brand.Letter(p.file, p.house, brand.Width, brand.Height)
	if p.file.Lettering != "" {
		words, err = needed(p.root, p.file.Lettering, "take lettering "+
			"out for the house's own")
		if err != nil {
			return err
		}
		p.words = words
	}
	banner, err := p.maybe(p.file.Banner)
	if err != nil {
		return err
	}
	p.now = brand.Drawn{Scene: brand.Sum(append(scene, p.file.Camera...)),
		Words: brand.Sum(words), Banner: brand.Sum(banner)}
	record, err := p.maybe(brand.DrawnPath)
	if err != nil {
		return err
	}
	if record == nil {
		p.stale = append(p.stale,
			"the banner was never built by firehouse")
		return nil
	}
	if p.was, err = brand.Unseal(record); err != nil {
		p.stale = append(p.stale, err.Error())
		return nil
	}
	p.stale = append(p.stale, brand.Stale(p.was, p.now)...)
	return nil
}

// maybe is a file, or nil when there is none.
func (p *Plan) maybe(name string) ([]byte, error) {
	raw, err := p.root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return raw, err
}

// Build makes what is stale and writes it. A scene drawn before, with
// nothing in it changed, comes from cache and is not drawn again.
func (p *Plan) Build(hands Hands, cache string) error {
	if p.was.Scene != p.now.Scene || p.was.Words != p.now.Words ||
		p.was.Banner != p.now.Banner {
		banner, err := p.banner(hands, cache)
		if err != nil {
			return err
		}
		p.now.Banner, p.now.Slayer = brand.Sum(banner), hands.Slayer()
		p.want[p.file.Banner] = banner
		p.want[brand.DrawnPath] = brand.Seal(p.now)
	}
	for name, raw := range p.want {
		if err := p.write(name, raw); err != nil {
			return err
		}
	}
	return nil
}

// write puts one file in place, unless it is there already.
func (p *Plan) write(name string, raw []byte) error {
	have, err := p.maybe(name)
	if err != nil || (have != nil && bytes.Equal(have, raw)) {
		return err
	}
	if err := p.root.MkdirAll(filepath.Dir(name), dirMode); err != nil {
		return err
	}
	return p.root.WriteFile(name, raw, fileMode)
}

// banner draws the scene, or takes it from cache, and lays the words on. A
// scene that is a PNG is already drawn, and is used as it is.
func (p *Plan) banner(hands Hands, cache string) ([]byte, error) {
	kept := filepath.Join(cache, p.now.Scene+".png")
	raw, err := os.ReadFile(kept)
	if path.Ext(p.file.Scene) == ".png" {
		raw, err = p.root.ReadFile(p.file.Scene)
	} else if errors.Is(err, fs.ErrNotExist) {
		scene := filepath.Join(p.root.Name(), p.file.Scene)
		if raw, err = hands.Scene(scene, p.file.Camera); err == nil {
			err = os.WriteFile(kept, raw, fileMode)
		}
	}
	if err != nil {
		return nil, err
	}
	scene, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("the scene: %w", err)
	}
	size := scene.Bounds().Size()
	words := p.words
	if words == nil {
		words = brand.Letter(p.file, p.house, size.X, size.Y)
	}
	if raw, err = hands.Raster(words); err != nil {
		return nil, err
	}
	letters, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("the lettering: %w", err)
	}
	return laid(scene, letters)
}

// laid is letters over a scene of the same size, as an opaque PNG.
func laid(scene, letters image.Image) ([]byte, error) {
	if scene.Bounds().Size() != letters.Bounds().Size() {
		return nil, fmt.Errorf(
			"the scene is %v and the lettering is %v",
			scene.Bounds().Size(), letters.Bounds().Size())
	}
	whole := image.NewRGBA(image.Rectangle{Max: scene.Bounds().Size()})
	draw.Draw(whole, whole.Bounds(), scene, scene.Bounds().Min, draw.Src)
	draw.Draw(whole, whole.Bounds(), letters, letters.Bounds().Min,
		draw.Over)
	var out bytes.Buffer
	err := png.Encode(&out, whole)
	return out.Bytes(), err
}
