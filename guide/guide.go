// Package guide teaches an author to make a banner. It holds the guide
// itself, and the two files a repository starts from, which the guide also
// shows. The guide's numbers come from the lettering, so they stay true.
package guide

import (
	"bytes"
	"embed"
	"fmt"
	"path"
	"slices"
	"strings"
	"text/template"

	"github.com/janearc/firehouse/brand"
	"github.com/janearc/firehouse/closing"
)

//go:embed *.md firehouse.yaml
var files embed.FS

//go:embed banner.yaml
var scene []byte

var pages = template.Must(template.ParseFS(files, "*"))

// hundred is the whole, in the hundredths the guide speaks in.
const hundred = 100

// exampleName and exampleAssets are the repository in the guide's example.
const (
	exampleName   = "quokka"
	exampleAssets = "docs/assets"
)

// own is what a firehouse.yaml is filled in with.
type own struct{ Name, Scene, Camera, Banner, Lettering string }

// Scene is a small slayer set that draws as it stands.
func Scene() []byte { return bytes.Clone(scene) }

// ScenePath is where that set goes, in a repository's assets.
func ScenePath(assets string) string {
	return path.Join(assets, "banner.yaml")
}

// File is a firehouse.yaml with a word on every key, for a repository of
// this name that keeps its pictures in assets.
func File(name, assets string) ([]byte, error) {
	return filled("firehouse.yaml", own{Name: name,
		Scene: ScenePath(assets), Camera: brand.Camera,
		Banner:    path.Join(assets, "banner.png"),
		Lettering: path.Join(assets, "banner.svg")})
}

// Text is the guide, in markdown. renderer is the one slayer draws with.
func Text(renderer string) ([]byte, error) {
	return told("guide.md", renderer, "")
}

// Prompts is the prompts there are, each by what it is for: the whole job, for
// an agent that can run programs, and then the parts of it, for a model that
// can only read and answer.
func Prompts() []string {
	return []string{"banner", "idea", "scene", "look"}
}

// Prompt is one of them, to be given to a model as it is. quick is the command
// that draws a small look.
func Prompt(which, renderer, quick string) ([]byte, error) {
	if !slices.Contains(Prompts(), which) {
		return nil, fmt.Errorf("there is no prompt for %q; there is "+
			"one for each of %s", which,
			strings.Join(Prompts(), ", "))
	}
	return told("prompt-"+which+".md", renderer, quick)
}

// told is a page with the numbers and the names of the lettering in it.
func told(page, renderer, quick string) ([]byte, error) {
	file, err := File(exampleName, exampleAssets)
	if err != nil {
		return nil, err
	}
	return filled(page, map[string]any{
		"Quick": quick,
		"Width": brand.Width, "Height": brand.Height,
		"Solid": brand.PanelSolid, "Gone": brand.PanelGone,
		"SolidPart":   brand.PanelSolid * hundred / brand.Width,
		"GonePart":    brand.PanelGone * hundred / brand.Width,
		"Middle":      brand.Width / 2,
		"WordsLeft":   brand.WordsLeft,
		"TitleLine":   brand.TitleLine,
		"TaglineLine": brand.TaglineLine,
		"TaglineNext": brand.TaglineLine + brand.TaglineStep,
		"TagsLine":    brand.TagsLine,
		"Wash":        brand.Wash, "WashPart": brand.WashPart,
		"FilePath": brand.FilePath, "Camera": brand.Camera,
		"ScenePath": ScenePath(exampleAssets), "Renderer": renderer,
		"Closing": closing.Beside(ScenePath(exampleAssets)),
		"File":    string(file), "Scene": string(scene),
	})
}

// filled is one of the pages with its blanks filled in.
func filled(page string, with any) ([]byte, error) {
	var out bytes.Buffer
	err := pages.ExecuteTemplate(&out, page, with)
	return out.Bytes(), err
}
