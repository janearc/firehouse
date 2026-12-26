package brand

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/janearc/puzzlemouth/yamlfile"
)

// sealMark begins the last line of a sealed file, as game's internal/seal
// writes it.
const sealMark = "# seal sha256:"

// ErrSeal is a record that was changed by hand, or never sealed.
var ErrSeal = errors.New("the seal does not match; run firehouse build")

// Sum is a sha256, in hex.
func Sum(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// Seal is a record as its file holds it, sealed.
func Seal(drawn Drawn) []byte {
	body := fmt.Sprintf("# Written by firehouse build. Do not edit.\n"+
		"scene: %s\nwords: %s\nbanner: %s\nslayer: %q\n",
		drawn.Scene, drawn.Words, drawn.Banner, drawn.Slayer)
	return []byte(body + sealMark + Sum([]byte(body)) + "\n")
}

// Unseal is the record in a file whose seal holds.
func Unseal(raw []byte) (Drawn, error) {
	at := strings.LastIndex(string(raw), sealMark)
	if at < 0 || string(raw[at:]) != sealMark+Sum(raw[:at])+"\n" {
		return Drawn{}, fmt.Errorf("%s: %w", DrawnPath, ErrSeal)
	}
	var drawn Drawn
	err := yamlfile.Read(DrawnPath, raw, &drawn)
	return drawn, err
}
