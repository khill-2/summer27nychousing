package assets

import "embed"

//go:embed *.html *.css *.js *.json *.png
var Files embed.FS
