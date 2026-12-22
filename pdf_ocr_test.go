//go:build ocr
// +build ocr

package docconv

import (
	"os"
	"path/filepath"
	"testing"
)

const pdfWithoutFonts = `%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 99 99]>>endobj
trailer<</Root 1 0 R>>
`

const pdfWithFont = `%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 99 99]/Resources<</Font<</F1 4 0 R>>>>>>endobj
4 0 obj<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>endobj
trailer<</Root 1 0 R>>
`

func TestPDFHasImage(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		content  string
		want     bool
	}{
		{"no fonts", "plain.pdf", pdfWithoutFonts, true},
		{"font", "plain.pdf", pdfWithFont, false},
		{"punctuation, no fonts", "report; $5 & (1).pdf", pdfWithoutFonts, true},
		{"punctuation, font", "report; $5 & (1).pdf", pdfWithFont, false},
		{"spaces and quotes, no fonts", "it's \"a\" b.pdf", pdfWithoutFonts, true},
		{"spaces and quotes, font", "it's \"a\" b.pdf", pdfWithFont, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tt.filename)
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := PDFHasImage(path); got != tt.want {
				t.Errorf("PDFHasImage() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPDFHasImageMissingFile(t *testing.T) {
	if PDFHasImage(filepath.Join(t.TempDir(), "missing.pdf")) {
		t.Error("PDFHasImage() = true, want false for a missing file")
	}
}
