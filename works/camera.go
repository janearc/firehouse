package works

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/janearc/puzzlemouth/yamlfile"
)

// manifest is the file in a .yaz that says which cameras it has.
const manifest = "yaz.yaml"

// jobSchema is in the $schema of a slayer job. A job names its set in
// another file, so its cameras are not in it.
const jobSchema = "/schemas/job-"

// seen refuses a scene that has no camera of this name, before slayer is
// asked to draw it. Where only slayer can tell, it says nothing.
func seen(name, camera string, raw []byte) error {
	cameras, known, err := camerasOf(name, raw)
	if err != nil {
		return fmt.Errorf("the scene cannot be read: %w", err)
	}
	if !known || slices.Contains(cameras, camera) {
		return nil
	}
	has := "it has none"
	if len(cameras) > 0 {
		has = "it has " + strings.Join(cameras, ", ")
	}
	return fmt.Errorf("%s has no camera named %s, and %s; name one so "+
		"under cameras, as the set in firehouse guide does",
		name, camera, has)
}

// camerasOf is the names of a scene's cameras, and whether they are known.
func camerasOf(name string, raw []byte) ([]string, bool, error) {
	var top map[string]any
	switch path.Ext(name) {
	case ".png":
		return nil, false, nil
	case ".yaz":
		inside, err := unpacked(raw)
		if err != nil {
			return nil, false, fmt.Errorf("%s: %w", name, err)
		}
		err = yamlfile.Read(manifest, inside, &top)
		return named(top), true, err
	}
	if err := yamlfile.Read(name, raw, &top); err != nil {
		return nil, false, err
	}
	schema, _ := top["$schema"].(string)
	scene, set := top["scene"].(map[string]any)
	return named(scene), set && !strings.Contains(schema, jobSchema), nil
}

// named is the names under cameras, in order.
func named(in map[string]any) []string {
	cameras, _ := in["cameras"].(map[string]any)
	return slices.Sorted(maps.Keys(cameras))
}

// unpacked is the manifest of a .yaz.
func unpacked(raw []byte) ([]byte, error) {
	pack, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, err
	}
	file, err := pack.Open(manifest)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }() // it was only read
	return io.ReadAll(file)
}
