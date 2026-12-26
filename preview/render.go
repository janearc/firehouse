package preview

import (
	"bytes"
	"regexp"
	"strings"
	"unicode"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// first is a priority ahead of goldmark's own renderers.
const first = 1

// render is a readme as github writes it: the same tags, with what github
// strips from raw HTML stripped here too.
func render(readme []byte) ([]byte, error) {
	md := goldmark.New(goldmark.WithExtensions(extension.GFM),
		goldmark.WithRendererOptions(html.WithUnsafe(),
			renderer.WithNodeRenderers(
				util.Prioritized(blocks{}, first))))
	var out bytes.Buffer
	if err := md.Convert(readme, &out); err != nil {
		return nil, err
	}
	return alerts(policy().SanitizeBytes(out.Bytes())), nil
}

// policy is what github lets a readme hold, as far as it says.
func policy() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowRelativeURLs(true)
	p.AllowElements("picture", "source", "details", "summary", "kbd", "sub",
		"sup", "ins", "del", "samp", "var")
	p.AllowAttrs("media", "srcset").OnElements("source", "img")
	p.AllowAttrs("open").OnElements("details")
	p.AllowAttrs("align").Globally()
	p.AllowAttrs("width", "height").OnElements("img", "td", "th", "table")
	p.AllowAttrs("class").Matching(regexp.MustCompile(
		`^(pl-[a-z0-9]+|markdown-heading|heading-element|highlight|`+
			`notranslate|anchor)$`)).
		OnElements("span", "div", "pre",
			"h1", "h2", "h3", "h4", "h5", "h6")
	p.AllowAttrs("type", "checked", "disabled").OnElements("input")
	p.RequireNoFollowOnLinks(false)
	return p
}

// blocks renders headings and code as github does.
type blocks struct{}

// RegisterFuncs takes over the two kinds of block.
func (b blocks) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(ast.KindHeading, heading)
	r.Register(ast.KindFencedCodeBlock, fenced)
}

// heading wraps a heading, with the id its links use.
func heading(w util.BufWriter, src []byte, n ast.Node, in bool,
) (ast.WalkStatus, error) {
	tag := "h" + string(rune('0'+n.(*ast.Heading).Level))
	if !in {
		_, err := w.WriteString("</" + tag + "></div>\n")
		return ast.WalkContinue, err
	}
	_, err := w.WriteString(`<div class="markdown-heading"><` + tag +
		` class="heading-element" id="` + slug(words(n, src)) + `">`)
	return ast.WalkContinue, err
}

// words is the plain text under a node.
func words(n ast.Node, src []byte) string {
	var out strings.Builder
	// The walker only fails when its function does.
	_ = ast.Walk(n, func(n ast.Node, in bool) (ast.WalkStatus, error) {
		if t, ok := n.(*ast.Text); ok && in {
			out.Write(t.Segment.Value(src))
		}
		return ast.WalkContinue, nil
	})
	return out.String()
}

// slug is the id github gives a heading.
func slug(words string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-', r == '_', unicode.IsLetter(r),
			unicode.IsNumber(r):
			return unicode.ToLower(r)
		}
		return -1
	}, words)
}

// fenced colours a block of code in github's classes.
func fenced(w util.BufWriter, src []byte, n ast.Node, in bool,
) (ast.WalkStatus, error) {
	if !in {
		return ast.WalkContinue, nil
	}
	block := n.(*ast.FencedCodeBlock)
	code := joined(block.Lines(), src)
	lexer := lexers.Get(string(block.Language(src)))
	if lexer == nil {
		_, err := w.WriteString(`<pre class="notranslate"><code>` +
			string(util.EscapeHTML([]byte(code))) +
			"</code></pre>\n")
		return ast.WalkSkipChildren, err
	}
	tokens, err := lexer.Tokenise(nil, code)
	if err != nil {
		return ast.WalkStop, err
	}
	var out strings.Builder
	out.WriteString(`<div class="highlight"><pre>`)
	for _, token := range tokens.Tokens() {
		body := string(util.EscapeHTML([]byte(token.Value)))
		if class := coloured(token.Type); class != "" {
			body = `<span class="` + class + `">` + body + "</span>"
		}
		out.WriteString(body)
	}
	_, err = w.WriteString(strings.TrimSuffix(out.String(), "\n") +
		"</pre></div>\n")
	return ast.WalkSkipChildren, err
}

// joined is the lines of a block as one text.
func joined(lines *text.Segments, src []byte) string {
	var out strings.Builder
	for i := range lines.Len() {
		at := lines.At(i)
		out.Write(at.Value(src))
	}
	return out.String()
}

// coloured is github's class for a kind of token, or nothing.
func coloured(kind chroma.TokenType) string {
	switch {
	case kind.InCategory(chroma.Comment):
		return "pl-c"
	case kind.InSubCategory(chroma.LiteralString):
		return "pl-s"
	case kind.InCategory(chroma.Literal), kind == chroma.KeywordConstant,
		kind == chroma.NameConstant:
		return "pl-c1"
	case kind.InCategory(chroma.Keyword), kind.InCategory(chroma.Operator):
		return "pl-k"
	case kind == chroma.NameFunction:
		return "pl-en"
	}
	return ""
}

// alert is a quote that begins with one of github's five marks.
var alert = regexp.MustCompile(
	`<blockquote>\s*<p>\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*`)

// alerts gives those quotes github's title and colour.
func alerts(page []byte) []byte {
	var out bytes.Buffer
	for {
		at := alert.FindSubmatchIndex(page)
		if at == nil {
			break
		}
		end := bytes.Index(page[at[1]:], []byte("</blockquote>"))
		if end < 0 {
			break
		}
		kind := strings.ToLower(string(page[at[2]:at[3]]))
		out.Write(page[:at[0]])
		out.WriteString(`<div class="markdown-alert markdown-alert-` +
			kind + `"><p class="markdown-alert-title">` +
			strings.ToUpper(kind[:1]) + kind[1:] + "</p><p>")
		out.Write(page[at[1] : at[1]+end])
		out.WriteString("</div>")
		page = page[at[1]+end+len("</blockquote>"):]
	}
	out.Write(page)
	return out.Bytes()
}
