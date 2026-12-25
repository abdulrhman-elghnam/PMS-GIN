package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/boxesandglue/boxesandglue/backend/bag"
	"github.com/boxesandglue/boxesandglue/backend/document"
	"github.com/boxesandglue/boxesandglue/backend/node"
	"github.com/boxesandglue/boxesandglue/frontend"
)

//go:embed font/Rubik-Regular.ttf
var regular []byte

//go:embed font/Rubik-SemiBold.ttf
var semiBold []byte

const (
	paperWidth  = 210.0
	paperHeight = 297.0
	margin      = 15.0
	gap         = 3.0
)

type PDF struct{ cache Cache }

type Report struct {
	Title       string
	Subtitle    string
	Heads       []string
	Widths      []float64
	Sections    []ReportSection
	RightToLeft bool
}

type ReportSection struct {
	Title string
	Count string
	Rows  [][]string
}

func NewPDF(cache Cache) PDF { return PDF{cache} }

func (p PDF) Create(ctx context.Context, report Report) ([]byte, error) {
	content, err := json.Marshal(report)
	if err != nil {
		return nil, err
	}
	return p.cache.Remember(ctx, fmt.Sprintf("pdf:%x", sha256.Sum256(content)), time.Hour, func() ([]byte, error) { return draw(report) })
}

func draw(report Report) ([]byte, error) {
	var out bytes.Buffer
	file, err := frontend.NewForWriter(&out)
	if err != nil {
		return nil, err
	}
	file.Doc.Title = report.Title
	file.Doc.DefaultPageWidth, file.Doc.DefaultPageHeight = length(paperWidth), length(paperHeight)

	font := file.NewFontFamily("Rubik")
	if err := font.AddMember(&frontend.FontSource{Data: regular}, frontend.FontWeight400, frontend.FontStyleNormal); err != nil {
		return nil, err
	}
	if err := font.AddMember(&frontend.FontSource{Data: semiBold}, frontend.FontWeight600, frontend.FontStyleNormal); err != nil {
		return nil, err
	}

	p := printer{Report: report, file: file, font: font}
	p.print()
	if p.err != nil {
		return nil, p.err
	}
	if err := file.Finish(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

type look struct {
	size          float64
	weight        frontend.FontWeight
	color         string
	followsReport bool
}

var (
	titleLook   = look{20, frontend.FontWeight600, "#14211c", true}
	sectionLook = look{12, frontend.FontWeight600, "#14211c", true}
	headLook    = look{8, frontend.FontWeight600, "#66756e", true}
	textLook    = look{9.5, frontend.FontWeight400, "#14211c", false}
	quietLook   = look{9.5, frontend.FontWeight400, "#66756e", true}
)

type row struct {
	cells  []*node.VList
	widths []float64
	height float64
}

type printer struct {
	Report
	file  *frontend.Document
	font  *frontend.FontFamily
	pages []*document.Page
	top   float64
	err   error
}

func (p *printer) print() {
	p.turn()
	p.place(p.line(isolate(p.Title), titleLook), 0)
	p.place(p.line(p.Subtitle, quietLook), 1)
	for _, section := range p.Sections {
		title := p.line(isolate(section.Title)+" · "+section.Count, sectionLook)
		if len(section.Rows) == 0 {
			p.keep(title.height + 9)
			p.place(title, 9)
		}
		for i, texts := range section.Rows {
			cells := p.row(texts, p.Widths, textLook)
			if i == 0 {
				p.keep(title.height + cells.height + 24)
				p.place(title, 9)
				p.head()
			} else if p.keep(cells.height + 4) {
				p.head()
			}
			p.place(cells, 2.4)
			p.rule()
		}
	}
	for i, page := range p.pages {
		page.OutputAt(length(margin), length(margin-4), p.text(fmt.Sprintf("%d / %d", i+1, len(p.pages)), paperWidth-2*margin, headLook))
		page.Shipout()
	}
}

func (p *printer) head() {
	p.place(p.row(p.Heads, p.Widths, headLook), 3)
	p.rule()
}

func (p *printer) turn() { p.pages, p.top = append(p.pages, p.file.Doc.NewPage()), margin }

func (p *printer) keep(height float64) (turned bool) {
	if p.top+height <= paperHeight-margin {
		return false
	}
	p.turn()
	return true
}

func (p *printer) line(text string, look look) row {
	return p.row([]string{text}, []float64{paperWidth - 2*margin + gap}, look)
}

func (p *printer) row(texts []string, widths []float64, look look) row {
	built := row{widths: widths}
	for i, text := range texts {
		cell := p.text(text, widths[i]-gap, look)
		built.cells = append(built.cells, cell)
		built.height = max(built.height, (cell.Height+cell.Depth).ToPT()*25.4/72)
	}
	return built
}

func (p *printer) text(text string, width float64, look look) *node.VList {
	box, widest := p.format(text, width, look)
	if widest > length(width) {
		box, _ = p.format(splitLongWords(text), width, look)
	}
	return box
}

func (p *printer) format(text string, width float64, look look) (box *node.VList, widest bag.ScaledPoint) {
	if p.err != nil || strings.TrimSpace(text) == "" {
		return node.NewVList(), 0
	}
	paragraph := frontend.NewText()
	paragraph.Items = append(paragraph.Items, text)
	paragraph.Settings[frontend.SettingFontFamily] = p.font
	paragraph.Settings[frontend.SettingFontWeight] = look.weight
	paragraph.Settings[frontend.SettingSize] = bag.ScaledPointFromFloat(look.size)
	paragraph.Settings[frontend.SettingLeading] = bag.ScaledPointFromFloat(look.size * 1.4)
	paragraph.Settings[frontend.SettingColor] = look.color
	paragraph.Settings[frontend.SettingHyphenPenalty] = 10000
	align, direction := frontend.HAlignLeft, frontend.DirectionLTR
	if p.RightToLeft {
		align, direction = frontend.HAlignRight, frontend.DirectionRTL
	}
	paragraph.Settings[frontend.SettingHAlign] = align
	if look.followsReport {
		paragraph.Settings[frontend.SettingDirection] = direction
	}
	box, info, err := p.file.FormatParagraph(paragraph, length(width))
	if err != nil {
		p.err = err
		return node.NewVList(), 0
	}
	return box, slices.Max(append(info.Widths, 0))
}

func (p *printer) place(built row, space float64) {
	p.top += space
	left := margin
	for i, cell := range built.cells {
		x := left
		if p.RightToLeft {
			x = paperWidth - left - built.widths[i] + gap
		}
		p.output(cell, x)
		left += built.widths[i]
	}
	p.top += built.height
}

func (p *printer) rule() {
	p.top += 1.6
	rule := node.NewRule()
	rule.Pre = "0.85 0.88 0.86 rg"
	rule.Width, rule.Height = length(paperWidth-2*margin), length(0.2)
	p.output(node.Vpack(rule), margin)
}

func (p *printer) output(box *node.VList, x float64) {
	p.pages[len(p.pages)-1].OutputAt(length(x), length(paperHeight-p.top), box)
}

func length(millimetres float64) bag.ScaledPoint {
	return bag.ScaledPointFromFloat(millimetres * 72 / 25.4)
}

func isolate(name string) string { return "\u2068" + name + "\u2069" }

func splitLongWords(text string) string {
	words := strings.Fields(text)
	for i, word := range words {
		if utf8.RuneCountInString(word) > 12 {
			words[i] = strings.Join(strings.Split(word, ""), "​")
		}
	}
	return strings.Join(words, " ")
}
