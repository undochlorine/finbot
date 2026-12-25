package webui

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

func FS() (fs.FS, error) {
	static, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, fmt.Errorf("web ui: %w", err)
	}
	f, err := static.Open("index.html")
	if err != nil {
		return nil, fmt.Errorf("web ui index: %w", err)
	}
	if err := f.Close(); err != nil {
		return nil, fmt.Errorf("web ui index: %w", err)
	}
	return static, nil
}
