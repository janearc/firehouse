package main

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/janearc/firehouse/brand"
	"github.com/janearc/firehouse/icon"
	"github.com/janearc/firehouse/preview"
	"github.com/janearc/puzzlemouth/pzm"
)

// errOwner is a repository that does not say whose it is.
var errOwner = errors.New("there is no " + brand.FilePath + " here; " +
	"give --owner, or run firehouse start to write one")

// errPerson is a profile kept where github will not look for it.
var errPerson = errors.New("github shows .github/profile only for an " +
	"organisation; janearc is a person, whose profile is the readme of " +
	"a repository named janearc")

// previewed is firehouse preview.
func previewed(call pzm.Call, open func(string) error) error {
	dir, err := filepath.Abs(call.Value("dir"))
	if err != nil {
		return err
	}
	site, err := siteOf(dir, call.Value("owner"))
	if err != nil {
		return err
	}
	page, err := preview.Page(site)
	if err != nil || call.DryRun() {
		return err
	}
	state, err := call.StateDir()
	if err != nil {
		return err
	}
	at := filepath.Join(state, "preview.html")
	if err := os.WriteFile(at, page, pageMode); err != nil {
		return err
	}
	return open(at)
}

// siteOf is the page github would show for the repository in dir.
func siteOf(dir, owner string) (preview.Site, error) {
	site := preview.Site{Kind: preview.Repo, Owner: owner,
		Name: filepath.Base(dir), Dir: dir}
	raw, err := os.ReadFile(filepath.Join(dir, brand.FilePath))
	if err == nil {
		file, err := brand.Read(raw)
		if err != nil {
			return site, err
		}
		site.Owner, site.Name = file.House, file.Name
		site.Topics = file.Tags
		site.About = strings.Join(file.Tagline, " ")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return site, err
	}
	switch site.Name {
	case ".github":
		site.Kind, site.Dir = preview.Org, filepath.Join(dir, "profile")
	case site.Owner:
		site.Kind = preview.User
	}
	if site.Owner == "" {
		return site, errOwner
	}
	if site.Kind == preview.Org && site.Owner == "janearc" {
		return site, errPerson
	}
	if site.Kind == preview.Org {
		site.Face = icon.Picture(site.Owner)
	}
	if site.Kind == preview.Repo {
		site.Files = listed(dir)
	}
	site.Readme, err = os.ReadFile(filepath.Join(site.Dir, "README.md"))
	return site, err
}

// listed is the files committed at the top of a repository, folders first,
// each with its last commit. A folder that is not a repository has none.
func listed(dir string) []preview.Entry {
	git := func(args ...string) string {
		out, err := exec.Command("git",
			append([]string{"-C", dir}, args...)...).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	var folders, plain []preview.Entry
	for line := range strings.Lines(git("ls-tree", "HEAD")) {
		about, name, found := strings.Cut(strings.TrimSpace(line), "\t")
		if !found {
			continue
		}
		entry := preview.Entry{Name: name,
			Says: git("log", "-1", "--format=%s", "--", name)}
		if strings.Contains(about, " tree ") {
			folders = append(folders, entry)
		} else {
			plain = append(plain, entry)
		}
	}
	return append(folders, plain...)
}
