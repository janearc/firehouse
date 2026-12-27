// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package preview

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

// shown is a preview with its frames unescaped, to be searched.
func shown(t *testing.T, site Site) string {
	t.Helper()
	page, err := Page(site)
	if err != nil {
		t.Fatal(err)
	}
	return html.UnescapeString(string(page))
}

// TestPage each theme shows the README, with its pictures found beside it
//
//	tests: preview.Page
//	behaviour: each theme shows the README, with its pictures found beside it
//	ft:id=firehouse.page
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestPageRunsNothing
//	added: 2026-12-23
func TestPage(t *testing.T) {
	page := shown(t, Site{Kind: Repo, Owner: "janearc", Name: "quokka", Dir: "/a b",
		Topics: []string{"fog"}, Files: []Entry{{"go.mod", "a commit"}},
		Readme: []byte("![hat](doc/hat.png)\n")})
	for want, n := range map[string]int{`src="doc/hat.png"`: 3,
		`href="file:///a%20b/"`: 3, "a commit": 3, `class="topic">fog`: 3} {
		if got := strings.Count(page, want); got != n {
			t.Errorf("%s is there %d times, not %d", want, got, n)
		}
	}
}

// TestKinds a profile has no list of files, and an organisation's is not a person's
//
//	tests: preview.Page
//	behaviour: a profile has no list of files, and an organisation's is not a person's
//	ft:id=firehouse.kinds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestPage
//	added: 2026-12-23
func TestKinds(t *testing.T) {
	for kind, want := range map[Kind]string{Org: "profile org", User: "profile user"} {
		page := shown(t, Site{Kind: kind, Owner: "janearc", Files: []Entry{{"go.mod", "x"}}})
		if !strings.Contains(page, want) || strings.Contains(page, "go.mod") {
			t.Errorf("%s is not shown as one", kind)
		}
	}
}

// TestPageRunsNothing a script in a README, a name or a commit does not reach the page
//
//	tests: preview.Page
//	behaviour: a script in a README, a name or a commit does not reach the page
//	ft:id=firehouse.pagerunsnothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestPageRunsNothing(t *testing.T) {
	bad := "<script>bad()</script>"
	page, err := Page(Site{Kind: Repo, Name: bad, About: bad, Files: []Entry{{bad, bad}},
		Readme: []byte(bad + "\n\n[x](javascript:bad())\n")})
	if err != nil {
		t.Fatal(err)
	}
	layers := []string{string(page)}
	for _, frame := range regexp.MustCompile(`srcdoc="([^"]*)"`).
		FindAllStringSubmatch(string(page), -1) {
		layers = append(layers, html.UnescapeString(frame[1]))
	}
	if len(layers) != 1+len(themes) {
		t.Fatalf("%d layers to look in", len(layers))
	}
	for i, layer := range layers {
		if strings.Contains(layer, bad) || strings.Contains(layer, `"javascript:bad`) {
			t.Errorf("a script got into layer %d", i)
		}
	}
}

// TestFace an organisation is shown with its icon, and one with none keeps the blank
//
//	tests: preview.Page
//	behaviour: an organisation is shown with its icon, and one with none keeps the blank
//	ft:id=firehouse.face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=covered-in-table
//	added: 2026-12-26
func TestFace(t *testing.T) {
	const blank = `<div class="face"></div>`
	for _, c := range []struct {
		face []byte
		want string
		not  string
	}{
		{[]byte("elk"), `src="data:image/png;base64,ZWxr"`, blank},
		{nil, blank, "data:image/png"},
	} {
		page := shown(t, Site{Kind: Org, Owner: "the-vorrh", Face: c.face})
		if strings.Count(page, c.want) != len(themes) || strings.Contains(page, c.not) {
			t.Errorf("with %q for a face, %s is not in every theme alone", c.face, c.want)
		}
	}
}
