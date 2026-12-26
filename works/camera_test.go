// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package works

import (
	"archive/zip"
	"bytes"
	"os"
	"strings"
	"testing"
)

// packed is a .yaz holding one file.
func packed(t *testing.T, name, text string) string {
	t.Helper()
	var out bytes.Buffer
	pack := zip.NewWriter(&out)
	file, err := pack.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	if err := pack.Close(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// TestSeen a scene with the camera is let through, and so is one whose cameras only slayer can know
//
//	tests: seen
//	behaviour: a scene with the camera is let through, and so is one whose cameras only slayer can know
//	ft:id=firehouse.seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestSeenRefuses
//	added: 2026-12-23
func TestSeen(t *testing.T) {
	for _, c := range []struct{ name, text string }{
		{"a.yaml", set},
		{"a.yaz", packed(t, "yaz.yaml", "cameras: {banner: {}}\n")},
		{"a.png", "a picture"},
		{"a.yaml", "$schema: https://github.com/janearc/slayer/schemas/" +
			"job-v1.json\nscene: {set: b.yaml}\n"},
		{"a.yaml", "other: 1\n"},
	} {
		if err := seen(c.name, "banner", []byte(c.text)); err != nil {
			t.Errorf("%s holding %q: %v", c.name, c.text, err)
		}
	}
}

// TestSeenRefuses a scene without the camera is refused by name with the cameras it has, and so is one that cannot be read
//
//	tests: seen
//	behaviour: a scene without the camera is refused by name with the cameras it has, and so is one that cannot be read
//	ft:id=firehouse.seenrefuses
//	ft:role=correctness
//	ft:inputs=inline;fixture:closing/the-bay.yaz
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestSeenRefuses(t *testing.T) {
	bay, err := os.ReadFile("../closing/the-bay.yaz")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, text, says string }{
		{"a.yaml", "scene: {cameras: {side: {}, far: {}}}\n",
			"no camera named banner, and it has far, side"},
		{"a.yaml", "scene: {name: a}\n", "it has none"},
		{"a.yaz", string(bay), "it has closing"},
		{"a.yaml", "scene: [\n", "cannot be read"},
		{"a.yaz", "not a zip", "cannot be read"},
		{"a.yaz", packed(t, "other.yaml", set), "cannot be read"},
	} {
		err := seen(c.name, "banner", []byte(c.text))
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s wanted %q, got %v", c.name, c.says, err)
		}
	}
}

// TestNoCameraIsNotDrawn a repository whose scene has no such camera is refused before slayer is asked
//
//	tests: works.Look
//	behaviour: a repository whose scene has no such camera is refused before slayer is asked
//	ft:id=firehouse.nocameraisnotdrawn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestNoCameraIsNotDrawn(t *testing.T) {
	root := made(t)
	put(t, root, ".firehouse/firehouse.yaml", file+"camera: side\n")
	if _, err := Look(root); err == nil ||
		!strings.Contains(err.Error(), "no camera named side") {
		t.Errorf("it says %v", err)
	}
}
