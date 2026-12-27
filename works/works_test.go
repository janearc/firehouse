// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package works

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"
)

const file = `house: janearc
name: quokka
tagline: [small and round]
tags: [go]
scene: scene.yaml
banner: doc/assets/banner.png
`

// set and moved are two slayer sets, each with a camera firehouse can draw.
const (
	set   = "scene: {cameras: {banner: {}}}\n"
	moved = "scene: {cameras: {banner: {wide: 40}}}\n"
)

// flat is a PNG of one colour.
func flat(t *testing.T, w, h int, c color.Color) []byte {
	t.Helper()
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		m.Set(i%w, i/w, c)
	}
	var out bytes.Buffer
	if err := png.Encode(&out, m); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// made is a repository that firehouse has never seen.
func made(t *testing.T) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	if err := root.Mkdir(".firehouse", 0o755); err != nil {
		t.Fatal(err)
	}
	put(t, root, ".firehouse/firehouse.yaml", file)
	put(t, root, "scene.yaml", set)
	put(t, root, "README.md", "# quokka\n\nIt smiles.\n")
	return root
}

// put writes one file.
func put(t *testing.T, root *os.Root, name, text string) {
	t.Helper()
	if err := root.WriteFile(name, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// hands draw flat pictures and count the scenes they drew.
func hands(t *testing.T, drew *int) Hands {
	return Hands{
		Scene: func(string, string) ([]byte, error) {
			*drew++
			return flat(t, 4, 2, color.White), nil
		},
		Raster: func([]byte) ([]byte, error) {
			return flat(t, 4, 2, color.RGBA{A: 128}), nil
		},
		Slayer: func() string { return "a slayer" },
	}
}

// look is what is stale, which must be readable.
func look(t *testing.T, root *os.Root) *Plan {
	t.Helper()
	p, err := Look(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestBuildThenClean a build leaves nothing stale, and lays the words over the scene
//
//	tests: works.Plan.Build
//	behaviour: a build leaves nothing stale, and lays the words over the scene
//	ft:id=firehouse.buildthenclean
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestEachChangeIsStale
//	added: 2026-12-23
func TestBuildThenClean(t *testing.T) {
	root, cache, drew := made(t), t.TempDir(), 0
	p := look(t, root)
	if len(p.Stale()) != 3 {
		t.Fatalf("a new repository is stale in %v", p.Stale())
	}
	if err := p.Build(hands(t, &drew), cache); err != nil {
		t.Fatal(err)
	}
	if stale := look(t, root).Stale(); len(stale) != 0 {
		t.Fatalf("still stale: %v", stale)
	}
	raw, err := root.ReadFile("doc/assets/banner.png")
	if err != nil {
		t.Fatal(err)
	}
	banner, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if r, _, _, a := banner.At(1, 1).RGBA(); r>>8 != 127 || a != 0xffff {
		t.Errorf("half black over white came to %d, alpha %d", r>>8, a)
	}
}

// TestEachChangeIsStale a change to any part is found and named
//
//	tests: works.Look
//	behaviour: a change to any part is found and named
//	ft:id=firehouse.eachchangeisstale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestEachChangeIsStale(t *testing.T) {
	for _, c := range []struct{ name, text, says string }{
		{"scene.yaml", moved, "scene"},
		{".firehouse/firehouse.yaml",
			strings.Replace(file, "round", "kind", 1), "words"},
		{"doc/assets/banner.png", "by hand", "banner"},
		{"doc/assets/closing.png", "an old one", "closing picture"},
		{"README.md", "# quokka\n\nIt smiles.\n", "readme"},
		{".firehouse/drawn.yaml", "scene: x\n", "seal"},
	} {
		root, drew := made(t), 0
		if err := look(t, root).Build(hands(t, &drew), t.TempDir()); err != nil {
			t.Fatal(err)
		}
		put(t, root, c.name, c.text)
		if got := strings.Join(look(t, root).Stale(), "; "); !strings.Contains(got, c.says) {
			t.Errorf("%s changed, and stale is %q", c.name, got)
		}
	}
}

// TestNewWordsKeepTheScene new words make a new banner without drawing the scene again, and a new scene is drawn
//
//	tests: works.Plan.Build
//	behaviour: new words make a new banner without drawing the scene again, and a new scene is drawn
//	ft:id=firehouse.newwordskeepthescene
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestEachChangeIsStale
//	added: 2026-12-23
func TestNewWordsKeepTheScene(t *testing.T) {
	root, cache, drew := made(t), t.TempDir(), 0
	for i, step := range []struct {
		name, text string
		want       int
	}{
		{"scene.yaml", set, 1},
		{".firehouse/firehouse.yaml", strings.Replace(file, "round", "kind", 1), 1},
		{"scene.yaml", moved, 2},
	} {
		put(t, root, step.name, step.text)
		if err := look(t, root).Build(hands(t, &drew), cache); err != nil {
			t.Fatal(err)
		}
		if drew != step.want {
			t.Errorf("after step %d, %d scenes drawn", i, drew)
		}
	}
}

// TestABadHandWritesNothing a drawing that fails or does not fit leaves the repository as it was
//
//	tests: works.Plan.Build
//	behaviour: a drawing that fails or does not fit leaves the repository as it was
//	ft:id=firehouse.abadhandwritesnothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestABadHandWritesNothing(t *testing.T) {
	broken := errors.New("no gpu")
	drew := 0
	for name, bad := range map[string]func(*Hands){
		"no scene": func(h *Hands) {
			h.Scene = func(string, string) ([]byte, error) { return nil, broken }
		},
		"not a picture": func(h *Hands) {
			h.Raster = func([]byte) ([]byte, error) { return []byte("x"), nil }
		},
		"wrong size": func(h *Hands) {
			h.Raster = func([]byte) ([]byte, error) { return flat(t, 3, 2, color.Black), nil }
		},
	} {
		root, h := made(t), hands(t, &drew)
		bad(&h)
		if err := look(t, root).Build(h, t.TempDir()); err == nil {
			t.Errorf("%s: built", name)
		}
		if _, err := root.Stat("doc"); err == nil {
			t.Errorf("%s: something was written", name)
		}
	}
}

// TestLookRefuses a file that is missing or wrong is refused in a line that says what to do, and so is a house with no picture
//
//	tests: works.Look
//	behaviour: a file that is missing or wrong is refused in a line that says what to do, and so is a house with no picture
//	ft:id=firehouse.lookrefuses
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestLookRefuses(t *testing.T) {
	for gone, says := range map[string]string{
		".firehouse/firehouse.yaml": "run firehouse start",
		"scene.yaml":                "firehouse guide",
		"README.md":                 "# title",
	} {
		root := made(t)
		if err := root.Remove(gone); err != nil {
			t.Fatal(err)
		}
		if _, err := Look(root); err == nil || strings.Contains(err.Error(), "\n") ||
			!strings.Contains(err.Error(), "there is no "+gone) || !strings.Contains(err.Error(), says) {
			t.Errorf("with no %s it says %v", gone, err)
		}
	}
	root := made(t)
	put(t, root, ".firehouse/firehouse.yaml", file+"lettering: none.svg\n")
	if _, err := Look(root); err == nil || !strings.Contains(err.Error(), "there is no none.svg") {
		t.Errorf("with no lettering it says %v", err)
	}
	put(t, root, ".firehouse/firehouse.yaml", strings.Replace(file, "name:", "nmae:", 1))
	if _, err := Look(root); err == nil || !strings.Contains(err.Error(), "firehouse guide says") {
		t.Errorf("of a wrong key it says %v", err)
	}
	for _, house := range []string{"slayer-engine", "the-vorrh"} {
		put(t, root, ".firehouse/firehouse.yaml", strings.Replace(file, "janearc", house, 1))
		if _, err := Look(root); err != nil {
			t.Errorf("%s is refused: %v", house, err)
		}
	}
}

// TestAFinishedPictureIsNotDrawn a scene that is a PNG is laid under the words as it is, and slayer is never asked
//
//	tests: works.Plan.Build
//	behaviour: a scene that is a PNG is laid under the words as it is, and slayer is never asked
//	ft:id=firehouse.afinishedpictureisnotdrawn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestABadPictureWritesNothing
//	added: 2026-12-23
func TestAFinishedPictureIsNotDrawn(t *testing.T) {
	root, drew := made(t), 0
	put(t, root, ".firehouse/firehouse.yaml",
		strings.Replace(file, "scene.yaml", "scene.png", 1))
	red := color.RGBA{R: 200, A: 255}
	put(t, root, "scene.png", string(flat(t, 4, 2, red)))
	h := hands(t, &drew)
	h.Raster = func([]byte) ([]byte, error) {
		return flat(t, 4, 2, color.Transparent), nil
	}
	if err := look(t, root).Build(h, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	raw, err := root.ReadFile("doc/assets/banner.png")
	if err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if r, g, _, _ := got.At(1, 1).RGBA(); drew != 0 || r>>8 != 200 || g != 0 {
		t.Errorf("%d scenes drawn, and red is %d", drew, r>>8)
	}
	if stale := look(t, root).Stale(); len(stale) > 0 {
		t.Errorf("stale after a build: %v", stale)
	}
}

// TestABadPictureWritesNothing a scene named .png that is no picture is refused, and no banner is written
//
//	tests: works.Plan.Build
//	behaviour: a scene named .png that is no picture is refused, and no banner is written
//	ft:id=firehouse.abadpicturewritesnothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestABadPictureWritesNothing(t *testing.T) {
	root, drew := made(t), 0
	put(t, root, ".firehouse/firehouse.yaml",
		strings.Replace(file, "scene.yaml", "scene.png", 1))
	put(t, root, "scene.png", "not a picture")
	if err := look(t, root).Build(hands(t, &drew), t.TempDir()); err == nil {
		t.Error("built")
	}
	if _, err := root.Stat("doc/assets/banner.png"); err == nil {
		t.Error("a banner was written")
	}
}
