package web

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"net/http"

	assets "summer27nychousing/web"
)

// Ship the installed extension from the same revision as its Inbox endpoint.
func extension(w http.ResponseWriter, r *http.Request) {
	files, err := fs.Sub(assets.Files, "chrome")
	if err != nil {
		failure(w, err)
		return
	}
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	if err = archive.AddFS(files); err != nil {
		failure(w, err)
		return
	}
	if err = archive.Close(); err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="NYC-Housing.zip"`)
	w.Write(data.Bytes())
}
