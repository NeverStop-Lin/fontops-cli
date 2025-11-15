package font

import (
	"fmt"
	"os"
)

// SubsetResult contains the result of a subset operation
type SubsetResult struct {
	Status          string `json:"status"`
	InputFile       string `json:"input_file"`
	OutputFile      string `json:"output_file"`
	OriginalSize    int64  `json:"original_size"`
	SubsetSize      int64  `json:"subset_size"`
	OriginalGlyphs  int    `json:"original_glyphs"`
	SubsetGlyphs    int    `json:"subset_glyphs"`
	RemovedGlyphs   int    `json:"removed_glyphs"`
}

// Writer handles writing subset font files
type Writer struct {
	reader *Reader
}

// NewWriter creates a new font writer
func NewWriter(reader *Reader) *Writer {
	return &Writer{
		reader: reader,
	}
}

// WriteSubset writes a subset font to a file
// Note: This is a simplified implementation that preserves the original font structure
// Full subsetting would require complex table manipulation (cmap, glyf, loca, maxp, etc.)
func (w *Writer) WriteSubset(outputPath string, glyphSet *GlyphSet) (*SubsetResult, error) {
	font := w.reader.GetFont()
	if font == nil {
		return nil, fmt.Errorf("font not loaded")
	}

	// Get original file size
	inputPath := w.reader.GetFontPath()
	originalSize := int64(len(w.reader.GetFontData()))
	if inputPath != "" {
		if info, err := os.Stat(inputPath); err == nil {
			originalSize = info.Size()
		}
	}

	originalGlyphs := int(font.NumGlyphs())
	subsetGlyphs := len(glyphSet.GetGlyphs())
	
	// Create subsetter and generate subset font
	subsetter := NewFontSubsetter(w.reader)
	if err := subsetter.SubsetFont(outputPath, glyphSet); err != nil {
		return nil, fmt.Errorf("failed to create subset font: %w", err)
	}
	
	// Get output file size
	subsetSize := int64(0)
	if info, err := os.Stat(outputPath); err == nil {
		subsetSize = info.Size()
	}

	result := &SubsetResult{
		Status:         "success",
		InputFile:      inputPath,
		OutputFile:     outputPath,
		OriginalSize:   originalSize,
		SubsetSize:     subsetSize,
		OriginalGlyphs: originalGlyphs,
		SubsetGlyphs:   subsetGlyphs,
		RemovedGlyphs:  originalGlyphs - subsetGlyphs,
	}

	return result, nil
}

