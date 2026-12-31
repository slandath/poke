package resources

import (
	"embed"
	"io/fs"
)

//go:embed views guides prep
var files embed.FS

var Views, _ = fs.Sub(files, "views")

// Guides holds the checked-in guide content (markdown) shipped with the app.
var Guides, _ = fs.Sub(files, "guides")

// Prep holds game prep's checked-in battle data, one folder per game
// (spec 12).
var Prep, _ = fs.Sub(files, "prep")
