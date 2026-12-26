// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package brand

import (
	"errors"
	"strings"
	"testing"
)

// TestSealRound a sealed record comes back as it was
//
//	tests: brand.Unseal
//	behaviour: a sealed record comes back as it was
//	ft:id=firehouse.sealround
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:antitest=TestSealBroken
//	added: 2026-12-23
func TestSealRound(t *testing.T) {
	was := Drawn{Scene: "a", Words: "b", Banner: "c", Slayer: `a "slayer": 1`}
	got, err := Unseal(Seal(was))
	if err != nil || got != was {
		t.Errorf("%+v %v", got, err)
	}
}

// TestSealBroken a record edited, cut short or never sealed is refused
//
//	tests: brand.Unseal
//	behaviour: a record edited, cut short or never sealed is refused
//	ft:id=firehouse.sealbroken
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-23
func TestSealBroken(t *testing.T) {
	whole := string(Seal(Drawn{Scene: "a"}))
	for _, raw := range []string{"", "scene: a\n",
		strings.Replace(whole, "scene: a", "scene: b", 1),
		strings.TrimSuffix(whole, "\n"), whole + "scene: c\n"} {
		if _, err := Unseal([]byte(raw)); !errors.Is(err, ErrSeal) {
			t.Errorf("%q: %v", raw, err)
		}
	}
}
