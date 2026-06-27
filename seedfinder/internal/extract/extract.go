package extract

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
	"github.com/xuri/excelize/v2"
)

var (
	scriptTagRe = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	styleTagRe  = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	htmlStrip   = regexp.MustCompile(`(?is)<[^>]+>`)
	rtfGroupRe  = regexp.MustCompile(`(?i)\\[a-z]+\d* ?`)
	rtfHexRe    = regexp.MustCompile(`\\'[0-9a-fA-F]{2}`)
)

// SupportedExtensions maps file extensions to extraction strategy.
var SupportedExtensions = map[string]bool{
	".txt": true, ".md": true, ".rtf": true, ".pdf": true,
	".xls": true, ".xlsx": true, ".csv": true, ".tsv": true,
	".json": true, ".xml": true, ".html": true, ".htm": true,
	".doc": true, ".docx": true, ".log": true, ".yaml": true,
	".yml": true, ".ini": true, ".cfg": true, ".conf": true,
	".odt": true, ".ods": true, ".pptx": true, ".epub": true,
	".sql": true, ".bat": true, ".sh": true, ".ps1": true,
	".env": true, ".notes": true, ".bak": true, ".dat": true,
	".rst": true, ".tex": true, ".org": true, ".toml": true,
}

// Extract reads textual content from a file based on its extension.
func Extract(path string, maxBytes int64) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("is directory")
	}
	if maxBytes > 0 && info.Size() > maxBytes {
		return "", fmt.Errorf("file too large: %d bytes", info.Size())
	}

	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".pdf":
		return extractPDF(path)
	case ".rtf":
		return extractRTF(path)
	case ".xlsx", ".xlsm", ".xls":
		return extractExcel(path)
	case ".docx", ".pptx", ".odt", ".ods", ".epub":
		return extractZIPXML(path)
	case ".html", ".htm":
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return stripHTML(string(data)), nil
	default:
		return extractPlain(path)
	}
}

func extractPlain(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		if isBinary(data) {
			return "", fmt.Errorf("binary file")
		}
		return string(data), nil
	}
	return string(data), nil
}

func isBinary(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}
	nulls := 0
	for _, b := range sample {
		if b == 0 {
			nulls++
		}
	}
	return float64(nulls)/float64(len(sample)) > 0.01
}

func extractPDF(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var buf strings.Builder
	total := r.NumPage()
	for i := 1; i <= total; i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}
		buf.WriteString(text)
		buf.WriteByte('\n')
	}
	return buf.String(), nil
}

func extractRTF(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s := string(data)
	s = rtfHexRe.ReplaceAllStringFunc(s, func(m string) string {
		if len(m) >= 4 {
			var b byte
			fmt.Sscanf(m[2:], "%x", &b)
			return string([]byte{b})
		}
		return ""
	})
	s = rtfGroupRe.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "{", " ")
	s = strings.ReplaceAll(s, "}", " ")
	s = strings.ReplaceAll(s, "\\", " ")
	return s, nil
}

func extractExcel(path string) (string, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var buf strings.Builder
	for _, sheet := range f.GetSheetList() {
		rows, err := f.GetRows(sheet)
		if err != nil {
			continue
		}
		for _, row := range rows {
			buf.WriteString(strings.Join(row, "\t"))
			buf.WriteByte('\n')
		}
	}
	return buf.String(), nil
}

func extractZIPXML(path string) (string, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return extractPlain(path)
	}
	defer r.Close()

	var buf strings.Builder
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := strings.ToLower(f.Name)
		if !strings.HasSuffix(name, ".xml") && !strings.HasSuffix(name, ".rels") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			continue
		}
		buf.Write(stripXMLTags(data))
		buf.WriteByte('\n')
	}
	result := buf.String()
	if strings.TrimSpace(result) == "" {
		return extractPlain(path)
	}
	return result, nil
}

func stripXMLTags(data []byte) []byte {
	var out bytes.Buffer
	inTag := false
	for _, b := range data {
		switch {
		case b == '<':
			inTag = true
		case b == '>':
			inTag = false
			out.WriteByte(' ')
		case !inTag:
			if b == '\n' || b == '\r' || b == '\t' {
				out.WriteByte(' ')
			} else {
				out.WriteByte(b)
			}
		}
	}
	return out.Bytes()
}

func stripHTML(s string) string {
	s = scriptTagRe.ReplaceAllString(s, " ")
	s = styleTagRe.ReplaceAllString(s, " ")
	s = htmlStrip.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	s = strings.ReplaceAll(s, "&amp;", "&")
	return s
}

// ShouldScan returns whether a file should be scanned.
func ShouldScan(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	if SupportedExtensions[ext] {
		return true
	}
	if ext == "" {
		return true
	}
	return false
}
