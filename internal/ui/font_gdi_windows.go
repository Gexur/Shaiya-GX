//go:build windows

package ui

import (
	"strings"
	"unsafe"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/sys/windows"
)

var (
	gdi32DLL                    = windows.NewLazySystemDLL("gdi32.dll")
	procAddFontMemResourceEx    = gdi32DLL.NewProc("AddFontMemResourceEx")
	procRemoveFontMemResourceEx = gdi32DLL.NewProc("RemoveFontMemResourceEx")
	procCreateCompatibleDC      = gdi32DLL.NewProc("CreateCompatibleDC")
	procDeleteDC                = gdi32DLL.NewProc("DeleteDC")
	procCreateFontIndirectW     = gdi32DLL.NewProc("CreateFontIndirectW")
	procSelectObject            = gdi32DLL.NewProc("SelectObject")
	procDeleteObject            = gdi32DLL.NewProc("DeleteObject")
	procGetTextMetricsW         = gdi32DLL.NewProc("GetTextMetricsW")
	procGetGlyphOutlineW        = gdi32DLL.NewProc("GetGlyphOutlineW")
	procGetFontData             = gdi32DLL.NewProc("GetFontData")
)

const gdiError = ^uintptr(0)

type logFontW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

type textMetricW struct {
	Height           int32
	Ascent           int32
	Descent          int32
	InternalLeading  int32
	ExternalLeading  int32
	AveCharWidth     int32
	MaxCharWidth     int32
	Weight           int32
	Overhang         int32
	DigitizedAspectX int32
	DigitizedAspectY int32
	FirstChar        uint16
	LastChar         uint16
	DefaultChar      uint16
	BreakChar        uint16
	Italic           byte
	Underlined       byte
	StruckOut        byte
	PitchAndFamily   byte
	CharSet          byte
}

type glyphMetrics struct {
	BlackBoxX    uint32
	BlackBoxY    uint32
	GlyphOriginX int32
	GlyphOriginY int32
	CellIncX     int16
	CellIncY     int16
}

type mat2 struct {
	eM11, eM12, eM21, eM22 uint32
}

func openGDIFont(faceName string, height, weight int32) (hdc uintptr, closeFont func(), ok bool) {
	hdc, _, _ = procCreateCompatibleDC.Call(0)
	if hdc == 0 {
		return 0, nil, false
	}
	lf := logFontW{
		Height:  height,
		Weight:  weight,
		CharSet: 1, // DEFAULT_CHARSET
		Quality: 4, // ANTIALIASED_QUALITY (0x00673c56)
	}
	utf16, err := windows.UTF16FromString(faceName)
	if err != nil {
		procDeleteDC.Call(hdc)
		return 0, nil, false
	}
	copy(lf.FaceName[:], utf16)
	lf.FaceName[len(lf.FaceName)-1] = 0

	hfont, _, _ := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	if hfont == 0 {
		procDeleteDC.Call(hdc)
		return 0, nil, false
	}
	oldFont, _, _ := procSelectObject.Call(hdc, hfont)
	return hdc, func() {
		procSelectObject.Call(hdc, oldFont)
		procDeleteObject.Call(hfont)
		procDeleteDC.Call(hdc)
	}, true
}

func loadGDIFontData(faceName string, weight int32) ([]byte, bool) {
	hdc, closeFont, ok := openGDIFont(faceName, 15, weight)
	if !ok {
		return nil, false
	}
	defer closeFont()

	size, _, _ := procGetFontData.Call(hdc, 0, 0, 0, 0)
	if size == 0 || size == gdiError || size == 0xffffffff {
		return nil, false
	}
	buf := make([]byte, size)
	ret, _, _ := procGetFontData.Call(hdc, 0, 0, uintptr(unsafe.Pointer(&buf[0])), size)
	if ret != size {
		return nil, false
	}
	return buf, true
}

// loadSystemArialFont selects Windows's installed Arial via GDI CreateFontIndirectW
// (matching Game.exe 0x00576653 / 0x00673c56) and reads its TTF bytes via GetFontData.
func loadSystemArialFont() (regular, bold []byte, ok bool) {
	regular, ok = loadGDIFontData("Arial", 400)
	if !ok {
		return nil, nil, false
	}
	bold, _ = loadGDIFontData("Arial", 700)
	return regular, bold, true
}

// rasterizeGDIFont renders Latin-1 glyphs via Windows GDI GetGlyphOutlineW(GGO_GRAY8_BITMAP)
// using an in-memory font resource, matching D3DXFont metrics and antialiasing.
func rasterizeGDIFont(data []byte, cellHeight int, pixelSize bool) (glyphs [256]glyph, alpha []byte, height, ascent int, emSize float32, ok bool) {
	if len(data) == 0 || cellHeight <= 0 {
		return glyphs, nil, 0, 0, 0, false
	}
	ft, err := sfnt.Parse(data)
	if err != nil {
		return glyphs, nil, 0, 0, 0, false
	}
	family, err := ft.Name(nil, sfnt.NameIDFamily)
	if err != nil || family == "" {
		return glyphs, nil, 0, 0, 0, false
	}
	weight := int32(400)
	if sub, err := ft.Name(nil, sfnt.NameIDSubfamily); err == nil && strings.Contains(strings.ToLower(sub), "bold") {
		weight = 700
	}

	var numFonts uint32
	memHandle, _, _ := procAddFontMemResourceEx.Call(
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
		0,
		uintptr(unsafe.Pointer(&numFonts)),
	)
	if memHandle == 0 {
		return glyphs, nil, 0, 0, 0, false
	}
	defer procRemoveFontMemResourceEx.Call(memHandle)

	lfHeight := int32(cellHeight)
	if pixelSize {
		lfHeight = -lfHeight
	}
	hdc, closeFont, ok := openGDIFont(family, lfHeight, weight)
	if !ok {
		return glyphs, nil, 0, 0, 0, false
	}
	defer closeFont()

	var tm textMetricW
	if tmOK, _, _ := procGetTextMetricsW.Call(hdc, uintptr(unsafe.Pointer(&tm))); tmOK == 0 {
		return glyphs, nil, 0, 0, 0, false
	}
	height = int(tm.Height)
	ascent = int(tm.Ascent)
	emSize = float32(max(1, int(tm.Height-tm.InternalLeading)))

	const aw, ah = 512, 512
	const glyphRows = ah / 2
	const ggoGray8Bitmap = 6

	alpha = make([]byte, aw*ah)
	identity := mat2{eM11: 0x00010000, eM22: 0x00010000}
	px, py, rowH := 1, 1, 0

	for c := 32; c < 256; c++ {
		var gm glyphMetrics
		bufSize, _, _ := procGetGlyphOutlineW.Call(
			hdc, uintptr(c), ggoGray8Bitmap,
			uintptr(unsafe.Pointer(&gm)), 0, 0, uintptr(unsafe.Pointer(&identity)),
		)
		if bufSize == gdiError {
			continue
		}
		g := glyph{
			adv: int(gm.CellIncX),
			w:   int(gm.BlackBoxX),
			h:   int(gm.BlackBoxY),
			ox:  int(gm.GlyphOriginX),
			oy:  ascent - int(gm.GlyphOriginY),
		}
		if bufSize > 0 && g.w > 0 && g.h > 0 {
			buf := make([]byte, bufSize)
			ret, _, _ := procGetGlyphOutlineW.Call(
				hdc, uintptr(c), ggoGray8Bitmap,
				uintptr(unsafe.Pointer(&gm)), bufSize, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&identity)),
			)
			if ret != gdiError {
				if px+g.w+1 > aw {
					px, py, rowH = 1, py+rowH+1, 0
				}
				if py+g.h+1 > glyphRows {
					return glyphs, nil, 0, 0, 0, false
				}
				stride := (g.w + 3) &^ 3
				for row := range g.h {
					srcOff := row * stride
					dstOff := (py+row)*aw + px
					if srcOff+g.w > len(buf) {
						break
					}
					for col := range g.w {
						v := min(int(buf[srcOff+col]), 64)
						alpha[dstOff+col] = byte((v*255 + 32) / 64)
					}
				}
				g.x, g.y = px, py
				px += g.w + 1
				rowH = max(rowH, g.h)
			}
		}
		glyphs[c] = g
	}
	return glyphs, alpha, height, ascent, emSize, true
}
