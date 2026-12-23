package assets

import "embed"

//go:embed *.html *.css *.js *.json *.png chrome/*
var Files embed.FS
