// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package brand

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

// good is a whole firehouse.yaml.
const good = `house: janearc
name: nilgai
tagline: [looking for little blue dots, in the hardest place to look.]
tags: [go, x-ray]
scene: doc/assets/banner.yaml
banner: doc/assets/banner.png
`

// read is a file that must be good.
func read(t *testing.T, raw string) (File, House) {
	t.Helper()
	file, err := Read([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	house, err := HouseOf(file.House)
	if err != nil {
		t.Fatal(err)
	}
	return file, house
}

// TestReadGood a whole file is read and its camera defaults to banner
//
//	tests: brand.Read
//	behaviour: a whole file is read and its camera defaults to banner
//	ft:id=firehouse.readgood
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestReadRefuses
//	added: 2026-12-23
func TestReadGood(t *testing.T) {
	file, _ := read(t, good)
	if file.Name != "nilgai" || len(file.Tagline) != 2 ||
		file.Camera != "banner" {
		t.Fatalf("read %+v", file)
	}
}

// TestReadRefuses each thing wrong in a file is refused by name
//
//	tests: brand.Read
//	behaviour: each thing wrong in a file is refused by name
//	ft:id=firehouse.readrefuses
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestReadRefuses(t *testing.T) {
	for _, c := range []struct{ old, new, says string }{
		{"house: janearc", "house: nobody", "house"},
		{"name: nilgai", "name: ''", "name"},
		{"name: nilgai", "nmae: nilgai", "nmae"},
		{"scene: doc/", "scene: ../doc/", "scene"},
		{"scene: doc/", "scene: /doc/", "scene"},
		{"banner: doc/assets/banner.png", "banner: b.jpg", "banner"},
		{"assets/banner.png", "assets/closing.png", "closing picture goes"},
		{"[looking for little blue dots, in the hardest place to look.]",
			"[a, b, c]", "tagline"},
		{"tags:", "lettering: x.png\ntags:", "lettering"},
	} {
		_, err := Read([]byte(strings.Replace(good, c.old, c.new, 1)))
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v", c.new, err)
		}
	}
}

// TestLetterIsXML the lettering is well formed and holds the words, with markup in them escaped
//
//	tests: brand.Letter
//	behaviour: the lettering is well formed and holds the words, with markup in them escaped
//	ft:id=firehouse.letterisxml
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestLetterEscapes
//	added: 2026-12-23
func TestLetterIsXML(t *testing.T) {
	file, house := read(t, good)
	svg := string(Letter(file, house, 1600, 640))
	for _, want := range []string{"nilgai", "little blue dots", "GO", "X-RAY",
		house.Title, `width="1600"`} {
		if !strings.Contains(svg, want) {
			t.Errorf("no %q in the lettering", want)
		}
	}
	wellFormed(t, svg)
}

// TestLetterEscapes a name with markup in it cannot break the lettering
//
//	tests: brand.Letter
//	behaviour: a name with markup in it cannot break the lettering
//	ft:id=firehouse.letterescapes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestLetterEscapes(t *testing.T) {
	file, house := read(t, good)
	file.Name = "a<b & c"
	svg := string(Letter(file, house, 1600, 640))
	if strings.Contains(svg, "a<b") {
		t.Error("the name went in as markup")
	}
	wellFormed(t, svg)
}

// wellFormed fails the test on XML that does not parse, or is empty.
func wellFormed(t *testing.T, svg string) {
	t.Helper()
	dec, n := xml.NewDecoder(strings.NewReader(svg)), 0
	for {
		_, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		n++
	}
	if n == 0 {
		t.Fatal("no lettering")
	}
}

// body is an author's README, with nothing of firehouse's in it.
const body = "# nilgai\n\nIt looks for planets.\n\n```\n# not a title\n```\n"

// TestEndsWrite a README gains the banner under its title and the picture alone at its end
//
//	tests: brand.Ends
//	behaviour: a README gains the banner under its title and the picture alone at its end
//	ft:id=firehouse.endswrite
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestEndsRefuse
//	added: 2026-12-23
func TestEndsWrite(t *testing.T) {
	file, house := read(t, good)
	got, err := Ends(body, file, house)
	if err != nil {
		t.Fatal(err)
	}
	title := strings.Index(got, "# nilgai")
	banner := strings.Index(got, "](doc/assets/banner.png)")
	words := strings.Index(got, "It looks for planets.")
	closing := strings.Index(got, "](doc/assets/closing.png)")
	if title < 0 || banner < title || words < banner || closing < words {
		t.Fatalf("out of order:\n%s", got)
	}
	if strings.Count(got, house.SignOff) != 1 ||
		!strings.Contains(got, "!["+house.SignOff+"](") {
		t.Fatalf("the sign-off is not the picture's words alone:\n%s", got)
	}
}

// TestEndsAgain writing the ends twice is the same as once, and a changed end is put right
//
//	tests: brand.Ends
//	behaviour: writing the ends twice is the same as once, and a changed end is put right
//	ft:id=firehouse.endsagain
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestEndsRefuse
//	added: 2026-12-23
func TestEndsAgain(t *testing.T) {
	file, house := read(t, good)
	once, err := Ends(body, file, house)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []string{once,
		strings.Replace(once, "small. pra", "smal. pra", 1)} {
		if again, err := Ends(in, file, house); err != nil || again != once {
			t.Fatalf("%v:\n%s", err, again)
		}
	}
}

// TestEndsAdopt a banner already placed by hand is taken over and not shown twice
//
//	tests: brand.Ends
//	behaviour: a banner already placed by hand is taken over and not shown twice
//	ft:id=firehouse.endsadopt
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestEndsRefuse
//	added: 2026-12-23
func TestEndsAdopt(t *testing.T) {
	file, house := read(t, good)
	hand := strings.Replace(body, "# nilgai\n",
		"# nilgai\n\n![my words](doc/assets/banner.png)\n", 1)
	got, err := Ends(hand, file, house)
	if err != nil || strings.Count(got, "](doc/assets/banner.png)") != 1 {
		t.Fatalf("%v:\n%s", err, got)
	}
}

// TestEndsKeepWords the author's words come back byte for byte
//
//	tests: brand.Ends
//	behaviour: the author's words come back byte for byte
//	ft:id=firehouse.endskeepwords
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestEndsRefuse
//	added: 2026-12-23
func TestEndsKeepWords(t *testing.T) {
	file, house := read(t, good)
	got, err := Ends(body, file, house)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.TrimPrefix(body, "# nilgai\n\n"); !strings.Contains(got, want) {
		t.Fatalf("the words changed:\n%s", got)
	}
}

// TestEndsRefuse a README with no title or with a broken marker is refused
//
//	tests: brand.Ends
//	behaviour: a README with no title or with a broken marker is refused
//	ft:id=firehouse.endsrefuse
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestEndsRefuse(t *testing.T) {
	file, house := read(t, good)
	once, err := Ends(body, file, house)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []string{"", "no title\n",
		strings.Replace(once, "<!-- /firehouse: top -->", "", 1),
		once + once} {
		if got, err := Ends(in, file, house); err == nil {
			t.Errorf("took %q and gave %q", in, got)
		}
	}
}

// TestStale what changed is named, and the slayer that drew it never counts
//
//	tests: brand.Stale
//	behaviour: what changed is named, and the slayer that drew it never counts
//	ft:id=firehouse.stale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestStaleNothing
//	added: 2026-12-23
func TestStale(t *testing.T) {
	was := Drawn{Scene: "a", Words: "b", Banner: "c", Slayer: "d"}
	for _, c := range []struct {
		now  Drawn
		want string
	}{
		{Drawn{Scene: "x", Words: "b", Banner: "c"}, "scene"},
		{Drawn{Scene: "a", Words: "x", Banner: "c"}, "words"},
		{Drawn{Scene: "a", Words: "b", Banner: "x"}, "banner"},
	} {
		got := Stale(was, c.now)
		if len(got) != 1 || !strings.Contains(got[0], c.want) {
			t.Errorf("wanted %s, got %v", c.want, got)
		}
	}
}

// TestStaleNothing the same scene, words and banner are not stale under another slayer
//
//	tests: brand.Stale
//	behaviour: the same scene, words and banner are not stale under another slayer
//	ft:id=firehouse.stalenothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestStaleNothing(t *testing.T) {
	was := Drawn{Scene: "a", Words: "b", Banner: "c", Slayer: "d"}
	now := was
	now.Slayer = "e"
	if got := Stale(was, now); len(got) != 0 {
		t.Errorf("stale: %v", got)
	}
}
