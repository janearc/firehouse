package brand

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

// The layout of a banner, in pixels from its top left corner. The guide
// says these to authors, and a test holds it to them.
const (
	Width  = 2000
	Height = 800

	PanelSolid = 720  // the panel hides all that is left of this
	PanelGone  = 1040 // and has faded to nothing here

	TitleLine   = 346 // the title's baseline
	TaglineLine = 422 // the first line of the tagline
	TaglineStep = 52
	TagsLine    = 553
	WordsLeft   = 140
	titleLeft   = 136 // so a large letter looks level with small ones
	raised      = 20  // how much higher a title with a descender sits

	Wash     = "#997ffd" // laid thinly over the whole picture
	WashPart = 15        // how thickly, in hundredths
)

// How the words are set.
const (
	descenders   = "gjpqy"
	tagSeparator = "  /  "
	taglineFace  = `font-family="Avenir" font-weight="200" font-size="40"`
)

// letterHead is the wash and the panel under the words: a size, the banner's
// own size, the panel's two edges and the house's panel colour twice, then
// the wash and the panel laid on.
const letterHead = `<svg xmlns="http://www.w3.org/2000/svg" ` +
	`width="%d" height="%d" viewBox="0 0 %d %d">
  <defs>
    <linearGradient id="panel" x1="%d" x2="%d" y1="0" y2="0" ` +
	`gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="%s"/>
      <stop offset="1" stop-color="%s" stop-opacity="0"/>
    </linearGradient>
  </defs>
  <rect width="%d" height="%d" fill="%s" fill-opacity="0.%02d"/>
  <rect width="%d" height="%d" fill="url(#panel)"/>
`

// Letter is the SVG laid over a scene of width by height pixels.
func Letter(file File, house House, width, height int) []byte {
	var out bytes.Buffer
	fmt.Fprintf(&out, letterHead, width, height, Width, Height,
		PanelSolid, PanelGone, house.Panel, house.Panel,
		Width, Height, Wash, WashPart, Width, Height)
	title := TitleLine
	if strings.ContainsAny(file.Name, descenders) {
		title -= raised
	}
	line(&out, titleLeft, title, `font-family="Avenir" font-weight="800" `+
		`font-size="152"`, house.Title, file.Name)
	for i, words := range file.Tagline {
		line(&out, WordsLeft, TaglineLine+i*TaglineStep, taglineFace,
			house.Tagline, words)
	}
	line(&out, WordsLeft, TagsLine, `font-family="Menlo" font-size="25" `+
		`xml:space="preserve"`, house.Tags,
		strings.ToUpper(strings.Join(file.Tags, tagSeparator)))
	out.WriteString("</svg>\n")
	return out.Bytes()
}

// line writes one line of lettering, its words escaped.
func line(out *bytes.Buffer, x, y int, face, colour, words string) {
	fmt.Fprintf(out, `  <text x="%d" y="%d" %s fill="%s">`, x, y, face,
		colour)
	// A bytes.Buffer never fails a write, which is all EscapeText reports.
	_ = xml.EscapeText(out, []byte(words))
	out.WriteString("</text>\n")
}
