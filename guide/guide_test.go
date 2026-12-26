// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package guide

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/janearc/firehouse/brand"
	"github.com/janearc/puzzlemouth/yamlfile"
)

// flat is the guide on one line, so that a phrase is found wherever it wraps.
func flat(t *testing.T) string {
	t.Helper()
	text, err := Text("a-renderer")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(string(text)), " ")
}

// drawn is the lettering of a banner whose title has no descender.
func drawn(t *testing.T) string {
	t.Helper()
	file := brand.File{Name: "numbat", Tagline: []string{"one", "two"}, Tags: []string{"go"}}
	house, err := brand.HouseOf("janearc")
	if err != nil {
		t.Fatal(err)
	}
	return string(brand.Letter(file, house, brand.Width, brand.Height))
}

// measured are the numbers in the lettering, each by where it is found.
var measured = regexp.MustCompile(`(?s)viewBox="0 0 (\d+) (\d+)".*x1="(\d+)" x2="(\d+)".*` +
	`fill="(#\w+)" fill-opacity="0\.(\d+)".*<text x="\d+" y="(\d+)".*<text x="(\d+)" y="(\d+)".*` +
	`<text x="\d+" y="(\d+)".*<text x="\d+" y="(\d+)"`)

// missing is each thing the lettering does that the guide does not say.
func missing(guide, svg string) []string {
	m := measured.FindStringSubmatch(svg)
	if m == nil {
		return []string{"the lettering cannot be measured"}
	}
	part := func(of string) int {
		var x, width int
		_, _ = fmt.Sscan(of+" "+m[1], &x, &width)
		return x * 100 / width
	}
	var lost []string
	for _, says := range []string{
		fmt.Sprintf("The picture is %s wide and %s high.", m[1], m[2]),
		fmt.Sprintf("solid from the left edge to %s, which is %d%% of", m[3], part(m[3])),
		fmt.Sprintf("fades out from %s to %s, which is %d%%.", m[3], m[4], part(m[4])),
		fmt.Sprintf("From %s to %s is all yours.", m[4], m[1]),
		fmt.Sprintf("`%s` at %s%%", m[5], m[6]),
		fmt.Sprintf("The title stands on %s from the top", m[7]),
		fmt.Sprintf("The words begin %s from the left.", m[8]),
		fmt.Sprintf("the tagline on %s and %s, and the tags on %s.", m[9], m[10], m[11]),
	} {
		if !strings.Contains(guide, says) {
			lost = append(lost, says)
		}
	}
	return lost
}

// TestNumbersAreTheLetterings every number in the guide's layout is the one the lettering is drawn with
//
//	tests: guide.Text, brand.Letter
//	behaviour: every number in the guide's layout is the one the lettering is drawn with
//	ft:id=firehouse.numbersaretheletterings
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestAMovedPanelIsFound
//	added: 2026-12-23
func TestNumbersAreTheLetterings(t *testing.T) {
	if lost := missing(flat(t), drawn(t)); len(lost) != 0 {
		t.Errorf("the guide does not say:\n%s", strings.Join(lost, "\n"))
	}
}

// TestAMovedPanelIsFound lettering that moves away from the guide is found, number by number
//
//	tests: guide.Text, brand.Letter
//	behaviour: lettering that moves away from the guide is found, number by number
//	ft:id=firehouse.amovedpanelisfound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestAMovedPanelIsFound(t *testing.T) {
	guide, svg := flat(t), drawn(t)
	for _, was := range []string{`x1="720"`, `x2="1040"`, `0 0 2000 800`, `0.15`, `#997ffd`,
		`y="346"`, `x="140" y="422"`, `y="474"`, `y="553"`} {
		at := strings.LastIndexAny(was, "0123456789d")
		now := was[:at] + "7" + was[at+1:]
		if !strings.Contains(svg, was) {
			t.Errorf("the lettering has no %s", was)
		}
		if len(missing(guide, strings.Replace(svg, was, now, 1))) == 0 {
			t.Errorf("%s became %s, and the guide still agreed", was, now)
		}
	}
}

// unsaid is each key of a firehouse.yaml that a file does not show under a comment.
func unsaid(file string) []string {
	var lost []string
	for field := range reflect.TypeFor[brand.File]().Fields() {
		key := field.Tag.Get("yaml")
		if !regexp.MustCompile(`(?m)^# .+\n(# )?` + key + `:`).MatchString(file) {
			lost = append(lost, key)
		}
	}
	return lost
}

// TestFileSaysEveryKey the file a repository starts from has every key with a word above it, and firehouse can read it
//
//	tests: guide.File, brand.Read
//	behaviour: the file a repository starts from has every key with a word above it, and firehouse can read it
//	ft:id=firehouse.filesayseverykey
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestAKeyWithNoWordIsFound
//	added: 2026-12-23
func TestFileSaysEveryKey(t *testing.T) {
	for _, name := range []string{"quokka", `a "b": #c`} {
		raw, err := File(name, "docs/assets")
		if err != nil {
			t.Fatal(err)
		}
		if lost := unsaid(string(raw)); len(lost) != 0 {
			t.Errorf("no word on %v in:\n%s", lost, raw)
		}
		file, err := brand.Read(raw)
		if err != nil || file.Name != name || file.Scene != ScenePath("docs/assets") {
			t.Errorf("read as %+v: %v", file, err)
		}
	}
}

// TestAKeyWithNoWordIsFound a key that is left out, or stands under no comment, is found
//
//	tests: guide.File
//	behaviour: a key that is left out, or stands under no comment, is found
//	ft:id=firehouse.akeywithnowordisfound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestAKeyWithNoWordIsFound(t *testing.T) {
	raw, err := File("quokka", "doc/assets")
	if err != nil {
		t.Fatal(err)
	}
	for _, now := range []string{"\nother:", "\n\nscene:"} {
		if lost := unsaid(strings.Replace(string(raw), "\nscene:", now, 1)); len(lost) != 1 || lost[0] != "scene" {
			t.Errorf("with %q there, it found %v", now, lost)
		}
	}
}

// wrong is why a set would not make a banner, or nothing.
func wrong(raw []byte) error {
	var top map[string]any
	if err := yamlfile.Read("banner.yaml", raw, &top); err != nil {
		return err
	}
	scene, _ := top["scene"].(map[string]any)
	film, _ := scene["film"].(map[string]any)
	cameras, _ := scene["cameras"].(map[string]any)
	if size := fmt.Sprint(film["width"], " by ", film["height"]); size != fmt.Sprint(brand.Width, " by ", brand.Height) {
		return fmt.Errorf("the film is %s", size)
	}
	if _, found := cameras[brand.Camera]; !found {
		return fmt.Errorf("no camera is named %s", brand.Camera)
	}
	return nil
}

// TestTheExampleIsTheStart the guide shows the very files a repository starts from, and the set is a banner's size with a banner's camera
//
//	tests: guide.Text, guide.Scene
//	behaviour: the guide shows the very files a repository starts from, and the set is a banner's size with a banner's camera
//	ft:id=firehouse.theexampleisthestart
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestAWrongSetIsFound
//	added: 2026-12-23
func TestTheExampleIsTheStart(t *testing.T) {
	text, err := Text("a-renderer")
	if err != nil {
		t.Fatal(err)
	}
	file, err := File("quokka", "docs/assets")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{string(Scene()), string(file), "--camera banner --renderer a-renderer\n"} {
		if !strings.Contains(string(text), want) {
			t.Errorf("the guide does not hold:\n%s", want)
		}
	}
	if err := wrong(Scene()); err != nil {
		t.Error(err)
	}
	if strings.Contains(string(text), "{{") || strings.Contains(string(text), "<no value>") {
		t.Error("a blank was left unfilled")
	}
}

// TestAWrongSetIsFound a set of another size, or with no banner camera, is found
//
//	tests: guide.Scene
//	behaviour: a set of another size, or with no banner camera, is found
//	ft:id=firehouse.awrongsetisfound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestAWrongSetIsFound(t *testing.T) {
	for was, now := range map[string]string{"width: 2000": "width: 1200", "\n    banner:\n": "\n    side:\n"} {
		raw := strings.Replace(string(Scene()), was, now, 1)
		if raw == string(Scene()) || wrong([]byte(raw)) == nil {
			t.Errorf("%q became %q, and nothing was found", was, now)
		}
	}
}

// TestEveryPromptIsWhole every prompt is filled in, and the two that write a set say what a set needs
//
//	tests: Prompt, Prompts
//	behaviour: every prompt is filled in, and the two that write a set say what a set needs
//	ft:id=firehouse.everypromptiswhole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-25
func TestEveryPromptIsWhole(t *testing.T) {
	for _, which := range Prompts() {
		raw, err := Prompt(which, "a-renderer", "the quick command")
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		if len(text) < 200 || strings.Contains(text, "<no value>") {
			t.Errorf("%s isn't whole:\n%s", which, text)
		}
		writes := which == "banner" || which == "scene"
		if strings.Contains(text, "`source: eye`") != writes {
			t.Errorf("%s: what a set needs is said: %v", which, !writes)
		}
	}
}
