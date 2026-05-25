package pdf

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"time"
)

// TextPDFGenerator is a plain-text stub that wraps content in a minimal PDF-like envelope.
// Replace this implementation with wkhtmltopdf or chromedp for real PDF output.
//
// To integrate chromedp:
//   ctx, cancel := chromedp.NewContext(context.Background())
//   defer cancel()
//   var pdfBuf []byte
//   chromedp.Run(ctx, chromedp.Navigate("about:blank"),
//       chromedp.ActionFunc(func(ctx context.Context) error {
//           return page.SetDocumentContent("", htmlContent).Do(ctx)
//       }),
//       chromedp.ActionFunc(func(ctx context.Context) error {
//           var err error
//           pdfBuf, _, err = page.PrintToPDF().Do(ctx)
//           return err
//       }),
//   )
//
// To integrate wkhtmltopdf via exec.Command:
//   cmd := exec.CommandContext(ctx, "wkhtmltopdf", "--quiet", "-", "-")
//   cmd.Stdin = strings.NewReader(htmlContent)
//   out, err := cmd.Output()
type TextPDFGenerator struct{}

func NewTextPDFGenerator() *TextPDFGenerator {
	return &TextPDFGenerator{}
}

func (g *TextPDFGenerator) Generate(content string) (io.Reader, error) {
	// Minimal stub: emits a text file with a PDF-like header.
	// In production, replace with a real PDF library (chromedp, wkhtmltopdf, gofpdf).
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%%PDF-1.4 (text stub — replace with real renderer)\n")
	fmt.Fprintf(&buf, "%% Generated: %s\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(&buf, "%% ================================================================\n\n")
	buf.WriteString(strings.ReplaceAll(content, "\r\n", "\n"))
	return &buf, nil
}
