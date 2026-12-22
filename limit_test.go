package docconv

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
)

// zipWithOversizedXML returns a zip whose named file is valid XML that
// decompresses to more than maxBytes.
func zipWithOversizedXML(t *testing.T, name, root string) *bytes.Reader {
	t.Helper()

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"<" + root + ">", strings.Repeat(" ", maxBytes), "</" + root + ">"} {
		if _, err := io.WriteString(w, s); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func TestOOXMLContentTypesSizeLimit(t *testing.T) {
	converters := map[string]func(io.Reader) (string, map[string]string, error){
		"docx": ConvertDocx,
		"pptx": ConvertPptx,
	}
	for name, convert := range converters {
		t.Run(name, func(t *testing.T) {
			_, _, err := convert(zipWithOversizedXML(t, "[Content_Types].xml", "Types"))
			var syntaxErr *xml.SyntaxError
			if !errors.As(err, &syntaxErr) {
				t.Errorf("got error = %v, want *xml.SyntaxError", err)
			}
		})
	}
}

func TestODTSizeLimit(t *testing.T) {
	for _, name := range []string{"content.xml", "meta.xml"} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := ConvertODT(zipWithOversizedXML(t, name, "doc")); err == nil {
				t.Error("got no error, want one for truncated XML")
			}
		})
	}
}
