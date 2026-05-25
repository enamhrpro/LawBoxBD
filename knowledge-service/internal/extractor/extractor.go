package extractor

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
)

// ExtractText returns the plain text content of the file at filePath.
// Supported types: pdf (requires pdftotext), docx/doc, txt, md/markdown.
func ExtractText(filePath string) (string, error) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filePath), "."))
	switch ext {
	case "pdf":
		return extractPDF(filePath)
	case "docx", "doc":
		return extractDOCX(filePath)
	case "txt", "md", "markdown":
		return extractTXT(filePath)
	default:
		return "", fmt.Errorf("unsupported file extension: .%s", ext)
	}
}

// extractPDF uses pdftotext (poppler-utils) — works best for text-based law PDFs.
func extractPDF(path string) (string, error) {
	// "-" as output writes to stdout
	out, err := exec.Command("pdftotext", "-layout", "-enc", "UTF-8", path, "-").Output()
	if err != nil {
		// Fallback: try without -layout flag (some PDFs need this)
		out, err = exec.Command("pdftotext", "-enc", "UTF-8", path, "-").Output()
		if err != nil {
			return "", fmt.Errorf("pdftotext failed: %w", err)
		}
	}
	return cleanText(string(out)), nil
}

// extractDOCX unpacks the DOCX (ZIP) and parses word/document.xml.
func extractDOCX(path string) (string, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return "", fmt.Errorf("open docx: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		defer rc.Close()

		raw, err := io.ReadAll(rc)
		if err != nil {
			return "", err
		}
		return cleanText(parseDocumentXML(raw)), nil
	}
	return "", fmt.Errorf("word/document.xml not found in %s", path)
}

// parseDocumentXML extracts text from Word's document.xml,
// inserting newlines at paragraph (<w:p>) boundaries.
func parseDocumentXML(data []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var sb strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			// w:p = paragraph → newline separator
			if t.Name.Local == "p" && t.Name.Space != "" {
				sb.WriteByte('\n')
			}
		case xml.CharData:
			sb.Write([]byte(t))
		}
	}
	return sb.String()
}

func extractTXT(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return cleanText(string(raw)), nil
}

// cleanText normalises whitespace: collapses runs of blank lines,
// trims trailing spaces per line, and removes non-printable characters.
func cleanText(s string) string {
	var sb strings.Builder
	blankRun := 0
	for _, line := range strings.Split(s, "\n") {
		// Remove non-printable chars (except tab)
		line = strings.Map(func(r rune) rune {
			if r == '\t' || unicode.IsPrint(r) {
				return r
			}
			return -1
		}, line)
		line = strings.TrimRight(line, " \t")

		if line == "" {
			blankRun++
			if blankRun <= 2 {
				sb.WriteByte('\n')
			}
		} else {
			blankRun = 0
			sb.WriteString(line)
			sb.WriteByte('\n')
		}
	}
	return strings.TrimSpace(sb.String())
}
