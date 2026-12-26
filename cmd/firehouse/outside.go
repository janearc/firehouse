package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/janearc/firehouse/works"
)

// outside is the programs a build runs: slayer in game's lane, and sips.
func outside(slayer string) works.Hands {
	if slayer == "" {
		slayer = "slayer"
	}
	return works.Hands{
		Scene: func(scene, camera string) ([]byte, error) {
			return through(nil, func(_, out string) []string {
				return drawing(slayer, scene, camera, out)
			})
		},
		Raster: func(svg []byte) ([]byte, error) {
			return through(svg, rastering)
		},
		Slayer: func() string {
			said, err := exec.Command(slayer, "--age").Output()
			if err != nil {
				return "unknown"
			}
			first, _, _ := strings.Cut(string(said), "\n")
			return first
		},
	}
}

// renderer is the one of slayer's that draws scenes.
const renderer = "gpu-native"

// drawing is the command that draws a scene, in game's gpu lane.
func drawing(slayer, scene, camera, out string) []string {
	return append(strings.Fields("game lane gpu --"), slayer, "draw", scene,
		"--camera", camera, "--renderer", renderer, "--out", out)
}

// rastering is the command that turns lettering into a PNG.
func rastering(in, out string) []string {
	return append(strings.Fields("sips -s format png"), in, "--out", out)
}

// through runs a program that reads one file and writes another, and is
// what it wrote.
func through(in []byte, line func(in, out string) []string) (raw []byte,
	err error) {
	dir, err := os.MkdirTemp("", "firehouse-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	from, to := filepath.Join(dir, "in.svg"), filepath.Join(dir, "out.png")
	if err := os.WriteFile(from, in, pageMode); err != nil {
		return nil, err
	}
	args := line(from, to)
	said, err := exec.Command(args[0], args[1:]...).CombinedOutput()
	if err != nil {
		tail := said[max(0, len(said)-600):]
		return nil, fmt.Errorf("%s: %w\n%s", args[0], err, tail)
	}
	return os.ReadFile(to)
}

// show opens a page in the browser.
func show(page string) error { return exec.Command("open", page).Run() }
