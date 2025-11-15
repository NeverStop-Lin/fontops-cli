package font

import (
	"fmt"
	"unicode/utf8"

	"golang.org/x/image/font/sfnt"
)

// SubsetOptions contains options for font subsetting
type SubsetOptions struct {
	KeepChars    []rune // Characters to keep (mutually exclusive with RemoveChars)
	RemoveChars  []rune // Characters to remove (mutually exclusive with KeepChars)
	KeepNotDef   bool   // Keep the .notdef glyph (default: true)
}

// GlyphSet represents a set of glyphs to include in the subset
type GlyphSet struct {
	glyphIndices map[uint16]bool
	reader       *Reader
}

// NewGlyphSet creates a new glyph set from the font reader
func NewGlyphSet(reader *Reader) *GlyphSet {
	return &GlyphSet{
		glyphIndices: make(map[uint16]bool),
		reader:       reader,
	}
}

// AddGlyph adds a glyph index to the set
func (gs *GlyphSet) AddGlyph(gid uint16) {
	gs.glyphIndices[gid] = true
}

// HasGlyph checks if a glyph index is in the set
func (gs *GlyphSet) HasGlyph(gid uint16) bool {
	return gs.glyphIndices[gid]
}

// GetGlyphs returns all glyph indices in the set
func (gs *GlyphSet) GetGlyphs() []uint16 {
	glyphs := make([]uint16, 0, len(gs.glyphIndices))
	for gid := range gs.glyphIndices {
		glyphs = append(glyphs, gid)
	}
	return glyphs
}

// BuildSubsetGlyphSet builds a set of glyph indices to keep based on the options
func BuildSubsetGlyphSet(reader *Reader, options SubsetOptions) (*GlyphSet, error) {
	gs := NewGlyphSet(reader)
	font := reader.GetFont()
	buf := reader.GetBuffer()
	
	// Always keep glyph 0 (.notdef)
	if options.KeepNotDef {
		gs.AddGlyph(0)
	}

	if len(options.KeepChars) > 0 {
		// Keep mode: only keep specified characters
		for _, rn := range options.KeepChars {
			gid, err := font.GlyphIndex(buf, rn)
			if err != nil || gid == 0 {
				continue
			}
			gidUint16 := uint16(gid)
			gs.AddGlyph(gidUint16)
			
			// Add composite glyph dependencies
			if err := addCompositeDependencies(font, buf, gs, gidUint16); err != nil {
				return nil, fmt.Errorf("failed to add composite dependencies for character %U: %w", rn, err)
			}
		}
	} else if len(options.RemoveChars) > 0 {
		// Remove mode: keep all except specified characters
		removeGlyphs := make(map[uint16]bool)
		
		for _, rn := range options.RemoveChars {
			gid, err := font.GlyphIndex(buf, rn)
			if err != nil || gid == 0 {
				continue
			}
			removeGlyphs[uint16(gid)] = true
		}
		
		// Add all glyphs except those to be removed
		numGlyphs := int(font.NumGlyphs())
		for gid := uint16(0); gid < uint16(numGlyphs); gid++ {
			if !removeGlyphs[gid] {
				gs.AddGlyph(gid)
			}
		}
	} else {
		return nil, fmt.Errorf("either KeepChars or RemoveChars must be specified")
	}

	return gs, nil
}

// addCompositeDependencies recursively adds composite glyph dependencies
// Note: This is a placeholder implementation. Full composite glyph handling
// requires parsing the glyf table directly to extract component references.
func addCompositeDependencies(font *sfnt.Font, buf *sfnt.Buffer, gs *GlyphSet, gid uint16) error {
	if gs.HasGlyph(gid) {
		return nil // Already processed
	}
	
	// For now, we skip composite glyph dependency extraction
	// as it requires low-level table parsing which is complex.
	// The subset will work but may miss some composite glyph components.
	return nil
}

// ParseCharsFromString parses a string into runes
func ParseCharsFromString(s string) []rune {
	var runes []rune
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		if r == utf8.RuneError {
			break
		}
		runes = append(runes, r)
		s = s[size:]
	}
	return runes
}

// ParseCodepoints parses a comma-separated list of Unicode codepoints
func ParseCodepoints(s string) ([]rune, error) {
	var runes []rune
	start := 0
	
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			if i > start {
				var cp int32
				n, err := fmt.Sscanf(s[start:i], "%d", &cp)
				if err != nil || n != 1 {
					return nil, fmt.Errorf("invalid codepoint: %s", s[start:i])
				}
				if cp < 0 || cp > 0x10FFFF {
					return nil, fmt.Errorf("codepoint out of range: %d", cp)
				}
				runes = append(runes, rune(cp))
			}
			start = i + 1
		}
	}
	
	return runes, nil
}

