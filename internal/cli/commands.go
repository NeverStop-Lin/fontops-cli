package cli

import (
	"fontops/internal/font"
	"fmt"
	"os"
)

// ListCommand handles the list command
func ListCommand(fontPath string) error {
	if _, err := os.Stat(fontPath); os.IsNotExist(err) {
		return fmt.Errorf("font file not found: %s", fontPath)
	}

	reader, err := font.NewReader(fontPath)
	if err != nil {
		return fmt.Errorf("failed to load font: %w", err)
	}

	fontInfo, err := reader.GetFontInfo(fontPath)
	if err != nil {
		return fmt.Errorf("failed to extract font info: %w", err)
	}

	return OutputJSON(fontInfo)
}

// SubsetCommand handles the subset command
func SubsetCommand(inputPath, outputPath string, options font.SubsetOptions) error {
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("input font file not found: %s", inputPath)
	}

	reader, err := font.NewReader(inputPath)
	if err != nil {
		return fmt.Errorf("failed to load font: %w", err)
	}

	// Build glyph set based on options
	glyphSet, err := font.BuildSubsetGlyphSet(reader, options)
	if err != nil {
		return fmt.Errorf("failed to build glyph set: %w", err)
	}

	// Create writer and write subset
	writer := font.NewWriter(reader)
	result, err := writer.WriteSubset(outputPath, glyphSet)
	if err != nil {
		return fmt.Errorf("failed to write subset font: %w", err)
	}

	return OutputJSON(result)
}

