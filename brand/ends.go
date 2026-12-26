package brand

import (
	"errors"
	"fmt"
	"strings"

	"github.com/janearc/firehouse/closing"
)

// end is one end of a readme: the markers firehouse writes between.
type end struct{ open, shut string }

// The two ends.
var (
	top    = end{"<!-- firehouse: top -->", "<!-- /firehouse: top -->"}
	bottom = end{"<!-- firehouse: bottom -->",
		"<!-- /firehouse: bottom -->"}
)

// errNoTitle is a readme with nowhere to put a banner.
var errNoTitle = errors.New("the readme does not begin with a # title; " +
	"make its first line one")

// Ends is the readme with its top and bottom written between markers. The
// words between them are the author's and come back byte for byte.
func Ends(readme string, file File, house House) (string, error) {
	words, err := top.cut(readme)
	if err == nil {
		words, err = bottom.cut(words)
	}
	if err != nil {
		return "", err
	}
	title, rest, _ := strings.Cut(words, "\n")
	if !strings.HasPrefix(title, "# ") {
		return "", errNoTitle
	}
	rest = strings.Trim(adopted(rest, file.Banner), "\n")
	picture := fmt.Sprintf("![%s: %s](%s)", alt(file.Name),
		alt(strings.Join(file.Tagline, " ")), file.Banner)
	last := fmt.Sprintf("![%s](%s)", alt(house.SignOff),
		closing.Beside(file.Banner))
	return title + "\n\n" + top.around(picture) + "\n" + rest + "\n\n" +
		bottom.around(last), nil
}

// around is text between an end's markers.
func (e end) around(text string) string {
	return e.open + "\n" + text + "\n" + e.shut + "\n"
}

// cut is a readme without this end, which it may not have yet.
func (e end) cut(readme string) (string, error) {
	opens := strings.Count(readme, e.open)
	shuts := strings.Count(readme, e.shut)
	if opens == 0 && shuts == 0 {
		return readme, nil
	}
	before, after, _ := strings.Cut(readme, e.open)
	_, after, found := strings.Cut(after, e.shut)
	if opens != 1 || shuts != 1 || !found {
		return "", fmt.Errorf("the readme needs one %s and one %s "+
			"after it",
			e.open, e.shut)
	}
	return before + strings.TrimPrefix(after, "\n"), nil
}

// adopted is the words without a banner placed by hand as their first line.
func adopted(words, banner string) string {
	first, rest, _ := strings.Cut(strings.TrimLeft(words, "\n"), "\n")
	if strings.HasPrefix(first, "![") &&
		strings.HasSuffix(first, "]("+banner+")") {
		return rest
	}
	return words
}

// alt is words safe between the brackets of a picture.
func alt(words string) string {
	return strings.NewReplacer("[", "(", "]", ")", "\n", " ").Replace(words)
}
