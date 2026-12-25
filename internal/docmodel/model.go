// Package docmodel is the interchange between Google Docs DOCX and rhwp HML.
package docmodel

// Align is a paragraph alignment shared by DOCX and HWPML.
type Align string

const (
	AlignLeft    Align = "left"
	AlignCenter  Align = "center"
	AlignRight   Align = "right"
	AlignJustify Align = "justify"
)

// VAlign is a table cell vertical alignment.
type VAlign string

const (
	VAlignTop    VAlign = "top"
	VAlignCenter VAlign = "center"
	VAlignBottom VAlign = "bottom"
)

// PageSetup stores page dimensions and margins in HWPUNIT (1pt = 100, 1in = 7200).
type PageSetup struct {
	Width        int
	Height       int
	Landscape    bool
	MarginTop    int
	MarginBottom int
	MarginLeft   int
	MarginRight  int
	MarginHeader int
	MarginFooter int
}

// Run is a uniformly styled text span.
type Run struct {
	Text      string
	Bold      bool
	Italic    bool
	Underline bool
	FontSize  int // HWPUNIT (e.g., 1000 = 10pt; 0 means default)
}

// Paragraph is a sequence of runs.
type Paragraph struct {
	Align     Align
	Heading   int
	PageBreak bool
	Runs      []Run
}

// Cell is a single table cell with layout and styling attributes.
type Cell struct {
	Paragraphs []Paragraph
	ColSpan    int    // >= 1 (0 treated as 1)
	RowSpan    int    // >= 1 (0 treated as 1)
	Width      int    // HWPUNIT (0 means auto)
	Height     int    // HWPUNIT (0 means auto)
	FillColor  string // "#RRGGBB" or "" for transparent
	VAlign     VAlign
}

// EffectiveColSpan returns ColSpan clamped to at least 1.
func (c Cell) EffectiveColSpan() int {
	if c.ColSpan < 1 {
		return 1
	}
	return c.ColSpan
}

// EffectiveRowSpan returns RowSpan clamped to at least 1.
func (c Cell) EffectiveRowSpan() int {
	if c.RowSpan < 1 {
		return 1
	}
	return c.RowSpan
}

// TableRow is a row of cells with an optional row height.
type TableRow struct {
	Height int // HWPUNIT (0 means auto)
	Cells  []Cell
}

// Table is a structured grid of rows and cells.
type Table struct {
	Width     int   // HWPUNIT (0 means full content width)
	ColWidths []int // HWPUNIT per grid column
	Rows      []TableRow
}

// Block is either a paragraph or a table.
type Block struct {
	Paragraph *Paragraph
	Table     *Table
}

// Document is the subset converted in both directions.
type Document struct {
	Title  string
	Page   *PageSetup
	Blocks []Block
}

// PlainText concatenates paragraph and table text for tests and previews.
func (d Document) PlainText() string {
	var b []byte
	for _, block := range d.Blocks {
		switch {
		case block.Paragraph != nil:
			b = append(b, paragraphText(block.Paragraph)...)
			b = append(b, '\n')
		case block.Table != nil:
			for _, row := range block.Table.Rows {
				for _, cell := range row.Cells {
					for i := range cell.Paragraphs {
						if i > 0 {
							b = append(b, '\n')
						}
						b = append(b, paragraphText(&cell.Paragraphs[i])...)
					}
					b = append(b, '\t')
				}
				b = append(b, '\n')
			}
		}
	}
	return string(b)
}

func paragraphText(p *Paragraph) string {
	var n int
	for _, run := range p.Runs {
		n += len(run.Text)
	}
	buf := make([]byte, 0, n)
	for _, run := range p.Runs {
		buf = append(buf, run.Text...)
	}
	return string(buf)
}
