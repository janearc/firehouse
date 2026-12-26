// Command firehouse makes a repository's branding: its banner, the picture
// it ends on and the ends of its readme.
//
//	firehouse start      write the file and the small scene to begin from
//	firehouse guide      say how to make a banner, and what a good one is
//	firehouse prompt     print a prompt that has a model make one, quickly
//	firehouse build      make what is out of date
//	firehouse check      say what is out of date, and fail if anything is
//	firehouse preview    show the readme in a browser
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/janearc/firehouse/works"
	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

// build, built, who and sids are stamped by game as it builds.
var build, built, who, sids string

// pageMode is for the page a preview writes, which is only for its reader.
const pageMode = 0o600

// errStale is a check that found something.
var errStale = errors.New("run firehouse build, look, and commit")

// main runs the command line and leaves with how it went.
func main() {
	os.Exit(tool(outside, show).Run(os.Args[1:], os.Stdout, os.Stderr))
}

// tool declares firehouse, on the programs it is given.
func tool(hands func(slayer string) works.Hands, open func(string) error,
) *pzm.Tool {
	t := pzm.New("firehouse", "one house style for every repository",
		pzm.Build(build), pzm.Built(built), pzm.Who(who),
		pzm.Sessions(sids))
	dir := pzm.Value("dir", verb.NoShort,
		"the repository; here if not given")
	teaches(t, dir)
	t.Verb("build", verb.NoShort, "makes what is out of date", buildPage,
		"Example_build", verb.NewFacts(verb.WritesTree, verb.Changes,
			verb.ThisMachine, verb.NoOne, verb.Delegated),
		func(call pzm.Call) error { return made(call, hands) }, dir,
		pzm.Value("slayer", verb.NoShort,
			"the slayer that draws scenes"))
	t.Verb("check", verb.NoShort, "fails if anything is out of date",
		checkPage, "Example_check", verb.NewFacts(verb.WritesNothing,
			verb.LeavesAlone, verb.ThisMachine, verb.NoOne,
			verb.Light),
		checked, dir)
	t.Verb("preview", verb.NoShort, "shows the readme in a browser",
		previewPage, "Example_preview", verb.NewFacts(verb.WritesState,
			verb.Changes, verb.ThisMachine, verb.NoOne, verb.Light),
		func(call pzm.Call) error { return previewed(call, open) }, dir,
		pzm.Value("owner", verb.NoShort,
			"the account, if there is no firehouse.yaml"))
	return t
}

// opened is the repository a call names.
func opened(call pzm.Call) (*os.Root, error) {
	dir, err := filepath.Abs(call.Value("dir"))
	if err != nil {
		return nil, err
	}
	return os.OpenRoot(dir)
}

// looked opens the repository a call names and says what is stale in it.
func looked(call pzm.Call) (*os.Root, *works.Plan, error) {
	root, err := opened(call)
	if err != nil {
		return nil, nil, err
	}
	plan, err := works.Look(root)
	if err != nil {
		return nil, nil, errors.Join(err, root.Close())
	}
	for _, why := range plan.Stale() {
		if _, err := fmt.Fprintln(call.Out(), why); err != nil {
			return nil, nil, errors.Join(err, root.Close())
		}
	}
	return root, plan, nil
}

// made is firehouse build.
func made(call pzm.Call, hands func(string) works.Hands) error {
	root, plan, err := looked(call)
	if err != nil {
		return err
	}
	defer root.Close()
	if call.DryRun() || len(plan.Stale()) == 0 {
		return nil
	}
	cache, err := call.StateDir()
	if err != nil {
		return err
	}
	return plan.Build(hands(call.Value("slayer")), cache)
}

// checked is firehouse check.
func checked(call pzm.Call) error {
	root, plan, err := looked(call)
	if err != nil {
		return err
	}
	defer root.Close()
	if len(plan.Stale()) > 0 {
		return errStale
	}
	return nil
}
