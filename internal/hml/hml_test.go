package hml_test

import (
	"strings"
	"testing"

	"hwpx-workspace/internal/config"
	"hwpx-workspace/internal/docmodel"
	"hwpx-workspace/internal/hml"
)

func TestRoundTripParagraphTableAndBold(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("AUTH_MODE", "off")
	src := docmodel.Document{
		Title: "메모",
		Page: &docmodel.PageSetup{
			Width:        59528,
			Height:       84188,
			MarginTop:    5668,
			MarginBottom: 4252,
			MarginLeft:   8504,
			MarginRight:  8504,
			MarginHeader: 4252,
			MarginFooter: 4252,
		},
		Blocks: []docmodel.Block{
			{Paragraph: &docmodel.Paragraph{
				Align:   docmodel.AlignCenter,
				Heading: 1,
				Runs:    []docmodel.Run{{Text: "제목", Bold: true, FontSize: 2400}, {Text: "본문", Italic: true}},
			}},
			{Table: &docmodel.Table{
				Width:     42520,
				ColWidths: []int{10000, 10000, 22520},
				Rows: []docmodel.TableRow{
					{
						Height: 1000,
						Cells: []docmodel.Cell{
							{RowSpan: 2, Width: 10000, VAlign: docmodel.VAlignCenter, Paragraphs: []docmodel.Paragraph{{Align: docmodel.AlignCenter, Runs: []docmodel.Run{{Text: "(사 진)"}}}}},
							{Width: 10000, FillColor: "#D9D9D9", VAlign: docmodel.VAlignCenter, Paragraphs: []docmodel.Paragraph{{Align: docmodel.AlignCenter, Runs: []docmodel.Run{{Text: "성 명", Bold: true}}}}},
							{Width: 22520, Paragraphs: []docmodel.Paragraph{{Runs: []docmodel.Run{{Text: "홍길동"}}}}},
						},
					},
					{
						Height: 1000,
						Cells: []docmodel.Cell{
							{Width: 10000, FillColor: "#D9D9D9", Paragraphs: []docmodel.Paragraph{{Align: docmodel.AlignCenter, Runs: []docmodel.Run{{Text: "이 메 일", Bold: true}}}}},
							{Width: 22520, Paragraphs: []docmodel.Paragraph{{Runs: []docmodel.Run{{Text: "hong@example.com"}}}}},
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
	raw, err := hml.Write(src, cfg.HML)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `Version="2.91"`) || strings.Contains(string(raw), "<!DOCTYPE") {
		t.Fatalf("hml profile mismatch: %s", raw[:80])
	}
	got, err := hml.Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Page == nil || got.Page.Width != 59528 || got.Page.Height != 84188 || got.Page.MarginLeft != 8504 {
		t.Fatalf("page setup lost: %+v", got.Page)
	}
	text := got.PlainText()
	for _, want := range []string{"제목", "본문", "(사 진)", "성 명", "홍길동", "이 메 일", "자기소개서"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
	if !got.Blocks[0].Paragraph.Runs[0].Bold || got.Blocks[0].Paragraph.Runs[0].FontSize != 2400 {
		t.Fatalf("run style lost: %+v", got.Blocks[0].Paragraph.Runs[0])
	}
	if got.Blocks[0].Paragraph.Align != docmodel.AlignCenter {
		t.Fatalf("align = %s", got.Blocks[0].Paragraph.Align)
	}
	tbl := got.Blocks[1].Table
	if tbl == nil || len(tbl.Rows) != 2 {
		t.Fatalf("table rows mismatch: %+v", tbl)
	}
	if tbl.Rows[0].Cells[0].RowSpan != 2 {
		t.Fatalf("rowspan = %d, want 2", tbl.Rows[0].Cells[0].RowSpan)
	}
	if tbl.Rows[0].Cells[1].FillColor != "#D9D9D9" {
		t.Fatalf("fillColor = %q, want #D9D9D9", tbl.Rows[0].Cells[1].FillColor)
	}
	if tbl.Rows[0].Cells[0].Width != 10000 || tbl.Rows[0].Cells[2].Width != 22520 {
		t.Fatalf("cell widths lost: %d, %d", tbl.Rows[0].Cells[0].Width, tbl.Rows[0].Cells[2].Width)
	}
	if !got.Blocks[2].Paragraph.PageBreak {
		t.Fatal("page break was not preserved")
	}
}
