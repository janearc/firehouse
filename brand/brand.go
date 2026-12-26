// Package brand is what a repository says of its own branding, and what
// its house adds: the banner's lettering, the ends of the readme, and the
// record of what was drawn. It draws no scenes and writes no files.
// Its layout is what the guide teaches.
package brand

// Where firehouse keeps its two files, from the top of a repository.
const (
	FilePath  = ".firehouse/firehouse.yaml"
	DrawnPath = ".firehouse/drawn.yaml"
)

// File is firehouse.yaml: what is a repository's own.
type File struct {
	House     string   `yaml:"house"`
	Name      string   `yaml:"name"`
	Tagline   []string `yaml:"tagline"`
	Tags      []string `yaml:"tags"`
	Scene     string   `yaml:"scene"`
	Camera    string   `yaml:"camera"`
	Lettering string   `yaml:"lettering"`
	Banner    string   `yaml:"banner"`
}

// House is what the repositories of one account share.
type House struct {
	Name    string // the account on github
	Panel   string // colours, as #rrggbb
	Title   string
	Tagline string
	Tags    string
	SignOff string // what the closing picture says, for who cannot see it
}

// Drawn is drawn.yaml: what a banner was made from, by sha256.
type Drawn struct {
	Scene  string `yaml:"scene"`
	Words  string `yaml:"words"`
	Banner string `yaml:"banner"`
	Slayer string `yaml:"slayer"` // which slayer drew it; never stale
}
