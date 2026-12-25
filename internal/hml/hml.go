// Package hml reads and writes the HWPML 2.91 subset that rhwp imports and exports.
package hml

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"hwpx-workspace/internal/config"
	"hwpx-workspace/internal/docmodel"
)

// Write serializes a document as HWPML for `rhwp export-hwpx`.
func Write(doc docmodel.Document, profile config.HMLProfile) ([]byte, error) {
	if strings.TrimSpace(profile.Version) == "" {
		return nil, fmt.Errorf("hml version is required")
	}
	effProfile := mergePageProfile(profile, doc.Page)
	shapes := collectShapes(doc, effProfile)
	fills := collectBorderFills(doc)

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="no" ?>`)
	fmt.Fprintf(&b, `<HWPML Style="embed" SubVersion="%s" Version="%s">`, xmlEscape(effProfile.SubVersion), xmlEscape(effProfile.Version))
	b.WriteString(`<HEAD SecCnt="1"><DOCSUMMARY>`)
	fmt.Fprintf(&b, `<TITLE>%s</TITLE>`, xmlEscape(doc.Title))
	b.WriteString(`</DOCSUMMARY><DOCSETTING><BEGINNUMBER Endnote="1" Equation="1" Footnote="1" Page="1" Picture="1" Table="1"/></DOCSETTING><MAPPINGTABLE>`)
	writeFonts(&b, effProfile)
	writeBorderFills(&b, fills)
	writeCharShapes(&b, shapes, effProfile)
	b.WriteString(`<TABDEFLIST Count="1"><TABDEF AutoTabLeft="false" AutoTabRight="false" Id="0"/></TABDEFLIST>`)
	writeParaShapes(&b, effProfile)
	fmt.Fprintf(&b, `<STYLELIST Count="1"><STYLE CharShape="0" EngName="Normal" Id="0" LangId="%s" LockForm="0" Name="바탕글" NextStyle="0" ParaShape="0" Type="Para"/></STYLELIST>`, xmlEscape(effProfile.LangID))
	b.WriteString(`</MAPPINGTABLE></HEAD><BODY><SECTION Id="0">`)
	if len(doc.Blocks) == 0 {
		doc.Blocks = []docmodel.Block{{Paragraph: &docmodel.Paragraph{Align: docmodel.AlignLeft}}}
	}
	for i, block := range doc.Blocks {
		switch {
		case block.Paragraph != nil:
			writeParagraph(&b, block.Paragraph, shapes, effProfile, doc.Page, i == 0, nil)
		case block.Table != nil:
			writeTable(&b, block.Table, shapes, fills, effProfile, doc.Page, i == 0)
		}
	}
	b.WriteString(`</SECTION></BODY></HWPML>`)
	return []byte(b.String()), nil
}

// Read parses page setup, paragraphs, character emphasis, and tables from HWPML.
func Read(data []byte) (docmodel.Document, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		return input, nil
	}
	var doc docmodel.Document
	charBold := map[string]bool{}
	charItalic := map[string]bool{}
	charUnderline := map[string]bool{}
	charHeight := map[string]int{}
	paraAlign := map[string]docmodel.Align{}
	borderFillColor := map[string]string{}

	var (
		inCharShape    bool
		charShapeID    string
		inParaShape    bool
		paraShapeID    string
		paraAlignVal   string
		inBorderFill   bool
		borderFillID   string
		currentShape   string
		inChar         bool
		charBuf        strings.Builder
		inCell         int
		paragraph      *docmodel.Paragraph
		paraRef        string
		table          *docmodel.Table
		inTableShape   bool
		currentRow     *docmodel.TableRow
		currentCell    *docmodel.Cell
		currentColAddr int
		colWidths      map[int]int
		cellParas      []docmodel.Paragraph
	)
	flushChar := func() {
		if paragraph == nil {
			paragraph = &docmodel.Paragraph{Align: docmodel.AlignLeft}
		}
		text := charBuf.String()
		charBuf.Reset()
		if text == "" {
			return
		}
		paragraph.Runs = append(paragraph.Runs, docmodel.Run{
			Text:      text,
			Bold:      charBold[currentShape],
			Italic:    charItalic[currentShape],
			Underline: charUnderline[currentShape],
			FontSize:  charHeight[currentShape],
		})
	}
	finishParagraph := func() {
		flushChar()
		if paragraph == nil {
			return
		}
		if align, ok := paraAlign[paraRef]; ok {
			paragraph.Align = align
		}
		if inCell > 0 {
			cellParas = append(cellParas, *paragraph)
		} else if paragraph.PageBreak || strings.TrimSpace(docmodel.Document{Blocks: []docmodel.Block{{Paragraph: paragraph}}}.PlainText()) != "" || len(paragraph.Runs) > 0 {
			copied := *paragraph
			doc.Blocks = append(doc.Blocks, docmodel.Block{Paragraph: &copied})
		}
		paragraph = nil
		paraRef = ""
	}

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return docmodel.Document{}, fmt.Errorf("parse hml: %w", err)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "TITLE":
				var title string
				if err := dec.DecodeElement(&title, &el); err != nil {
					return docmodel.Document{}, err
				}
				doc.Title = strings.TrimSpace(title)
			case "PAGEDEF":
				if doc.Page == nil {
					doc.Page = &docmodel.PageSetup{}
				}
				if w := parseIntAttr(el, "Width"); w > 0 {
					doc.Page.Width = w
				}
				if h := parseIntAttr(el, "Height"); h > 0 {
					doc.Page.Height = h
				}
				ls := strings.ToLower(attr(el, "Landscape"))
				doc.Page.Landscape = ls == "1" || ls == "true"
			case "PAGEMARGIN":
				if doc.Page == nil {
					doc.Page = &docmodel.PageSetup{}
				}
				doc.Page.MarginTop = parseIntAttr(el, "Top")
				doc.Page.MarginBottom = parseIntAttr(el, "Bottom")
				doc.Page.MarginLeft = parseIntAttr(el, "Left")
				doc.Page.MarginRight = parseIntAttr(el, "Right")
				doc.Page.MarginHeader = parseIntAttr(el, "Header")
				doc.Page.MarginFooter = parseIntAttr(el, "Footer")
			case "BORDERFILL":
				inBorderFill = true
				borderFillID = attr(el, "Id")
			case "WINDOWBRUSH":
				if inBorderFill {
					if hex := parseHMLColor(attr(el, "FaceColor")); hex != "" {
						borderFillColor[borderFillID] = hex
					}
				}
			case "CHARSHAPE":
				inCharShape = true
				charShapeID = attr(el, "Id")
				if h := parseIntAttr(el, "Height"); h > 0 {
					charHeight[charShapeID] = h
				}
			case "BOLD":
				if inCharShape {
					charBold[charShapeID] = true
				}
			case "ITALIC":
				if inCharShape {
					charItalic[charShapeID] = true
				}
			case "UNDERLINE":
				if inCharShape && !strings.EqualFold(attr(el, "Type"), "None") {
					charUnderline[charShapeID] = true
				}
			case "PARASHAPE":
				inParaShape = true
				paraShapeID = attr(el, "Id")
				paraAlignVal = attr(el, "Align")
			case "P":
				finishParagraph()
				paragraph = &docmodel.Paragraph{
					Align:     docmodel.AlignLeft,
					PageBreak: strings.EqualFold(attr(el, "PageBreak"), "true"),
				}
				paraRef = attr(el, "ParaShape")
				if align, ok := paraAlign[paraRef]; ok {
					paragraph.Align = align
				}
			case "TEXT":
				flushChar()
				currentShape = attr(el, "CharShape")
			case "CHAR":
				inChar = true
			case "TABLE":
				finishParagraph()
				table = &docmodel.Table{}
				colWidths = map[int]int{}
			case "SHAPEOBJECT":
				if table != nil && inCell == 0 {
					inTableShape = true
				}
			case "SIZE":
				if inTableShape && table != nil {
					if w := parseIntAttr(el, "Width"); w > 0 {
						table.Width = w
					}
				}
			case "ROW":
				currentRow = &docmodel.TableRow{}
			case "CELL":
				inCell++
				cellParas = nil
				cs := parseIntAttr(el, "ColSpan")
				if cs < 1 {
					cs = 1
				}
				rs := parseIntAttr(el, "RowSpan")
				if rs < 1 {
					rs = 1
				}
				w := parseIntAttr(el, "Width")
				h := parseIntAttr(el, "Height")
				currentColAddr = parseIntAttr(el, "ColAddr")
				if cs == 1 && w > 0 {
					if _, exists := colWidths[currentColAddr]; !exists {
						colWidths[currentColAddr] = w
					}
				}
				currentCell = &docmodel.Cell{
					ColSpan:   cs,
					RowSpan:   rs,
					Width:     w,
					Height:    h,
					FillColor: borderFillColor[attr(el, "BorderFill")],
				}
			case "PARALIST":
				if inCell > 0 && currentCell != nil {
					currentCell.VAlign = mapVAlign(attr(el, "VertAlign"))
				}
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "BORDERFILL":
				inBorderFill = false
			case "CHARSHAPE":
				inCharShape = false
			case "PARASHAPE":
				paraAlign[paraShapeID] = mapAlign(paraAlignVal)
				inParaShape = false
			case "CHAR":
				inChar = false
			case "P":
				finishParagraph()
			case "SHAPEOBJECT":
				inTableShape = false
			case "CELL":
				inCell--
				if currentCell != nil && currentRow != nil {
					if len(cellParas) == 0 {
						cellParas = []docmodel.Paragraph{{Align: docmodel.AlignLeft}}
					}
					currentCell.Paragraphs = cellParas
					if currentCell.Height > currentRow.Height && currentCell.RowSpan == 1 {
						currentRow.Height = currentCell.Height
					}
					currentRow.Cells = append(currentRow.Cells, *currentCell)
				}
				currentCell = nil
				cellParas = nil
			case "ROW":
				if table != nil && currentRow != nil {
					table.Rows = append(table.Rows, *currentRow)
				}
				currentRow = nil
			case "TABLE":
				if table != nil {
					if len(colWidths) > 0 {
						maxCol := 0
						for idx := range colWidths {
							if idx > maxCol {
								maxCol = idx
							}
						}
						table.ColWidths = make([]int, maxCol+1)
						for idx, w := range colWidths {
							table.ColWidths[idx] = w
						}
					}
					doc.Blocks = append(doc.Blocks, docmodel.Block{Table: table})
				}
				table = nil
				colWidths = nil
			}
		case xml.CharData:
			if inChar {
				charBuf.Write([]byte(el))
			}
		default:
			_ = inParaShape
		}
	}
	finishParagraph()
	return doc, nil
}

func mergePageProfile(profile config.HMLProfile, page *docmodel.PageSetup) config.HMLProfile {
	if page == nil {
		return profile
	}
	if page.Width > 0 {
		profile.PageWidth = page.Width
	}
	if page.Height > 0 {
		profile.PageHeight = page.Height
	}
	if page.MarginTop > 0 {
		profile.MarginTop = page.MarginTop
	}
	if page.MarginBottom > 0 {
		profile.MarginBottom = page.MarginBottom
	}
	if page.MarginLeft > 0 {
		profile.MarginLeft = page.MarginLeft
	}
	if page.MarginRight > 0 {
		profile.MarginRight = page.MarginRight
	}
	if page.MarginHeader > 0 {
		profile.MarginHeader = page.MarginHeader
	}
	if page.MarginFooter > 0 {
		profile.MarginFooter = page.MarginFooter
	}
	return profile
}

type borderFillTable struct {
	colors []string // index 0 -> BorderFill Id 3, etc.
	index  map[string]int
}

func collectBorderFills(doc docmodel.Document) borderFillTable {
	ft := borderFillTable{index: map[string]int{}}
	for _, block := range doc.Blocks {
		if block.Table == nil {
			continue
		}
		for _, row := range block.Table.Rows {
			for _, cell := range row.Cells {
				c := normalizeHexColor(cell.FillColor)
				if c == "" {
					continue
				}
				if _, ok := ft.index[c]; !ok {
					id := 3 + len(ft.colors)
					ft.colors = append(ft.colors, c)
					ft.index[c] = id
				}
			}
		}
	}
	return ft
}

func (ft borderFillTable) idFor(hex string) int {
	if id, ok := ft.index[normalizeHexColor(hex)]; ok {
		return id
	}
	return 2
}

type shapeKey struct {
	bold, italic, underline bool
	height                  int
}

type shapeTable struct {
	order []shapeKey
	index map[shapeKey]int
}

func collectShapes(doc docmodel.Document, profile config.HMLProfile) shapeTable {
	table := shapeTable{index: map[shapeKey]int{}}
	var visit func(p docmodel.Paragraph)
	visit = func(p docmodel.Paragraph) {
		if len(p.Runs) == 0 {
			table.id(shapeKey{height: heightFor(p.Heading, profile)})
			return
		}
		for _, run := range p.Runs {
			h := run.FontSize
			if h <= 0 {
				h = heightFor(p.Heading, profile)
			}
			table.id(shapeKey{
				bold:      run.Bold || p.Heading > 0,
				italic:    run.Italic,
				underline: run.Underline,
				height:    h,
			})
		}
	}
	for _, block := range doc.Blocks {
		if block.Paragraph != nil {
			visit(*block.Paragraph)
		}
		if block.Table != nil {
			for _, row := range block.Table.Rows {
				for _, cell := range row.Cells {
					for _, para := range cell.Paragraphs {
						visit(para)
					}
				}
			}
		}
	}
	if len(table.order) == 0 {
		table.id(shapeKey{height: profile.CharHeight})
	}
	return table
}

func (t *shapeTable) id(key shapeKey) int {
	if id, ok := t.index[key]; ok {
		return id
	}
	id := len(t.order)
	t.order = append(t.order, key)
	t.index[key] = id
	return id
}

func heightFor(heading int, profile config.HMLProfile) int {
	switch heading {
	case 1:
		return profile.Heading1Height
	case 2:
		return profile.Heading2Height
	case 3:
		return profile.Heading3Height
	default:
		return profile.CharHeight
	}
}

func writeFonts(b *strings.Builder, profile config.HMLProfile) {
	langs := []string{"Hangul", "Latin", "Hanja", "Japanese", "Other", "Symbol", "User"}
	b.WriteString(`<FACENAMELIST>`)
	for _, lang := range langs {
		b.WriteString(`<FONTFACE Count="2" Lang="` + lang + `">`)
		fmt.Fprintf(b, `<FONT Id="0" Name="%s" Type="ttf"/>`, xmlEscape(profile.HangulFont))
		fmt.Fprintf(b, `<FONT Id="1" Name="%s" Type="ttf"/>`, xmlEscape(profile.LatinFont))
		b.WriteString(`</FONTFACE>`)
	}
	b.WriteString(`</FACENAMELIST>`)
}

func writeBorderFills(b *strings.Builder, fills borderFillTable) {
	fmt.Fprintf(b, `<BORDERFILLLIST Count="%d">`, 2+len(fills.colors))
	b.WriteString(`<BORDERFILL BackSlash="0" BreakCellSeparateLine="0" CenterLine="0" CounterBackSlash="0" CounterSlash="0" CrookedSlash="0" Id="1" Shadow="false" Slash="0" ThreeD="false"><LEFTBORDER Type="None" Width="0.1mm"/><RIGHTBORDER Type="None" Width="0.1mm"/><TOPBORDER Type="None" Width="0.1mm"/><BOTTOMBORDER Type="None" Width="0.1mm"/><DIAGONAL Type="Solid" Width="0.1mm"/></BORDERFILL>`)
	b.WriteString(`<BORDERFILL BackSlash="0" BreakCellSeparateLine="0" CenterLine="0" CounterBackSlash="0" CounterSlash="0" CrookedSlash="0" Id="2" Shadow="false" Slash="0" ThreeD="false"><LEFTBORDER Type="Solid" Width="0.12mm"/><RIGHTBORDER Type="Solid" Width="0.12mm"/><TOPBORDER Type="Solid" Width="0.12mm"/><BOTTOMBORDER Type="Solid" Width="0.12mm"/><DIAGONAL Type="Solid" Width="0.1mm"/></BORDERFILL>`)
	for i, hex := range fills.colors {
		id := 3 + i
		colorRef := hexToColorRef(hex)
		fmt.Fprintf(b, `<BORDERFILL BackSlash="0" BreakCellSeparateLine="0" CenterLine="0" CounterBackSlash="0" CounterSlash="0" CrookedSlash="0" Id="%d" Shadow="false" Slash="0" ThreeD="false"><LEFTBORDER Type="Solid" Width="0.12mm"/><RIGHTBORDER Type="Solid" Width="0.12mm"/><TOPBORDER Type="Solid" Width="0.12mm"/><BOTTOMBORDER Type="Solid" Width="0.12mm"/><DIAGONAL Type="Solid" Width="0.1mm"/><FILLBRUSH><WINDOWBRUSH Alpha="0" FaceColor="%d" HatchColor="0"/></FILLBRUSH></BORDERFILL>`, id, colorRef)
	}
	b.WriteString(`</BORDERFILLLIST>`)
}

func writeCharShapes(b *strings.Builder, shapes shapeTable, profile config.HMLProfile) {
	fmt.Fprintf(b, `<CHARSHAPELIST Count="%d">`, len(shapes.order))
	for id, key := range shapes.order {
		fmt.Fprintf(b, `<CHARSHAPE BorderFillId="1" Height="%d" Id="%d" ShadeColor="%s" SymMark="0" TextColor="0" UseFontSpace="false" UseKerning="false">`, key.height, id, xmlEscape(profile.ShadeNone))
		b.WriteString(`<FONTID Hangul="0" Hanja="0" Japanese="0" Latin="1" Other="1" Symbol="1" User="0"/>`)
		b.WriteString(`<RATIO Hangul="100" Hanja="100" Japanese="100" Latin="100" Other="100" Symbol="100" User="100"/>`)
		b.WriteString(`<CHARSPACING Hangul="0" Hanja="0" Japanese="0" Latin="0" Other="0" Symbol="0" User="0"/>`)
		b.WriteString(`<RELSIZE Hangul="100" Hanja="100" Japanese="100" Latin="100" Other="100" Symbol="100" User="100"/>`)
		b.WriteString(`<CHAROFFSET Hangul="0" Hanja="0" Japanese="0" Latin="0" Other="0" Symbol="0" User="0"/>`)
		if key.bold {
			b.WriteString(`<BOLD/>`)
		}
		if key.italic {
			b.WriteString(`<ITALIC/>`)
		}
		if key.underline {
			b.WriteString(`<UNDERLINE Color="0" Shape="Solid" Type="Bottom"/>`)
		}
		b.WriteString(`</CHARSHAPE>`)
	}
	b.WriteString(`</CHARSHAPELIST>`)
}

func writeParaShapes(b *strings.Builder, profile config.HMLProfile) {
	aligns := []string{"Justify", "Left", "Center", "Right"}
	fmt.Fprintf(b, `<PARASHAPELIST Count="%d">`, len(aligns))
	for id, align := range aligns {
		fmt.Fprintf(b, `<PARASHAPE Align="%s" AutoSpaceEAsianEng="false" AutoSpaceEAsianNum="false" BreakLatinWord="KeepWord" BreakNonLatinWord="true" Condense="0" FontLineHeight="false" HeadingType="None" Id="%d" KeepLines="false" KeepWithNext="false" Level="0" LineWrap="Break" PageBreakBefore="false" SnapToGrid="true" TabDef="0" VerAlign="Baseline" WidowOrphan="false">`, align, id)
		fmt.Fprintf(b, `<PARAMARGIN Indent="0" Left="0" LineSpacing="%d" LineSpacingType="Percent" Next="0" Prev="0" Right="0"/>`, profile.LineSpacing)
		b.WriteString(`<PARABORDER BorderFill="1" Connect="false" IgnoreMargin="false"/></PARASHAPE>`)
	}
	b.WriteString(`</PARASHAPELIST>`)
}

func writeParagraph(b *strings.Builder, p *docmodel.Paragraph, shapes shapeTable, profile config.HMLProfile, page *docmodel.PageSetup, first bool, trailing func()) {
	pageBreak := "false"
	if p.PageBreak {
		pageBreak = "true"
	}
	fmt.Fprintf(b, `<P ColumnBreak="false" PageBreak="%s" ParaShape="%d" Style="0">`, pageBreak, paraShapeID(p.Align))
	if len(p.Runs) == 0 {
		key := shapeKey{height: heightFor(p.Heading, profile)}
		fmt.Fprintf(b, `<TEXT CharShape="%d">`, shapes.id(key))
		if first {
			writeSecDef(b, profile, page)
			b.WriteString(`<COLDEF Count="1" Layout="Left" SameGap="0" SameSize="true" Type="Newspaper"/>`)
		}
		b.WriteString(`<CHAR></CHAR>`)
		if trailing != nil {
			trailing()
		}
		b.WriteString(`</TEXT>`)
	}
	for i, run := range p.Runs {
		h := run.FontSize
		if h <= 0 {
			h = heightFor(p.Heading, profile)
		}
		key := shapeKey{
			bold:      run.Bold || p.Heading > 0,
			italic:    run.Italic,
			underline: run.Underline,
			height:    h,
		}
		fmt.Fprintf(b, `<TEXT CharShape="%d">`, shapes.id(key))
		if first && i == 0 {
			writeSecDef(b, profile, page)
			b.WriteString(`<COLDEF Count="1" Layout="Left" SameGap="0" SameSize="true" Type="Newspaper"/>`)
		}
		fmt.Fprintf(b, `<CHAR>%s</CHAR>`, xmlEscape(run.Text))
		if i == len(p.Runs)-1 && trailing != nil {
			trailing()
		}
		b.WriteString(`</TEXT>`)
	}
	b.WriteString(`</P>`)
}

func writeTable(b *strings.Builder, table *docmodel.Table, shapes shapeTable, fills borderFillTable, profile config.HMLProfile, page *docmodel.PageSetup, first bool) {
	cols := tableColCount(table)
	if cols == 0 {
		writeParagraph(b, &docmodel.Paragraph{}, shapes, profile, page, first, nil)
		return
	}
	contentWidth := profile.PageWidth - profile.MarginLeft - profile.MarginRight
	if page != nil && page.Landscape && profile.PageHeight > profile.PageWidth {
		contentWidth = profile.PageHeight - profile.MarginLeft - profile.MarginRight
	}
	if contentWidth < cols {
		contentWidth = cols
	}
	tableWidth := table.Width
	if tableWidth <= 0 {
		tableWidth = contentWidth
	}
	defaultCellWidth := tableWidth / cols

	// Track occupied cells from RowSpan in previous rows: occupied[row][col] = true
	occupied := map[[2]int]bool{}

	holder := &docmodel.Paragraph{Align: docmodel.AlignLeft}
	writeParagraph(b, holder, shapes, profile, page, first, func() {
		fmt.Fprintf(b, `<TABLE BorderFill="2" CellSpacing="0" ColCount="%d" PageBreak="Cell" RepeatHeader="true" RowCount="%d">`, cols, len(table.Rows))
		fmt.Fprintf(b, `<SHAPEOBJECT Lock="false" NumberingType="Table" TextFlow="BothSides" ZOrder="0"><SIZE Height="1282" HeightRelTo="Absolute" Protect="false" Width="%d" WidthRelTo="Absolute"/><POSITION AffectLSpacing="false" AllowOverlap="false" FlowWithText="true" HoldAnchorAndSO="false" HorzAlign="Left" HorzOffset="0" HorzRelTo="Para" TreatAsChar="true" VertAlign="Top" VertOffset="0" VertRelTo="Para"/><OUTSIDEMARGIN Bottom="283" Left="283" Right="283" Top="283"/></SHAPEOBJECT>`, tableWidth)
		b.WriteString(`<INSIDEMARGIN Bottom="141" Left="510" Right="510" Top="141"/>`)
		for r, row := range table.Rows {
			b.WriteString(`<ROW>`)
			colCursor := 0
			for _, cell := range row.Cells {
				for occupied[[2]int{r, colCursor}] {
					colCursor++
				}
				cs := cell.EffectiveColSpan()
				rs := cell.EffectiveRowSpan()
				for dr := 0; dr < rs; dr++ {
					for dc := 0; dc < cs; dc++ {
						occupied[[2]int{r + dr, colCursor + dc}] = true
					}
				}
				w := cell.Width
				if w <= 0 {
					w = spanWidth(table.ColWidths, colCursor, cs, defaultCellWidth)
				}
				h := cell.Height
				if h <= 0 {
					h = row.Height
				}
				if h <= 0 {
					h = 282
				}
				bfID := fills.idFor(cell.FillColor)
				vAlign := hmlVAlign(cell.VAlign)
				fmt.Fprintf(b, `<CELL BorderFill="%d" ColAddr="%d" ColSpan="%d" Dirty="false" Editable="false" HasMargin="false" Header="false" Height="%d" Protect="false" RowAddr="%d" RowSpan="%d" Width="%d"><CELLMARGIN Bottom="141" Left="510" Right="510" Top="141"/><PARALIST LineWrap="Break" LinkListID="0" LinkListIDNext="0" TextDirection="0" VertAlign="%s">`, bfID, colCursor, cs, h, r, rs, w, vAlign)
				if len(cell.Paragraphs) == 0 {
					writeParagraph(b, &docmodel.Paragraph{Align: docmodel.AlignLeft}, shapes, profile, page, false, nil)
				} else {
					for pi := range cell.Paragraphs {
						writeParagraph(b, &cell.Paragraphs[pi], shapes, profile, page, false, nil)
					}
				}
				b.WriteString(`</PARALIST></CELL>`)
				colCursor += cs
			}
			b.WriteString(`</ROW>`)
		}
		b.WriteString(`</TABLE>`)
	})
}

func tableColCount(table *docmodel.Table) int {
	cols := len(table.ColWidths)
	occupied := map[[2]int]bool{}
	for r, row := range table.Rows {
		c := 0
		for _, cell := range row.Cells {
			for occupied[[2]int{r, c}] {
				c++
			}
			cs := cell.EffectiveColSpan()
			rs := cell.EffectiveRowSpan()
			for dr := 0; dr < rs; dr++ {
				for dc := 0; dc < cs; dc++ {
					occupied[[2]int{r + dr, c + dc}] = true
				}
			}
			c += cs
			if c > cols {
				cols = c
			}
		}
	}
	return cols
}

func spanWidth(colWidths []int, start, span, fallback int) int {
	if len(colWidths) == 0 {
		return fallback * span
	}
	sum := 0
	for i := 0; i < span; i++ {
		idx := start + i
		if idx < len(colWidths) && colWidths[idx] > 0 {
			sum += colWidths[idx]
		} else {
			sum += fallback
		}
	}
	return sum
}

func writeSecDef(b *strings.Builder, profile config.HMLProfile, page *docmodel.PageSetup) {
	landscape := 0
	if page != nil && page.Landscape {
		landscape = 1
	}
	fmt.Fprintf(b, `<SECDEF CharGrid="0" FirstBorder="false" FirstFill="false" LineGrid="0" OutlineShape="1" SpaceColumns="1134" TabStop="8000" TextDirection="0" TextVerticalWidthHead="0"><STARTNUMBER Equation="0" Figure="0" Page="0" PageStartsOn="Both" Table="0"/><HIDE Border="false" EmptyLine="false" Fill="false" Footer="false" Header="false" MasterPage="false" PageNumPos="false"/><PAGEDEF GutterType="LeftOnly" Height="%d" Landscape="%d" Width="%d"><PAGEMARGIN Bottom="%d" Footer="%d" Gutter="0" Header="%d" Left="%d" Right="%d" Top="%d"/></PAGEDEF><FOOTNOTESHAPE><AUTONUMFORMAT SuffixChar=")" Superscript="false" Type="Digit"/><NOTELINE Length="5cm" Type="Solid" Width="0.12mm"/><NOTESPACING AboveLine="850" BelowLine="567" BetweenNotes="283"/><NOTENUMBERING NewNumber="1" Type="Continuous"/><NOTEPLACEMENT BeneathText="false" Place="EachColumn"/></FOOTNOTESHAPE><ENDNOTESHAPE><AUTONUMFORMAT SuffixChar=")" Superscript="false" Type="Digit"/><NOTELINE Length="5cm" Type="Solid" Width="0.12mm"/><NOTESPACING AboveLine="850" BelowLine="567" BetweenNotes="0"/><NOTENUMBERING NewNumber="1" Type="Continuous"/><NOTEPLACEMENT BeneathText="false" Place="EndOfDocument"/></ENDNOTESHAPE><PAGEBORDERFILL BorferFill="1" FillArea="Paper" FooterInside="false" HeaderInside="false" TextBorder="true" Type="Both"><PAGEOFFSET Bottom="1417" Left="1417" Right="1417" Top="1417"/></PAGEBORDERFILL></SECDEF>`,
		profile.PageHeight, landscape, profile.PageWidth, profile.MarginBottom, profile.MarginFooter, profile.MarginHeader, profile.MarginLeft, profile.MarginRight, profile.MarginTop)
}

func paraShapeID(align docmodel.Align) int {
	switch align {
	case docmodel.AlignLeft:
		return 1
	case docmodel.AlignCenter:
		return 2
	case docmodel.AlignRight:
		return 3
	default:
		return 0
	}
}

func mapAlign(value string) docmodel.Align {
	switch strings.ToLower(value) {
	case "left":
		return docmodel.AlignLeft
	case "center":
		return docmodel.AlignCenter
	case "right":
		return docmodel.AlignRight
	default:
		return docmodel.AlignJustify
	}
}

func mapVAlign(value string) docmodel.VAlign {
	switch strings.ToLower(value) {
	case "top":
		return docmodel.VAlignTop
	case "bottom":
		return docmodel.VAlignBottom
	case "center":
		return docmodel.VAlignCenter
	default:
		return ""
	}
}

func hmlVAlign(v docmodel.VAlign) string {
	switch v {
	case docmodel.VAlignTop:
		return "Top"
	case docmodel.VAlignBottom:
		return "Bottom"
	default:
		return "Center"
	}
}

func parseHMLColor(value string) string {
	v := strings.TrimSpace(value)
	if v == "" || strings.EqualFold(v, "none") || v == "4294967295" {
		return ""
	}
	if strings.HasPrefix(v, "#") {
		return normalizeHexColor(v)
	}
	n, err := strconv.ParseUint(v, 10, 32)
	if err != nil {
		return ""
	}
	if n == 0xFFFFFFFF {
		return ""
	}
	r := n & 0xFF
	g := (n >> 8) & 0xFF
	bl := (n >> 16) & 0xFF
	return fmt.Sprintf("#%02X%02X%02X", r, g, bl)
}

func normalizeHexColor(value string) string {
	v := strings.TrimSpace(strings.TrimPrefix(value, "#"))
	if len(v) != 6 {
		return ""
	}
	if _, err := strconv.ParseUint(v, 16, 32); err != nil {
		return ""
	}
	return "#" + strings.ToUpper(v)
}

func hexToColorRef(hex string) uint32 {
	v := strings.TrimPrefix(normalizeHexColor(hex), "#")
	if len(v) != 6 {
		return 0xFFFFFFFF
	}
	rgb, err := strconv.ParseUint(v, 16, 32)
	if err != nil {
		return 0xFFFFFFFF
	}
	r := uint32((rgb >> 16) & 0xFF)
	g := uint32((rgb >> 8) & 0xFF)
	bl := uint32(rgb & 0xFF)
	return r | (g << 8) | (bl << 16)
}

func parseIntAttr(el xml.StartElement, name string) int {
	v := strings.TrimSpace(attr(el, name))
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return n
}

func attr(el xml.StartElement, name string) string {
	for _, item := range el.Attr {
		if item.Name.Local == name {
			return item.Value
		}
	}
	return ""
}

func xmlEscape(value string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(value))
	return b.String()
}

// HeadingHeight returns the configured character height for a heading level.
func HeadingHeight(heading int, profile config.HMLProfile) int {
	return heightFor(heading, profile)
}

// ParseID is used by tests that need integer attribute conversion.
func ParseID(value string) int {
	id, _ := strconv.Atoi(value)
	return id
}
