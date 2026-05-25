package chunker

import (
	"strings"
	"unicode/utf8"
)

// Chunker splits text into overlapping chunks using a token-aware sliding window.
// strategy: 1000 chars / 200 overlap (configurable).
type Chunker struct {
	size    int
	overlap int
}

func New(size, overlap int) *Chunker {
	if size <= 0 {
		size = 1000
	}
	if overlap < 0 || overlap >= size {
		overlap = 200
	}
	return &Chunker{size: size, overlap: overlap}
}

type TextChunk struct {
	Index      int
	Content    string
	CharStart  int
	CharEnd    int
	TokenCount int
}

// Split splits text into overlapping chunks at sentence boundaries where possible.
func (c *Chunker) Split(text string) []TextChunk {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	// Sentence-boundary split first for cleaner chunks
	sentences := splitSentences(text)

	var chunks []TextChunk
	var buf strings.Builder
	charStart := 0
	idx := 0

	flush := func(start int) {
		content := strings.TrimSpace(buf.String())
		if content == "" {
			return
		}
		chunks = append(chunks, TextChunk{
			Index:      idx,
			Content:    content,
			CharStart:  start,
			CharEnd:    start + utf8.RuneCountInString(content),
			TokenCount: estimateTokens(content),
		})
		idx++
	}

	charPos := 0
	for _, sent := range sentences {
		if buf.Len()+len(sent) > c.size && buf.Len() > 0 {
			flush(charStart)
			// Overlap: keep the last `overlap` characters in buffer
			prev := buf.String()
			buf.Reset()
			if len(prev) > c.overlap {
				overlapText := prev[len(prev)-c.overlap:]
				buf.WriteString(overlapText)
				charStart = charPos - utf8.RuneCountInString(overlapText)
			} else {
				charStart = charPos
			}
		}
		buf.WriteString(sent)
		charPos += utf8.RuneCountInString(sent)
	}
	if buf.Len() > 0 {
		flush(charStart)
	}

	return chunks
}

// splitSentences splits text into sentence-like units.
func splitSentences(text string) []string {
	// Simple regex-free sentence splitter on . ! ? and newlines
	var sentences []string
	var buf strings.Builder

	runes := []rune(text)
	for i, r := range runes {
		buf.WriteRune(r)
		if r == '.' || r == '!' || r == '?' || r == '\n' {
			// Don't split on decimal numbers or abbreviations
			next := ' '
			if i+1 < len(runes) {
				next = runes[i+1]
			}
			if r == '\n' || next == ' ' || next == '\n' || next == '\r' {
				sentences = append(sentences, buf.String())
				buf.Reset()
			}
		}
	}
	if buf.Len() > 0 {
		sentences = append(sentences, buf.String())
	}
	return sentences
}

// estimateTokens approximates token count (1 token ≈ 4 chars for English/Bangla).
func estimateTokens(text string) int {
	return utf8.RuneCountInString(text) / 4
}
