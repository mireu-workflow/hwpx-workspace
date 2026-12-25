package ooxml_test

import (
	"strings"
	"testing"

	"hwpx-workspace/internal/docmodel"
	"hwpx-workspace/internal/ooxml"
)

func TestRoundTrip(t *testing.T) {
	src := docmodel.Document{
		Page: &docmodel.PageSetup{
			Width:        59528,
			Height:       84188,
			MarginTop:    5670,
			MarginBottom: 4250,
			MarginLeft:   8505,
			MarginRight:  8505,
			MarginHeader: 4250,
			MarginFooter: 4250,
		},
		Blocks: []docmodel.Block{
			{Paragraph: &docmodel.Paragraph{
				Align:   docmodel.AlignRight,
				Heading: 2,
				Runs:    []docmodel.Run{{Text: "안녕", Underline: true, FontSize: 1400}},
			}},
			{Table: &docmodel.Table{
				Width:     42520,
				ColWidths: []int{10000, 10000, 22520},
				Rows: []docmodel.TableRow{
					{
						Height: 1200,
						Cells: []docmodel.Cell{
							{RowSpan: 3, Width: 10000, VAlign: docmodel.VAlignCenter, Paragraphs: []docmodel.Paragraph{{Align: docmodel.AlignCenter, Runs: []docmodel.Run{{Text: "(사 진)"}}}}},
							{Width: 10000, FillColor: "#D9D9D9", VAlign: docmodel.VAlignCenter, Paragraphs: []docmodel.Paragraph{{Align: docmodel.AlignCenter, Runs: []docmodel.Run{{Text: "성 명", Bold: true}}}}},
							{Width: 22520, Paragraphs: []docmodel.Paragraph{{Runs: []docmodel.Run{{Text: "홍길동"}}}}},
						},
					},
					{
						Height: 1200,
						Cells: []docmodel.Cell{
							{Width: 10000, FillColor: "#D9D9D9", Paragraphs: []docmodel.Paragraph{{Align: docmodel.AlignCenter, Runs: []docmodel.Run{{Text: "이 메 일", Bold: true}}}}},
							{Width: 22520, Paragraphs: []docmodel.Paragraph{{Runs: []docmodel.Run{{Text: "hong@example.com"}}}}},
						},
					},
					{
						Height: 2000,
						Cells: []docmodel.Cell{
							{ColSpan: 2, Width: 32520, Paragraphs: []docmodel.Paragraph{{Runs: []docmodel.Run{{Text: "서울시"}}}}},
						},
					},
				},
			}},
			{Paragraph: &docmodel.Paragraph{
				Align:     docmodel.AlignCenter,
				PageBreak: true,
				Runs:      []docmodel.Run{{Text: "자기소개서", Bold: true, FontSize: 2200}},
			}},
		},
	}
	raw, err := ooxml.Write(src)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ooxml.Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Page == nil || got.Page.Width != 59530 || got.Page.Height != 84190 || got.Page.MarginLeft != 8505 {
		t.Fatalf("page setup mismatch: %+v", got.Page)
	}
	text := got.PlainText()
	for _, want := range []string{"안녕", "(사 진)", "성 명", "홍길동", "이 메 일", "서울시", "자기소개서"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
	if got.Blocks[0].Paragraph.Heading != 2 || !got.Blocks[0].Paragraph.Runs[0].Underline || got.Blocks[0].Paragraph.Runs[0].FontSize != 1400 {
		t.Fatalf("style lost: %+v", got.Blocks[0].Paragraph)
	}
	if got.Blocks[0].Paragraph.Align != docmodel.AlignRight {
		t.Fatalf("align = %s", got.Blocks[0].Paragraph.Align)
	}
	tbl := got.Blocks[1].Table
	if tbl == nil || len(tbl.Rows) != 3 {
		t.Fatalf("table rows mismatch: %+v", tbl)
	}
	if tbl.Rows[0].Cells[0].RowSpan != 3 {
		t.Fatalf("rowspan = %d, want 3", tbl.Rows[0].Cells[0].RowSpan)
	}
	if tbl.Rows[2].Cells[0].ColSpan != 2 {
		t.Fatalf("colspan = %d, want 2", tbl.Rows[2].Cells[0].ColSpan)
	}
	if tbl.Rows[0].Cells[1].FillColor != "#D9D9D9" {
		t.Fatalf("fillColor = %q, want #D9D9D9", tbl.Rows[0].Cells[1].FillColor)
	}
	if tbl.Rows[0].Height != 1200 || tbl.Rows[2].Height != 2000 {
		t.Fatalf("row heights lost: %d, %d", tbl.Rows[0].Height, tbl.Rows[2].Height)
	}
	if !got.Blocks[2].Paragraph.PageBreak {
		t.Fatal("page break was not preserved")
	}
}
