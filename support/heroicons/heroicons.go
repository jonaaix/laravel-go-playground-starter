package heroicons

import (
	"embed"
	"strings"
)

//go:embed svg
var files embed.FS

func Markup(name string) string {
	markup, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(markup))
}
