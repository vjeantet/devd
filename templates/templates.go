// Package templates loads the embedded error and directory listing pages.
package templates

import (
	"embed"
	"html/template"
	"os"
	"strings"

	"github.com/dustin/go-humanize"
)

func bytes(size int64) string {
	return humanize.Bytes(uint64(size))
}

func fileType(f os.FileInfo) string {
	if f.IsDir() {
		return "dir"
	}
	if strings.HasPrefix(f.Name(), ".") {
		return "hidden"
	}
	return "file"
}

//go:embed *.html
var pages embed.FS

// Load parses the embedded pages and registers their formatting functions.
func Load() (*template.Template, error) {
	return template.New("").Funcs(template.FuncMap{
		"bytes":    bytes,
		"reltime":  humanize.Time,
		"fileType": fileType,
	}).ParseFS(pages, "*.html")
}

// MustLoad parses the embedded pages and panics if they cannot be loaded.
func MustLoad() *template.Template {
	pages, err := Load()
	if err != nil {
		panic(err)
	}
	return pages
}
