package convert_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hwpx-workspace/internal/config"
	"hwpx-workspace/internal/convert"
	"hwpx-workspace/internal/docmodel"
	"hwpx-workspace/internal/ooxml"
)

func TestPipelineUsesRhwp(t *testing.T) {
	bin := writeFakeRhwp(t)
	t.Setenv("RHWP_BIN", bin)
	t.Setenv("AUTH_MODE", "off")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	svc := convert.New(cfg)
	docx, err := ooxml.Write(docmodel.Document{Blocks: []docmodel.Block{{
		Paragraph: &docmodel.Paragraph{Runs: []docmodel.Run{{Text: "브리지"}}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	hwpx, err := svc.DocxToHWPX(context.Background(), docx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(hwpx), "브리지") {
		t.Fatal("rhwp export-hwpx did not receive the HML")
	}
	back, err := svc.HWPXToDocx(context.Background(), hwpx)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := ooxml.Read(back)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc.PlainText(), "rhwp-hml") {
		t.Fatalf("import text = %q", doc.PlainText())
	}
}

func writeFakeRhwp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "rhwp")
	script := `#!/bin/sh
set -eu
if [ "$1" = "--version" ]; then
  echo "rhwp vtest"
  exit 0
fi
if [ "$1" = "export-hwpx" ]; then
  cp "$2" "$3"
  exit 0
fi
if [ "$1" = "export-hml" ]; then
  cat > "$4" << 'EOF'
<?xml version="1.0" encoding="UTF-8" standalone="no" ?>
<HWPML Style="embed" SubVersion="10.0.0.0" Version="2.91"><HEAD SecCnt="1"><MAPPINGTABLE><PARASHAPELIST Count="1"><PARASHAPE Align="Left" Id="0"></PARASHAPE></PARASHAPELIST><CHARSHAPELIST Count="1"><CHARSHAPE Id="0" Height="1000"><BOLD/></CHARSHAPE></CHARSHAPELIST></MAPPINGTABLE></HEAD><BODY><SECTION Id="0"><P ParaShape="0"><TEXT CharShape="0"><CHAR>rhwp-hml</CHAR></TEXT></P></SECTION></BODY></HWPML>
EOF
  exit 0
fi
echo "unexpected: $*" >&2
exit 2
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
