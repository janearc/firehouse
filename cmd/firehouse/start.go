package main

import (
	"cmp"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/janearc/firehouse/brand"
	"github.com/janearc/firehouse/guide"
	"github.com/janearc/firehouse/works"
	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

// next is what to do once a repository is started.
const next = "next, read firehouse guide, make both files your own, and " +
	"run firehouse build"

// teaches declares the verbs an author begins with.
func teaches(t *pzm.Tool, dir pzm.Flag) {
	t.Verb("start", verb.NoShort,
		"writes .firehouse/firehouse.yaml and a small scene to draw",
		startPage, "Example_start", verb.NewFacts(verb.WritesTree,
			verb.LeavesAlone, verb.ThisMachine, verb.NoOne,
			verb.Light),
		started, dir)
	t.Verb("guide", verb.NoShort,
		"says how to make a banner, and what a good one is",
		guidePage, "Example_guide", verb.NewFacts(verb.WritesNothing,
			verb.LeavesAlone, verb.ThisMachine, verb.NoOne,
			verb.Light),
		guided)
	t.Verb("prompt", verb.NoShort,
		"prints a prompt that has a model make the banner, quickly",
		promptPage, "Example_prompt", verb.NewFacts(verb.WritesNothing,
			verb.LeavesAlone, verb.ThisMachine, verb.NoOne,
			verb.Light),
		prompted, pzm.Value("for", verb.NoShort,
			"banner, idea, scene or look; banner if not given"))
}

// started is firehouse start.
func started(call pzm.Call) error {
	root, err := opened(call)
	if err != nil {
		return err
	}
	defer root.Close()
	wrote, err := works.Start(root, filepath.Base(root.Name()),
		call.DryRun())
	if err != nil {
		return err
	}
	says := "wrote"
	if call.DryRun() {
		says = "would write"
	}
	for _, name := range wrote {
		if _, err := fmt.Fprintln(call.Out(), says, name); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(call.Out(), next)
	return err
}

// guided is firehouse guide.
func guided(call pzm.Call) error {
	text, err := guide.Text(renderer)
	if err != nil {
		return err
	}
	_, err = call.Out().Write(text)
	return err
}

// prompted is firehouse prompt.
func prompted(call pzm.Call) error {
	text, err := guide.Prompt(cmp.Or(call.Value("for"), "banner"),
		renderer, quick())
	if err != nil {
		return err
	}
	_, err = call.Out().Write(text)
	return err
}

// quick is the command that draws a small look, a quarter of the banner each
// way and one ray to a pixel, so a model sees what it made in seconds.
func quick() string {
	small := func(whole int) string { return strconv.Itoa(whole / quarter) }
	line := append(drawing("slayer", "SET", brand.Camera, "look.png"),
		"--width", small(brand.Width), "--height", small(brand.Height),
		"--rays", "1", "--replace")
	return strings.Join(line, " ")
}

// quarter is how much smaller than the banner a quick look is.
const quarter = 4
