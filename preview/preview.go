// Package preview shows a readme as github will, before it is there: on the
// page of its repository, or on the profile of its account. It is drawn
// here, and nothing is sent to github.
//
// The sizes were measured on github.com on 2026-12-23, in a window 1350
// wide. The readme's own styles are github's, from github-markdown-css.
package preview

import (
	"bytes"
	"embed"
	"encoding/base64"
	"html/template"
	"net/url"
)

//go:embed page.html github.html github/*.css
var files embed.FS

var pages = template.Must(template.ParseFS(files, "*.html"))

// Kind is which of github's pages shows a readme.
type Kind string

// The three pages.
const (
	Repo Kind = "repo" // a repository
	Org  Kind = "org"  // an organisation, from .github/profile/README.md
	User Kind = "user" // a person, from the repository of their own name
)

// Entry is one line of a repository's list of files.
type Entry struct {
	Name string
	Says string // the last commit that touched it
}

// Site is a readme and the page round it.
type Site struct {
	Kind   Kind
	Owner  string
	Name   string
	About  string
	Topics []string
	Files  []Entry
	Dir    string // where the readme is, absolute, for its pictures
	Face   []byte // the account's icon, a PNG, or nothing
	Readme []byte
}

// theme is one of github's colour schemes.
type theme struct {
	Name, Says, Scheme          string
	Back, Text, Dim, Line, Soft template.CSS
}

// themes are the ones shown.
var themes = []theme{
	{"light", "light", "light",
		"#ffffff", "#1f2328", "#59636e", "#d1d9e0", "#f6f8fa"},
	{"dark", "dark", "dark",
		"#0d1117", "#f0f6fc", "#9198a1", "#3d444d", "#151b23"},
	{"dark-high-contrast", "dark, high contrast", "dark",
		"#010409", "#ffffff", "#b7bdc8", "#b7bdc8", "#151b23"},
}

// framed is a theme with the page drawn in it.
type framed struct {
	theme
	Page string
}

// face is an icon as an address a page can hold, or nothing.
func face(icon []byte) template.URL {
	if len(icon) == 0 {
		return ""
	}
	return template.URL("data:image/png;base64," +
		base64.StdEncoding.EncodeToString(icon))
}

// Page is the whole preview, one page of HTML that needs nothing else but
// the readme's pictures.
func Page(site Site) ([]byte, error) {
	body, err := render(site.Readme)
	if err != nil {
		return nil, err
	}
	base := url.URL{Scheme: "file", Path: site.Dir + "/"}
	shown := make([]framed, 0, len(themes))
	for _, t := range themes {
		css, err := files.ReadFile(
			"github/github-markdown-" + t.Name + ".css")
		if err != nil {
			return nil, err
		}
		var page bytes.Buffer
		shows := map[string]any{
			"Site": site, "Theme": t,
			"Base":     template.URL(base.String()),
			"Markdown": template.CSS(css),
			"Body":     template.HTML(body), // render cleaned it
			"Face":     face(site.Face),
		}
		err = pages.ExecuteTemplate(&page, "github.html", shows)
		if err != nil {
			return nil, err
		}
		shown = append(shown, framed{t, page.String()})
	}
	var out bytes.Buffer
	err = pages.ExecuteTemplate(&out, "page.html",
		map[string]any{"Site": site, "Themes": shown})
	return out.Bytes(), err
}
