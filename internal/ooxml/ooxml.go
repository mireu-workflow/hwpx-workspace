// Package ooxml reads and writes the DOCX subset exchanged with Google Docs.
package ooxml

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"hwpx-workspace/internal/docmodel"
)

const wordNS = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

// Write builds a minimal DOCX package with page setup and table layout fidelity.
func Write(doc docmodel.Document) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := map[string]string{
		"[Content_Types].xml":          contentTypes(),
		"_rels/.rels":                  rootRels(),
		"word/document.xml":            documentXML(doc),
		"word/styles.xml":              stylesXML(),
		"word/_rels/document.xml.rels": documentRels(),
	}
	order := []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml", "word/styles.xml", "word/_rels/document.xml.rels"}
	for _, name := range order {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(w, files[name]); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Read extracts page setup, paragraphs, and tables from a DOCX package.
func Read(data []byte) (docmodel.Document, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return docmodel.Document{}, fmt.Errorf("open docx: %w", err)
	}
	var documentXML []byte
	for _, file := range zr.File {
		if file.Name == "word/document.xml" {
			rc, err := file.Open()
			if err != nil {
				return docmodel.Document{}, err
			}
			documentXML, err = io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				return docmodel.Document{}, err
			}
			break
		}
	}
	if len(documentXML) == 0 {
		return docmodel.Document{}, fmt.Errorf("docx is missing word/document.xml")
	}
	return parseDocument(documentXML)
}

type vMergeAnchor struct {
	rowIdx  int
	cellIdx int
}

func parseDocument(data []byte) (docmodel.Document, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var doc docmodel.Document
	var (
		inP, inR, inT, inTbl, inTr, inTc, inSectPr bool
		bold, italic, underline                    bool
		fontSize                                   int
		align                                      docmodel.Align
		heading                                    int
		pageBreak                                  bool
		text                                       strings.Builder
		paragraph                                  docmodel.Paragraph
		table                                      *docmodel.Table
		currentRow                                 *docmodel.TableRow
		currentCell                                *docmodel.Cell
		cellVMerge                                 string // "", "restart", "continue"
		cellParas                                  []docmodel.Paragraph
		colCursor                                  int
		vMergeActive                               map[int]vMergeAnchor
	)
	flushRun := func() {
		value := text.String()
		text.Reset()
		if value == "" {
			bold, italic, underline, fontSize = false, false, false, 0
			return
		}
		paragraph.Runs = append(paragraph.Runs, docmodel.Run{
			Text: value, Bold: bold, Italic: italic, Underline: underline, FontSize: fontSize,
		})
		bold, italic, underline, fontSize = false, false, false, 0
	}
	finishParagraph := func() {
		flushRun()
		paragraph.Align = align
		paragraph.Heading = heading
		paragraph.PageBreak = pageBreak
		if inTc {
			cellParas = append(cellParas, paragraph)
		} else if !inTbl && (paragraph.PageBreak || len(paragraph.Runs) > 0) {
			copied := paragraph
			doc.Blocks = append(doc.Blocks, docmodel.Block{Paragraph: &copied})
		}
		paragraph = docmodel.Paragraph{}
		align = ""
		heading = 0
		pageBreak = false
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return docmodel.Document{}, fmt.Errorf("parse docx: %w", err)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "sectPr":
				inSectPr = true
			case "pgSz":
				if inSectPr {
					if doc.Page == nil {
						doc.Page = &docmodel.PageSetup{}
					}
					w := twipsToHWP(parseIntAttr(el, "w"))
					h := twipsToHWP(parseIntAttr(el, "h"))
					orient := strings.ToLower(attr(el, "orient"))
					if orient == "landscape" {
						doc.Page.Landscape = true
						if w > h {
							doc.Page.Width = h
							doc.Page.Height = w
						} else {
							doc.Page.Width = w
							doc.Page.Height = h
						}
					} else {
						doc.Page.Landscape = false
						doc.Page.Width = w
						doc.Page.Height = h
					}
				}
			case "pgMar":
				if inSectPr {
					if doc.Page == nil {
						doc.Page = &docmodel.PageSetup{}
					}
					doc.Page.MarginTop = twipsToHWP(parseIntAttr(el, "top"))
					doc.Page.MarginRight = twipsToHWP(parseIntAttr(el, "right"))
					doc.Page.MarginBottom = twipsToHWP(parseIntAttr(el, "bottom"))
					doc.Page.MarginLeft = twipsToHWP(parseIntAttr(el, "left"))
					doc.Page.MarginHeader = twipsToHWP(parseIntAttr(el, "header"))
					doc.Page.MarginFooter = twipsToHWP(parseIntAttr(el, "footer"))
				}
			case "p":
				if inP {
					finishParagraph()
				}
				inP = true
			case "pageBreakBefore":
				if inP && attr(el, "val") != "0" && !strings.EqualFold(attr(el, "val"), "false") {
					pageBreak = true
				}
			case "pStyle":
				heading = headingLevel(attr(el, "val"))
			case "jc":
				align = mapAlign(attr(el, "val"))
			case "r":
				inR = true
			case "b":
				if inR && attr(el, "val") != "0" && !strings.EqualFold(attr(el, "val"), "false") {
					bold = true
				}
			case "i":
				if inR && attr(el, "val") != "0" && !strings.EqualFold(attr(el, "val"), "false") {
					italic = true
				}
			case "u":
				if inR && attr(el, "val") != "" && !strings.EqualFold(attr(el, "val"), "none") {
					underline = true
				}
			case "sz":
				if inR {
					if hp := parseIntAttr(el, "val"); hp > 0 {
						fontSize = hp * 50 // half-points to HWPUNIT
					}
				}
			case "t":
				inT = true
			case "br":
				if strings.EqualFold(attr(el, "type"), "page") {
					pageBreak = true
				} else {
					flushRun()
					finishParagraph()
					inP = true
				}
			case "cr":
				flushRun()
				finishParagraph()
				inP = true
			case "tbl":
				if inP {
					finishParagraph()
					inP = false
				}
				inTbl = true
				table = &docmodel.Table{}
				vMergeActive = map[int]vMergeAnchor{}
			case "tblW":
				if inTbl && !inTr && table != nil && strings.EqualFold(attr(el, "type"), "dxa") {
					table.Width = twipsToHWP(parseIntAttr(el, "w"))
				}
			case "gridCol":
				if inTbl && !inTr && table != nil {
					if w := twipsToHWP(parseIntAttr(el, "w")); w > 0 {
						table.ColWidths = append(table.ColWidths, w)
					}
				}
			case "tr":
				inTr = true
				colCursor = 0
				currentRow = &docmodel.TableRow{}
			case "trHeight":
				if inTr && !inTc && currentRow != nil {
					if h := twipsToHWP(parseIntAttr(el, "val")); h > 0 {
						currentRow.Height = h
					}
				}
			case "tc":
				inTc = true
				cellParas = nil
				cellVMerge = ""
				currentCell = &docmodel.Cell{ColSpan: 1, RowSpan: 1}
			case "tcW":
				if inTc && currentCell != nil && strings.EqualFold(attr(el, "type"), "dxa") {
					currentCell.Width = twipsToHWP(parseIntAttr(el, "w"))
				}
			case "gridSpan":
				if inTc && currentCell != nil {
					if cs := parseIntAttr(el, "val"); cs > 1 {
						currentCell.ColSpan = cs
					}
				}
			case "vMerge":
				if inTc {
					v := strings.ToLower(attr(el, "val"))
					if v == "restart" {
						cellVMerge = "restart"
					} else {
						cellVMerge = "continue"
					}
				}
			case "shd":
				if inTc && currentCell != nil {
					fill := strings.TrimSpace(attr(el, "fill"))
					if fill != "" && !strings.EqualFold(fill, "auto") && len(fill) == 6 {
						currentCell.FillColor = "#" + strings.ToUpper(fill)
					}
				}
			case "vAlign":
				if inTc && currentCell != nil {
					currentCell.VAlign = mapVAlign(attr(el, "val"))
				}
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "sectPr":
				inSectPr = false
			case "t":
				inT = false
			case "r":
				flushRun()
				inR = false
			case "p":
				finishParagraph()
				inP = false
			case "tc":
				inTc = false
				if currentCell != nil && currentRow != nil && table != nil {
					cs := currentCell.EffectiveColSpan()
					if cellVMerge == "continue" {
						if anchor, ok := vMergeActive[colCursor]; ok {
							if anchor.rowIdx < len(table.Rows) && anchor.cellIdx < len(table.Rows[anchor.rowIdx].Cells) {
								table.Rows[anchor.rowIdx].Cells[anchor.cellIdx].RowSpan++
							}
						}
					} else {
						if len(cellParas) == 0 {
							cellParas = []docmodel.Paragraph{{Align: docmodel.AlignLeft}}
						}
						currentCell.Paragraphs = cellParas
						if currentRow.Height > 0 && currentCell.Height == 0 {
							currentCell.Height = currentRow.Height
						}
						cellIdx := len(currentRow.Cells)
						currentRow.Cells = append(currentRow.Cells, *currentCell)
						if cellVMerge == "restart" {
							rowIdx := len(table.Rows)
							for c := 0; c < cs; c++ {
								vMergeActive[colCursor+c] = vMergeAnchor{rowIdx: rowIdx, cellIdx: cellIdx}
							}
						} else {
							for c := 0; c < cs; c++ {
								delete(vMergeActive, colCursor+c)
							}
						}
					}
					colCursor += cs
				}
				currentCell = nil
				cellParas = nil
				cellVMerge = ""
			case "tr":
				inTr = false
				if table != nil && currentRow != nil {
					table.Rows = append(table.Rows, *currentRow)
				}
				currentRow = nil
			case "tbl":
				inTbl = false
				if table != nil {
					doc.Blocks = append(doc.Blocks, docmodel.Block{Table: table})
				}
				table = nil
				vMergeActive = nil
			}
		case xml.CharData:
			if inT {
				text.Write([]byte(el))
			}
		}
	}
	return doc, nil
}

func documentXML(doc docmodel.Document) string {
	var b strings.Builder
	b.WriteString(xml.Header)
	fmt.Fprintf(&b, `<w:document xmlns:w="%s"><w:body>`, wordNS)
	if len(doc.Blocks) == 0 {
		b.WriteString(`<w:p/>`)
	}
	for _, block := range doc.Blocks {
		if block.Paragraph != nil {
			writeParagraph(&b, *block.Paragraph)
		}
		if block.Table != nil {
			writeTable(&b, *block.Table)
		}
	}
	if doc.Page != nil {
		writeSectPr(&b, doc.Page)
	}
	b.WriteString(`</w:body></w:document>`)
	return b.String()
}

func writeSectPr(b *strings.Builder, page *docmodel.PageSetup) {
	b.WriteString(`<w:sectPr>`)
	if page.Width > 0 && page.Height > 0 {
		w := hwpToTwips(page.Width)
		h := hwpToTwips(page.Height)
		if page.Landscape {
			if w < h {
				w, h = h, w
			}
			fmt.Fprintf(b, `<w:pgSz w:w="%d" w:h="%d" w:orient="landscape"/>`, w, h)
		} else {
			fmt.Fprintf(b, `<w:pgSz w:w="%d" w:h="%d"/>`, w, h)
		}
	}
	fmt.Fprintf(b, `<w:pgMar w:top="%d" w:right="%d" w:bottom="%d" w:left="%d" w:header="%d" w:footer="%d" w:gutter="0"/>`,
		hwpToTwips(page.MarginTop),
		hwpToTwips(page.MarginRight),
		hwpToTwips(page.MarginBottom),
		hwpToTwips(page.MarginLeft),
		hwpToTwips(page.MarginHeader),
		hwpToTwips(page.MarginFooter),
	)
	b.WriteString(`</w:sectPr>`)
}

func writeParagraph(b *strings.Builder, p docmodel.Paragraph) {
	b.WriteString(`<w:p>`)
	if p.Align != "" || p.Heading > 0 || p.PageBreak {
		b.WriteString(`<w:pPr>`)
		if p.Heading > 0 {
			fmt.Fprintf(b, `<w:pStyle w:val="Heading%d"/>`, p.Heading)
		}
		if p.PageBreak {
			b.WriteString(`<w:pageBreakBefore/>`)
		}
		if p.Align != "" {
			fmt.Fprintf(b, `<w:jc w:val="%s"/>`, alignValue(p.Align))
		}
		b.WriteString(`</w:pPr>`)
	}
	if len(p.Runs) == 0 {
		b.WriteString(`<w:r><w:t></w:t></w:r>`)
	}
	for _, run := range p.Runs {
		b.WriteString(`<w:r>`)
		if run.Bold || run.Italic || run.Underline || p.Heading > 0 || run.FontSize > 0 {
			b.WriteString(`<w:rPr>`)
			if run.Bold || p.Heading > 0 {
				b.WriteString(`<w:b/>`)
			}
			if run.Italic {
				b.WriteString(`<w:i/>`)
			}
			if run.Underline {
				b.WriteString(`<w:u w:val="single"/>`)
			}
			if run.FontSize > 0 {
				hp := (run.FontSize + 25) / 50
				if hp > 0 {
					fmt.Fprintf(b, `<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, hp, hp)
				}
			}
			b.WriteString(`</w:rPr>`)
		}
		fmt.Fprintf(b, `<w:t xml:space="preserve">%s</w:t></w:r>`, xmlEscape(run.Text))
	}
	b.WriteString(`</w:p>`)
}

type activeVMerge struct {
	remaining int
	colSpan   int
	width     int
	fillColor string
}

func writeTable(b *strings.Builder, table docmodel.Table) {
	b.WriteString(`<w:tbl>`)
	b.WriteString(`<w:tblPr>`)
	if table.Width > 0 {
		fmt.Fprintf(b, `<w:tblW w:w="%d" w:type="dxa"/>`, hwpToTwips(table.Width))
		b.WriteString(`<w:tblLayout w:type="fixed"/>`)
	}
	b.WriteString(`<w:tblBorders>`)
	b.WriteString(`<w:top w:val="single" w:sz="4" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:left w:val="single" w:sz="4" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:bottom w:val="single" w:sz="4" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:right w:val="single" w:sz="4" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:insideH w:val="single" w:sz="4" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:insideV w:val="single" w:sz="4" w:space="0" w:color="000000"/>`)
	b.WriteString(`</w:tblBorders>`)
	b.WriteString(`</w:tblPr>`)

	if len(table.ColWidths) > 0 {
		b.WriteString(`<w:tblGrid>`)
		for _, cw := range table.ColWidths {
			if cw > 0 {
				fmt.Fprintf(b, `<w:gridCol w:w="%d"/>`, hwpToTwips(cw))
			}
		}
		b.WriteString(`</w:tblGrid>`)
	}

	// Track active vertical merges by starting column index
	vMerges := map[int]*activeVMerge{}
	emitContCells := func(col *int) {
		for {
			m, ok := vMerges[*col]
			if !ok || m.remaining <= 0 {
				break
			}
			b.WriteString(`<w:tc><w:tcPr>`)
			if m.width > 0 {
				fmt.Fprintf(b, `<w:tcW w:w="%d" w:type="dxa"/>`, hwpToTwips(m.width))
			}
			if m.colSpan > 1 {
				fmt.Fprintf(b, `<w:gridSpan w:val="%d"/>`, m.colSpan)
			}
			b.WriteString(`<w:vMerge/>`)
			if m.fillColor != "" {
				fmt.Fprintf(b, `<w:shd w:val="clear" w:color="auto" w:fill="%s"/>`, strings.TrimPrefix(m.fillColor, "#"))
			}
			b.WriteString(`</w:tcPr><w:p/></w:tc>`)
			m.remaining--
			if m.remaining <= 0 {
				delete(vMerges, *col)
			}
			*col += m.colSpan
		}
	}

	for _, row := range table.Rows {
		b.WriteString(`<w:tr>`)
		if row.Height > 0 {
			fmt.Fprintf(b, `<w:trPr><w:trHeight w:val="%d" w:hRule="atLeast"/></w:trPr>`, hwpToTwips(row.Height))
		}
		col := 0
		for _, cell := range row.Cells {
			emitContCells(&col)
			cs := cell.EffectiveColSpan()
			rs := cell.EffectiveRowSpan()
			b.WriteString(`<w:tc>`)
			b.WriteString(`<w:tcPr>`)
			if cell.Width > 0 {
				fmt.Fprintf(b, `<w:tcW w:w="%d" w:type="dxa"/>`, hwpToTwips(cell.Width))
			}
			if cs > 1 {
				fmt.Fprintf(b, `<w:gridSpan w:val="%d"/>`, cs)
			}
			if rs > 1 {
				b.WriteString(`<w:vMerge w:val="restart"/>`)
				vMerges[col] = &activeVMerge{
					remaining: rs - 1,
					colSpan:   cs,
					width:     cell.Width,
					fillColor: cell.FillColor,
				}
			}
			if cell.FillColor != "" {
				fmt.Fprintf(b, `<w:shd w:val="clear" w:color="auto" w:fill="%s"/>`, strings.TrimPrefix(cell.FillColor, "#"))
			}
			if cell.VAlign != "" {
				fmt.Fprintf(b, `<w:vAlign w:val="%s"/>`, string(cell.VAlign))
			}
			b.WriteString(`</w:tcPr>`)
			if len(cell.Paragraphs) == 0 {
				b.WriteString(`<w:p/>`)
			} else {
				for _, para := range cell.Paragraphs {
					writeParagraph(b, para)
				}
			}
			b.WriteString(`</w:tc>`)
			col += cs
		}
		emitContCells(&col)
		b.WriteString(`</w:tr>`)
	}
	b.WriteString(`</w:tbl>`)
}

func hwpToTwips(hwp int) int {
	if hwp <= 0 {
		return 0
	}
	return (hwp + 2) / 5
}

func twipsToHWP(twips int) int {
	if twips <= 0 {
		return 0
	}
	return twips * 5
}

func contentTypes() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
		`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>` +
		`</Types>`
}

func rootRels() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
		`</Relationships>`
}

func documentRels() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
		`</Relationships>`
}

func stylesXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:styles xmlns:w="` + wordNS + `">` +
		`<w:style w:type="paragraph" w:styleId="Normal"><w:name w:val="Normal"/></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/></w:style>` +
		`</w:styles>`
}

func headingLevel(style string) int {
	switch strings.ToLower(style) {
	case "heading1", "title":
		return 1
	case "heading2":
		return 2
	case "heading3":
		return 3
	default:
		return 0
	}
}

func mapAlign(value string) docmodel.Align {
	switch strings.ToLower(value) {
	case "center":
		return docmodel.AlignCenter
	case "right", "end":
		return docmodel.AlignRight
	case "both", "justify", "distribute":
		return docmodel.AlignJustify
	case "left", "start":
		return docmodel.AlignLeft
	default:
		return ""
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

func alignValue(align docmodel.Align) string {
	switch align {
	case docmodel.AlignCenter:
		return "center"
	case docmodel.AlignRight:
		return "right"
	case docmodel.AlignJustify:
		return "both"
	default:
		return "left"
	}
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
