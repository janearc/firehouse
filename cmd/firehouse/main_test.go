// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/janearc/firehouse/works"
	"github.com/janearc/puzzlemouth/pzm"
)

const file = `house: janearc
name: quokka
tagline: [small and round]
tags: [go]
scene: scene.yaml
banner: doc/assets/banner.png
`

// scene is a slayer set with a camera firehouse can draw.
const scene = "scene: {cameras: {banner: {}}}\n"

// dot is a small clear PNG.
func dot() ([]byte, error) {
	var out bytes.Buffer
	err := png.Encode(&out, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	return out.Bytes(), err
}

// fake draws dots in place of slayer.
func fake(string) works.Hands {
	return works.Hands{
		Scene:  func(string, string) ([]byte, error) { return dot() },
		Raster: func([]byte) ([]byte, error) { return dot() },
		Slayer: func() string { return "none" },
	}
}

// repository makes one in dir that firehouse has not seen.
func repository(dir string) error {
	err := os.Mkdir(filepath.Join(dir, ".firehouse"), 0o755)
	for name, text := range map[string]string{"scene.yaml": scene,
		".firehouse/firehouse.yaml": file, "README.md": "# quokka\n\nhi\n"} {
		err = errors.Join(err, os.WriteFile(filepath.Join(dir, name),
			[]byte(text), 0o644))
	}
	return err
}

// ran runs one command line, and is its status and what it said.
func ran(open func(string) error, args ...string) (int, string) {
	var out bytes.Buffer
	in := pzm.NewInvocation(nil, &out, io.Discard).
		WithConfig(fstest.MapFS{})
	return tool(fake, open).Invoke(args, in), out.String()
}

// example runs a verb on a new repository and prints how it went.
func example(args ...string) {
	dir, err := os.MkdirTemp("", "firehouse-example-")
	if err == nil {
		err = repository(dir)
	}
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	code, _ := ran(func(string) error { return nil },
		append(args, "--dir", dir)...)
	fmt.Println(code)
}

// Example_build says what it would make, and makes nothing
//
//	tests: made
//	behaviour: says what it would make, and makes nothing
//	ft:id=firehouse.example_build
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestBuildThenCheck
//	added: 2026-12-23
func Example_build() {
	example("build", "--dry-run")
	// Output: 0
}

// Example_check fails on a repository that was never built
//
//	tests: checked
//	behaviour: fails on a repository that was never built
//	ft:id=firehouse.example_check
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func Example_check() {
	example("check")
	// Output: 1
}

// Example_preview reads the README and shows nothing
//
//	tests: previewed
//	behaviour: reads the README and shows nothing
//	ft:id=firehouse.example_preview
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestPreview
//	added: 2026-12-23
func Example_preview() {
	example("preview", "--dry-run")
	// Output: 0
}

// TestBuildThenCheck check fails before a build and passes after, and a dry run is not a build
//
//	tests: made
//	behaviour: check fails before a build and passes after, and a dry run is not a build
//	ft:id=firehouse.buildthencheck
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestNoRepository
//	added: 2026-12-23
func TestBuildThenCheck(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	if err := repository(dir); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		line string
		want int
	}{{"check", 1}, {"build --dry-run", 0}, {"check", 1}, {"build", 0},
		{"check", 0}, {"build", 0}} {
		args := append(strings.Fields(step.line), "--dir", dir)
		if got, said := ran(nil, args...); got != step.want {
			t.Fatalf("%s ended %d: %s", step.line, got, said)
		}
	}
}

// TestPreview a preview opens a page that holds the README, and says when it cannot be opened
//
//	tests: previewed
//	behaviour: a preview opens a page that holds the README, and says when it cannot be opened
//	ft:id=firehouse.preview
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestNoRepository
//	added: 2026-12-23
func TestPreview(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	if err := repository(dir); err != nil {
		t.Fatal(err)
	}
	var page []byte
	open := func(at string) (err error) {
		page, err = os.ReadFile(at)
		return err
	}
	if code, _ := ran(open, "preview", "--dir", dir); code != 0 ||
		!bytes.Contains(page, []byte("&lt;p&gt;hi&lt;/p&gt;")) {
		t.Errorf("ended %d with %s", code, page)
	}
	broken := func(string) error { return errors.New("no browser") }
	if code, _ := ran(broken, "preview", "--dir", dir); code == 0 {
		t.Error("said it opened a page that did not open")
	}
}

// TestNoRepository every verb fails where there is no repository
//
//	tests: looked
//	behaviour: every verb fails where there is no repository
//	ft:id=firehouse.norepository
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestNoRepository(t *testing.T) {
	for _, verb := range []string{"build", "check", "preview"} {
		for _, dir := range []string{t.TempDir(), "/nowhere"} {
			if code, _ := ran(nil, verb, "--dir", dir); code == 0 {
				t.Errorf("%s worked in %s", verb, dir)
			}
		}
	}
	if code, _ := ran(nil, "start", "--dir", "/nowhere"); code == 0 {
		t.Error("started nowhere")
	}
}

// TestThrough a program's file comes back, and its complaint does when it fails
//
//	tests: through
//	behaviour: a program's file comes back, and its complaint does when it fails
//	ft:id=firehouse.through
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestThroughFails
//	added: 2026-12-23
func TestThrough(t *testing.T) {
	got, err := through([]byte("words"), func(in, out string) []string {
		return []string{"cp", in, out}
	})
	if err != nil || string(got) != "words" {
		t.Errorf("%q %v", got, err)
	}
}

// TestThroughFails a program that fails or writes nothing is an error
//
//	tests: through
//	behaviour: a program that fails or writes nothing is an error
//	ft:id=firehouse.throughfails
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestThroughFails(t *testing.T) {
	for _, line := range [][]string{{"sh", "-c", "echo no gpu; exit 3"}, {"true"}} {
		_, err := through(nil, func(_, _ string) []string { return line })
		if err == nil {
			t.Errorf("%v was taken as drawn", line)
		}
		if line[0] == "sh" && !strings.Contains(err.Error(), "no gpu") {
			t.Errorf("lost the complaint: %v", err)
		}
	}
}
