package font

import (
	"fmt"
	"os"

	"golang.org/x/image/font/sfnt"
)

// FontInfo represents information about a font file
type FontInfo struct {
	FontPath   string        `json:"font_path"`
	FontName   string        `json:"font_name"`
	TotalGlyphs int          `json:"total_glyphs"`
	Characters []CharInfo    `json:"characters"`
}

// CharInfo represents information about a character in the font
type CharInfo struct {
	Code    int32  `json:"code"`
	Char    string `json:"char"`
	GlyphID uint16 `json:"glyph_id"`
}

// Reader handles reading and parsing font files
type Reader struct {
	font     *sfnt.Font
	buf      *sfnt.Buffer
	fontPath string
	fontData []byte
}

// NewReader creates a new font reader for the given file
func NewReader(fontPath string) (*Reader, error) {
	fontData, err := os.ReadFile(fontPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read font file: %w", err)
	}

	font, err := sfnt.Parse(fontData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse font file: %w", err)
	}

	return &Reader{
		font:     font,
		buf:      &sfnt.Buffer{},
		fontPath: fontPath,
		fontData: fontData,
	}, nil
}

// GetFontInfo extracts all character information from the font
func (r *Reader) GetFontInfo(fontPath string) (*FontInfo, error) {
	var fontName string
	if r.font != nil {
		name, err := r.font.Name(r.buf, sfnt.NameIDFamily)
		if err == nil {
			fontName = name
		}
	}

	var characters []CharInfo
	
	// Get all glyphs count
	numGlyphs := r.font.NumGlyphs()
	
	// Iterate through Unicode code points to find supported characters
	// We check Unicode range from 0x0020 to 0xFFFF (basic multilingual plane)
	for code := rune(0x0020); code <= 0xFFFF; code++ {
		gid, err := r.font.GlyphIndex(r.buf, code)
		if err != nil || gid == 0 {
			continue
		}
		
		characters = append(characters, CharInfo{
			Code:    int32(code),
			Char:    string(code),
			GlyphID: uint16(gid),
		})
	}

	// Also check some common extended Unicode ranges
	for code := rune(0x10000); code <= 0x10FFFF; code++ {
		gid, err := r.font.GlyphIndex(r.buf, code)
		if err != nil || gid == 0 {
			continue
		}
		
		characters = append(characters, CharInfo{
			Code:    int32(code),
			Char:    string(code),
			GlyphID: uint16(gid),
		})
	}

	return &FontInfo{
		FontPath:    fontPath,
		FontName:    fontName,
		TotalGlyphs: int(numGlyphs),
		Characters:  characters,
	}, nil
}

// GetGlyphIndex returns the glyph index for a given rune
func (r *Reader) GetGlyphIndex(rn rune) (uint16, error) {
	gid, err := r.font.GlyphIndex(r.buf, rn)
	if err != nil {
		return 0, err
	}
	return uint16(gid), nil
}

// GetFont returns the underlying sfnt.Font
func (r *Reader) GetFont() *sfnt.Font {
	return r.font
}

// GetBuffer returns the buffer for glyph operations
func (r *Reader) GetBuffer() *sfnt.Buffer {
	return r.buf
}

// GetFontPath returns the font file path
func (r *Reader) GetFontPath() string {
	return r.fontPath
}

// GetFontData returns the raw font data
func (r *Reader) GetFontData() []byte {
	return r.fontData
}

