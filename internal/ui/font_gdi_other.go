//go:build !windows

package ui

func loadSystemArialFont() (regular, bold []byte, ok bool) {
	return nil, nil, false
}

func rasterizeGDIFont(data []byte, cellHeight int, pixelSize bool) (glyphs [256]glyph, alpha []byte, height, ascent int, emSize float32, ok bool) {
	return glyphs, nil, 0, 0, 0, false
}
