// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package icon

import (
	"bytes"
	"image/png"
	"testing"
)

// TestPicture the vorrh has an icon, square and as large as github asks
//
//	tests: icon.Picture
//	behaviour: the vorrh has an icon, square and as large as github asks
//	ft:id=firehouse.icon
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestPictureNone
//	added: 2026-12-26
func TestPicture(t *testing.T) {
	raw := Picture("the-vorrh")
	size, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || size.Width != size.Height || size.Width < 500 {
		t.Fatalf("%+v %v", size, err)
	}
	if len(raw) > 1<<20 {
		t.Errorf("%d bytes, and github takes a megabyte", len(raw))
	}
	raw[0] = 0
	if Picture("the-vorrh")[0] == 0 {
		t.Error("a caller can change the picture")
	}
}

// TestPictureNone a house with no icon here has nothing, and not another's
//
//	tests: icon.Picture
//	behaviour: a house with no icon here has nothing, and not another's
//	ft:id=firehouse.iconnone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-26
func TestPictureNone(t *testing.T) {
	for _, house := range []string{"janearc", "slayer-engine", ""} {
		if raw := Picture(house); len(raw) != 0 {
			t.Errorf("%q has %d bytes", house, len(raw))
		}
	}
}
