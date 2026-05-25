package pdf

import "io"

// Generator converts text/HTML content to a PDF byte stream.
type Generator interface {
	Generate(content string) (io.Reader, error)
}
