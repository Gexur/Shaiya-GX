package app

import (
	"fmt"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type tooltipExtras struct {
	// Second line under the name, in the name's colour.
	subtitle     string
	maxOJ        uint16
	maxOJStats   uint8
	forgeInfo    string
	material     *sdata.Item
	effects      []tooltipItemEffect
	immunities   []tooltipItemEffect
	effectChance bool
	// Headings come from SysMsg (the app fills them in).
	effectsLabel, immuneLabel string
}

type tooltipItemEffect struct {
	sdata.Skill
	fallback *sdata.Item
}

func (e tooltipItemEffect) icon() (string, ui.UV, bool) {
	if file, uv, ok := ui.SkillIcon(e.Icon); ok || e.fallback == nil {
		return file, uv, ok
	}
	return ui.ItemIcon(e.fallback.Type, e.fallback.Icon)
}

type tooltipSocket struct {
	definition *sdata.Item
	inactive   bool
}
type tooltipRun struct {
	text     string
	color    [4]float32
	x, y     int
	shadow   bool
	emphasis bool
}
type tooltipLayout struct {
	runs                 []tooltipRun
	height, socketY      int
	materialX, materialY int
	effectIcons          [][2]int
}

func wrapTooltip(f *ui.Font, text string, color [4]float32) [][]tooltipGlyph {
	var lines [][]tooltipGlyph
	for _, paragraph := range strings.Split(text, "\n") {
		glyphs := tooltipGlyphs(paragraph, color)
		if len(glyphs) == 0 {
			lines = append(lines, nil)
			continue
		}
		for len(glyphs) > 0 {
			pixels, cut, space := 0, 0, -1
			for cut < len(glyphs) {
				advance := f.Width(string(glyphs[cut].char))
				if cut > 0 && pixels+advance > 185 {
					break
				}
				if glyphs[cut].char == ' ' {
					space = cut
				}
				pixels += advance
				cut++
			}
			if cut < len(glyphs) && space > 0 {
				cut = space
			}
			lines = append(lines, glyphs[:cut])
			glyphs = glyphs[cut:]
			for len(glyphs) > 0 && glyphs[0].char == ' ' {
				glyphs = glyphs[1:]
			}
		}
	}
	return lines
}

// The two Phoenix classes have distinct block spacing, not a single list of
// evenly spaced rows. Height is measured with the actual reference font.
func layoutTooltip(f *ui.Font, rows []itemDetailLine, item bool, description string, sockets int, extras ...tooltipExtras) tooltipLayout {
	return layoutTooltipWithHeading(f, f, rows, item, description, sockets, extras...)
}

func layoutTooltipWithHeading(f, heading *ui.Font, rows []itemDetailLine, item bool, description string, sockets int, extras ...tooltipExtras) tooltipLayout {
	return layoutTooltipPriced(f, heading, rows, item, description, sockets, 0, extras...)
}

func layoutTooltipPriced(f, heading *ui.Font, rows []itemDetailLine, item bool, description string, sockets, priceRow int, extras ...tooltipExtras) tooltipLayout {
	layout := tooltipLayout{}
	block := func(text string, color [4]float32, y int, shadow, emphasis bool) (height, lines int) {
		face := f
		if emphasis {
			face = heading
		}
		wrapped := wrapTooltip(face, text, color)
		for i, line := range wrapped {
			x := 10
			for start := 0; start < len(line); {
				end := start + 1
				for end < len(line) && line[end].color == line[start].color {
					end++
				}
				var text strings.Builder
				for _, g := range line[start:end] {
					text.WriteRune(g.char)
				}
				value := text.String()
				layout.runs = append(layout.runs, tooltipRun{value, line[start].color, x, y + i*15, shadow, emphasis})
				x += face.Width(value)
				start = end
			}
		}
		return face.Height + max(0, len(wrapped)-1)*15, len(wrapped)
	}
	if len(rows) == 0 {
		return layout
	}
	height, _ := block(rows[0].text, rows[0].color, 10, false, true)
	y := 10 + height + 5
	if item && len(extras) > 0 && extras[0].subtitle != "" {
		line := max(25, y)
		_, n := block(extras[0].subtitle, rows[0].color, line, false, false)
		y = line + n*15
	}
	if item {
		y = max(40, y)
		for i, row := range rows[1:] {
			if priceRow > 0 && i+1 == priceRow {
				y += 5
			}
			_, count := block(row.text, row.color, y, strings.Contains(row.text, "{r}"), false)
			y += max(15, count*15)
		}
	} else if len(rows) > 1 {
		y = 30 // 0x4a21e0: rows 20px under the title, description 5px below
		for _, row := range rows[1:] {
			_, n := block(row.text, row.color, y, false, false)
			y += n * 15
		}
		y += 5
	}
	if description != "" {
		if item {
			y += 10
			if priceRow > 0 {
				y -= 5 // the price block already took half of the gap
			}
		}
		_, n := block(description, white, y, false, false)
		y += n * 15
	}
	// Native order: properties, description, sockets. GX rows follow.
	layout.socketY = y + 3
	if item && sockets > 0 {
		y += 24
	}
	if item && len(extras) > 0 {
		e := extras[0]
		addEffects := func(label string, skills []tooltipItemEffect, showChance bool) {
			if len(skills) == 0 {
				return
			}
			y += 5
			block(label, [4]float32{.75, .75, .75, 1}, y+3, false, false)
			x := 16 + f.Width(label)
			for _, skill := range skills {
				chance := ""
				width := 18
				if showChance && skill.Effect == 3 && skill.SuccessType >= 1 && skill.SuccessType <= 3 {
					chance = fmt.Sprintf("(%d%%)", skill.SuccessValue)
					width = 22 + f.Width(chance)
				}
				if x+width > 198 {
					x = 10
					y += 22
				}
				layout.effectIcons = append(layout.effectIcons, [2]int{x, y})
				if chance != "" {
					layout.runs = append(layout.runs, tooltipRun{chance, white, x + 22, y + 3, false, false})
				}
				x += width + 6
			}
			y += 22
		}
		addEffects(e.effectsLabel, e.effects, e.effectChance)
		addEffects(e.immuneLabel, e.immunities, false)
		if e.maxOJ > 0 {
			y += 5
			_, n := block(fmt.Sprintf("Max OJ %d/%d (%d stats)", e.maxOJ, e.maxOJ*100, e.maxOJStats), [4]float32{.6, 1, .6, 1}, y, false, false)
			y += max(15, n*15)
		}
		if e.forgeInfo != "" {
			y += 5
			_, n := block(e.forgeInfo, [4]float32{.6, 1, .6, 1}, y, false, false)
			y += max(15, n*15)
		}
		if e.material != nil {
			y += 5
			prefix := "Enchant: "
			layout.materialX, layout.materialY = 10+f.Width(prefix), y
			gap := " "
			for f.Width(gap) < 16 && len(gap) < 16 {
				gap += " "
			}
			_, n := block(prefix+gap+e.material.Name, white, y, false, false)
			y += max(15, n*15)
		}
	}
	layout.height = y + 14 // body padding plus the two 4px TipBox edges
	return layout
}
