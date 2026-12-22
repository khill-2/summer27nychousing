package assets

import "embed"

//go:embed *.html *.css *.js *.json
var Files embed.FS
