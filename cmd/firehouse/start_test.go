// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/janearc/firehouse/guide"
)

// Example_start says what it would write in a new folder, and writes nothing
//
//	tests: started
//	behaviour: says what it would write in a new folder, and writes nothing
//	ft:id=firehouse.example_start
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestStartTwice
//	added: 2026-12-23
func Example_start() {
	dir, err := os.MkdirTemp("", "firehouse-example-")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	code, said := ran(nil, "start", "--dry-run", "--dir", dir)
	fmt.Println(code)
	fmt.Print(said)
	// Output:
	// 0
	// would write doc/assets/banner.yaml
	// would write .firehouse/firehouse.yaml
	// next, read firehouse guide, make both files your own, and run firehouse build
}

// Example_guide prints the guide, which begins with its title
//
//	tests: guided
//	behaviour: prints the guide, which begins with its title
//	ft:id=firehouse.example_guide
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestTheGuideNamesTheRenderer
//	added: 2026-12-23
func Example_guide() {
	code, said := ran(nil, "guide")
	title, _, _ := strings.Cut(said, "\n")
	fmt.Println(code, title)
	// Output: 0 # Making a banner
}

// TestTheGuideNamesTheRenderer the renderer in the guide is the one a build draws with, and not another
//
//	tests: guided, drawing
//	behaviour: the renderer in the guide is the one a build draws with, and not another
//	ft:id=firehouse.theguidenamestherenderer
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestTheGuideNamesTheRenderer(t *testing.T) {
	line := drawing("slayer", "a.yaml", "banner", "out.png")
	at := slices.Index(line, "--renderer")
	if at < 0 {
		t.Fatalf("no renderer in %v", line)
	}
	_, said := ran(nil, "guide")
	if !strings.Contains(said, "--renderer "+line[at+1]+"\n") || strings.Contains(said, "--renderer cpu") {
		t.Errorf("the guide does not name %s", line[at+1])
	}
}

// TestStartTwice a started repository builds and passes its check, and a second start fails and changes nothing
//
//	tests: started
//	behaviour: a started repository builds and passes its check, and a second start fails and changes nothing
//	ft:id=firehouse.starttwice
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestStartTwice(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := filepath.Join(t.TempDir(), "quokka")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# quokka\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		verb string
		want int
	}{{"start", 0}, {"check", 1}, {"build", 0}, {"check", 0}, {"start", 1}, {"check", 0}} {
		if got, said := ran(nil, step.verb, "--dir", dir); got != step.want {
			t.Fatalf("%s ended %d: %s", step.verb, got, said)
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, ".firehouse", "firehouse.yaml"))
	if err != nil || !strings.Contains(string(raw), `name: "quokka"`) {
		t.Errorf("%v in:\n%s", err, raw)
	}
}

// Example_prompt prints the whole job when it isn't told which prompt
//
//	tests: prompted
//	behaviour: prints the whole job when it isn't told which prompt
//	ft:id=firehouse.example_prompt
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestAPromptThereIsnt
//	added: 2026-12-25
func Example_prompt() {
	code, said := ran(nil, "prompt")
	begins, _, _ := strings.Cut(said, ".")
	fmt.Println(code, begins)
	// Output: 0 Make this repository's banner with firehouse and slayer
}

// TestTheQuickLookIsTheBuildsOwnDraw the small look a prompt asks for is the command a build draws with, made smaller
//
//	tests: prompted, quick, drawing
//	behaviour: the small look a prompt asks for is the command a build draws with, made smaller
//	ft:id=firehouse.thequicklookisthebuildsowndraw
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-25
func TestTheQuickLookIsTheBuildsOwnDraw(t *testing.T) {
	_, said := ran(nil, "prompt", "--for", "banner")
	line := strings.Join(drawing("slayer", "SET", "banner", "look.png"), " ")
	if !strings.Contains(said, line+" --width 500 --height 200 --rays 1") {
		t.Errorf("no small %q in:\n%s", line, said)
	}
}

// TestAPromptThereIsnt a prompt that there isn't is refused, and the ones there are get named
//
//	tests: prompted
//	behaviour: a prompt that there isn't is refused, and the ones there are get named
//	ft:id=firehouse.apromptthereisnt
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-25
func TestAPromptThereIsnt(t *testing.T) {
	if code, said := ran(nil, "prompt", "--for", "poem"); code == 0 {
		t.Errorf("it was let: %s", said)
	}
	_, err := guide.Prompt("poem", renderer, quick())
	if err == nil ||
		!strings.Contains(err.Error(), "banner, idea, scene, look") {
		t.Errorf("the refusal is %v", err)
	}
}
