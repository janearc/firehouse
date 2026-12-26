// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package works

import (
	"os"
	"path"
	"slices"
	"testing"

	"github.com/janearc/firehouse/guide"
)

// bare is a repository with a readme and these folders, and nothing else.
func bare(t *testing.T, folders ...string) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	for _, folder := range folders {
		if err := root.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	put(t, root, "README.md", "# quokka\n\nIt smiles.\n")
	return root
}

// TestStartThenBuild a started repository builds as it stands, with every picture beside the scene
//
//	tests: works.Start
//	behaviour: a started repository builds as it stands, with every picture beside the scene
//	ft:id=firehouse.startthenbuild
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestStartOverwritesNothing
//	added: 2026-12-23
func TestStartThenBuild(t *testing.T) {
	for _, c := range []struct {
		folders []string
		assets  string
	}{{nil, "doc/assets"}, {[]string{"doc"}, "doc/assets"},
		{[]string{"docs"}, "docs/assets"}} {
		root, drew := bare(t, c.folders...), 0
		wrote, err := Start(root, "quokka", false)
		if want := []string{c.assets + "/banner.yaml", ".firehouse/firehouse.yaml"}; err != nil || !slices.Equal(wrote, want) {
			t.Fatalf("wrote %v, not %v: %v", wrote, want, err)
		}
		if err := look(t, root).Build(hands(t, &drew), t.TempDir()); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"banner.png", "closing.png"} {
			if _, err := root.Stat(path.Join(c.assets, name)); err != nil {
				t.Error(err)
			}
		}
		if stale := look(t, root).Stale(); drew != 1 || len(stale) != 0 {
			t.Errorf("%d drawn, and still stale: %v", drew, stale)
		}
	}
}

// TestStartOverwritesNothing a file that is there is kept, a second start is refused, and a dry one writes nothing
//
//	tests: works.Start
//	behaviour: a file that is there is kept, a second start is refused, and a dry one writes nothing
//	ft:id=firehouse.startoverwritesnothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestStartOverwritesNothing(t *testing.T) {
	root := bare(t, "doc/assets")
	if wrote, err := Start(root, "quokka", true); err != nil || len(wrote) != 2 {
		t.Fatalf("a dry start would write %v: %v", wrote, err)
	}
	if _, err := root.Stat(".firehouse"); err == nil {
		t.Error("a dry start wrote")
	}
	put(t, root, "doc/assets/banner.yaml", set)
	if wrote, err := Start(root, "quokka", false); err != nil || len(wrote) != 1 {
		t.Fatalf("beside a scene it wrote %v: %v", wrote, err)
	}
	if wrote, err := Start(root, "wombat", false); err == nil {
		t.Errorf("started twice, and wrote %v", wrote)
	}
	if err := create(root, "doc/assets/banner.yaml", guide.Scene()); err == nil {
		t.Error("wrote over a file")
	}
	got, err := root.ReadFile("doc/assets/banner.yaml")
	if err != nil || string(got) != set {
		t.Errorf("the scene became %q: %v", got, err)
	}
}

// TestStartFails a folder it cannot write in is an error, and not a start
//
//	tests: works.Start
//	behaviour: a folder it cannot write in is an error, and not a start
//	ft:id=firehouse.startfails
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestStartFails(t *testing.T) {
	for _, blocked := range []string{"doc", "docs", ".firehouse"} {
		root := bare(t)
		put(t, root, blocked, "a file where a folder goes")
		if wrote, err := Start(root, "quokka", false); err == nil {
			t.Errorf("with %s in the way it wrote %v", blocked, wrote)
		}
	}
}
