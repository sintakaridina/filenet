//go:build ignore

package main

import (
	"image/png"
	"os"
	"path/filepath"

	"github.com/network-drive/network-drive/internal/icon"
)

func main() {
	img := icon.RenderIconForExport(256)
	_ = os.MkdirAll("assets", 0o755)
	_ = os.MkdirAll(filepath.Join("internal", "icon"), 0o755)

	for _, path := range []string{
		"internal/icon/icon.png",
		"assets/filenet.png",
	} {
		f, err := os.Create(path)
		if err != nil {
			panic(err)
		}
		if err := png.Encode(f, img); err != nil {
			panic(err)
		}
		f.Close()
	}

	if err := os.WriteFile("assets/filenet.ico", icon.ICOFromImage(img), 0o644); err != nil {
		panic(err)
	}
}
