// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package preview

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// What a comparison leaves out: github's icons and link anchors, the link
// round a picture, attributes, and the wrappers that only carry them.
var (
	noise = regexp.MustCompile(`(?s)<svg.*?</svg>|</?(article|div|span|` +
		`markdown-accessiblity-table)[^>]*>`)
	anchors = regexp.MustCompile(`<a [^>]*class="anchor"[^>]*>\s*</a>`)
	linked  = regexp.MustCompile(`<a [^>]*>\s*(<img[^>]*>)\s*</a>`)
	attrs   = regexp.MustCompile(`<(/?[a-z0-9]+)[^>]*>`)
	spaces  = regexp.MustCompile(`\s+`)
)

// bare is a page as its tags and its words.
func bare(page string) string {
	page = noise.ReplaceAllString(page, "")
	page = anchors.ReplaceAllString(page, "")
	page = linked.ReplaceAllString(page, "$1")
	page = attrs.ReplaceAllString(page, "\n<$1>\n")
	for from, to := range map[string]string{"&quot;": `"`, "&#34;": `"`,
		"&#39;": "'", "&gt;": ">"} {
		page = strings.ReplaceAll(page, from, to)
	}
	return strings.TrimSpace(spaces.ReplaceAllString(page, " "))
}

// TestSameAsGithub two public READMEs come out with the tags and words github gave them
//
//	tests: preview.render
//	behaviour: two public READMEs come out with the tags and words github gave them
//	ft:id=firehouse.sameasgithub
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestStripped
//	added: 2026-12-23
func TestSameAsGithub(t *testing.T) {
	for _, name := range []string{"puzzlemouth", "slayer"} {
		readme, err := os.ReadFile("testdata/" + name + ".md")
		if err != nil {
			t.Fatal(err)
		}
		theirs, err := os.ReadFile("testdata/" + name + ".html")
		if err != nil {
			t.Fatal(err)
		}
		ours, err := render(readme)
		if err != nil {
			t.Fatal(err)
		}
		got, want := strings.Fields(bare(string(ours))), strings.Fields(bare(string(theirs)))
		for i := range max(len(got), len(want)) {
			if i >= len(got) || i >= len(want) || got[i] != want[i] {
				t.Errorf("%s parts at word %d:\n got %v\nwant %v", name, i,
					got[max(0, min(i-6, len(got))):min(i+8, len(got))],
					want[max(0, min(i-6, len(want))):min(i+8, len(want))])
				break
			}
		}
		if len(want) < 100 {
			t.Errorf("%s: only %d words to compare", name, len(want))
		}
	}
}

// TestStripped what github strips from a README is stripped
//
//	tests: preview.render
//	behaviour: what github strips from a README is stripped
//	ft:id=firehouse.stripped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestStripped(t *testing.T) {
	page, err := render([]byte("<script>x</script>\n\n<p style=\"color:red\" onclick=\"y\">hi</p>\n\n[a](javascript:z)\n\n<iframe src=\"//b\"></iframe>\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"script", "style=", "onclick", "iframe"} {
		if strings.Contains(string(page), bad) {
			t.Errorf("%s stayed: %s", bad, page)
		}
	}
}

// TestKept what github allows is kept: a picture for each theme, a centred block, an alert, coloured code
//
//	tests: preview.render
//	behaviour: what github allows is kept: a picture for each theme, a centred block, an alert, coloured code
//	ft:id=firehouse.kept
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestStripped
//	added: 2026-12-23
func TestKept(t *testing.T) {
	page, err := render([]byte("<p align=\"center\"><picture><source media=\"(prefers-color-scheme: dark)\" srcset=\"d.png\"><img src=\"l.png\" width=\"400\"></picture></p>\n\n> [!NOTE]\n> mind the fog\n\n```go\nreturn \"x\" // y\n```\n\n## What *is* it?\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`align="center"`, `media="(prefers-color-scheme: dark)"`,
		`srcset="d.png"`, `width="400"`, "markdown-alert-note", "mind the fog",
		`<span class="pl-k">return</span>`, `class="pl-s"`, `class="pl-c"`,
		`id="what-is-it"`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("lost %s in %s", want, page)
		}
	}
}
