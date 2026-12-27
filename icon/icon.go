// Package icon holds the picture an account has on github, for the houses
// whose picture was made here. Github takes one only from the account's own
// settings page, so firehouse keeps it and shows it, and sends it nowhere.
package icon

import (
	"bytes"
	_ "embed" // the pictures
)

//go:embed the-vorrh.png
var theVorrh []byte

// pictures is each house's, by its name.
var pictures = map[string][]byte{"the-vorrh": theVorrh}

// Picture is a house's icon, a square PNG, or nothing for a house that has
// none here.
func Picture(house string) []byte {
	return bytes.Clone(pictures[house])
}
