// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/janearc/firehouse/preview"
)

// TestSiteOf a folder's name and owner say which of github's pages it is
//
//	tests: siteOf
//	behaviour: a folder's name and owner say which of github's pages it is
//	ft:id=firehouse.siteof
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestSiteOfRefuses
//	added: 2026-12-23
func TestSiteOf(t *testing.T) {
	for _, c := range []struct {
		name, readme string
		kind         preview.Kind
	}{
		{".github", "profile/README.md", preview.Org},
		{"slayer-engine", "README.md", preview.User},
		{"quokka", "README.md", preview.Repo},
	} {
		dir := filepath.Join(t.TempDir(), c.name)
		at := filepath.Join(dir, c.readme)
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte("hi"), 0o644); err != nil {
			t.Fatal(err)
		}
		site, err := siteOf(dir, "slayer-engine")
		if err != nil || site.Kind != c.kind || string(site.Readme) != "hi" {
			t.Errorf("%s: %+v %v", c.name, site, err)
		}
	}
}

// TestSiteOfRefuses no owner, no README, and a profile github would not show are refused
//
//	tests: siteOf
//	behaviour: no owner, no README, and a profile github would not show are refused
//	ft:id=firehouse.siteofrefuses
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestSiteOfRefuses(t *testing.T) {
	empty := t.TempDir()
	hidden := filepath.Join(t.TempDir(), ".github")
	for _, c := range []struct{ dir, owner string }{
		{empty, ""}, {empty, "janearc"}, {hidden, "janearc"},
	} {
		if site, err := siteOf(c.dir, c.owner); err == nil {
			t.Errorf("%s of %q was taken: %+v", c.dir, c.owner, site)
		}
	}
}
