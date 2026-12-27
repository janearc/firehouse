// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package closing

import (
	"bytes"
	"errors"
	"image/png"
	"testing"
)

// TestPicture each house has a picture of its own, a PNG of 2000 by 400
//
//	tests: closing.Picture
//	behaviour: each house has a picture of its own, a PNG of 2000 by 400
//	ft:id=firehouse.picture
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestPictureNone
//	added: 2026-12-23
func TestPicture(t *testing.T) {
	var before []byte
	for _, house := range []string{"janearc", "slayer-engine",
		"the-vorrh"} {
		raw, err := Picture(house)
		if err != nil {
			t.Fatal(err)
		}
		size, err := png.DecodeConfig(bytes.NewReader(raw))
		if err != nil || size.Width != 2000 || size.Height != 400 {
			t.Errorf("%s: %+v %v", house, size, err)
		}
		if bytes.Equal(raw, before) {
			t.Errorf("%s has the picture of another", house)
		}
		before = raw
	}
}

// TestBeside the closing picture goes with the banner, wherever that is
//
//	tests: closing.Beside
//	behaviour: the closing picture goes with the banner, wherever that is
//	ft:id=firehouse.beside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=covered-in-table
//	added: 2026-12-23
func TestBeside(t *testing.T) {
	for banner, want := range map[string]string{
		"doc/assets/banner.png":  "doc/assets/closing.png",
		"docs/assets/banner.png": "docs/assets/closing.png",
		"banner.png":             "closing.png",
	} {
		if got := Beside(banner); got != want {
			t.Errorf("beside %s is %s, not %s", banner, got, want)
		}
	}
}

// TestPictureNone a house with no picture says so and is not given another's
//
//	tests: closing.Picture
//	behaviour: a house with no picture says so and is not given another's
//	ft:id=firehouse.picturenone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestPictureNone(t *testing.T) {
	raw, err := Picture("quokka")
	if !errors.Is(err, ErrNoPicture) || raw != nil {
		t.Fatalf("%d bytes, %v", len(raw), err)
	}
}
