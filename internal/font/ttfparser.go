package font

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"sort"
)

// TTFTable represents a font table
type TTFTable struct {
	Tag      [4]byte
	Checksum uint32
	Offset   uint32
	Length   uint32
}

// TTFHeader represents the SFNT header
type TTFHeader struct {
	Version   uint32
	NumTables uint16
	_         [3]uint16 // searchRange, entrySelector, rangeShift
	Tables    []TTFTable
}

// ParseTTFHeader parses the TTF header from font data
func ParseTTFHeader(data []byte) (*TTFHeader, error) {
	if len(data) < 12 {
		return nil, fmt.Errorf("font data too short")
	}

	header := &TTFHeader{
		Version:   binary.BigEndian.Uint32(data[0:4]),
		NumTables: binary.BigEndian.Uint16(data[4:6]),
	}

	// Parse tables
	header.Tables = make([]TTFTable, header.NumTables)
	offset := 12
	for i := uint16(0); i < header.NumTables; i++ {
		if offset+16 > len(data) {
			return nil, fmt.Errorf("invalid table entry")
		}
		
		copy(header.Tables[i].Tag[:], data[offset:offset+4])
		header.Tables[i].Checksum = binary.BigEndian.Uint32(data[offset+4:offset+8])
		header.Tables[i].Offset = binary.BigEndian.Uint32(data[offset+8:offset+12])
		header.Tables[i].Length = binary.BigEndian.Uint32(data[offset+12:offset+16])
		offset += 16
	}

	return header, nil
}

// GetTableData extracts table data from font file
func GetTableData(data []byte, table *TTFTable) ([]byte, error) {
	if int(table.Offset+table.Length) > len(data) {
		return nil, fmt.Errorf("table data out of range")
	}
	return data[table.Offset : table.Offset+table.Length], nil
}

// WriteTTFFont writes a subset font file
// This is a simplified implementation that preserves basic font structure
// Note: This is a placeholder - full font subsetting requires complex table manipulation
func WriteTTFFont(tables map[string][]byte, outputPath string) error {
	// Sort table tags for consistent output
	var tags []string
	for tag := range tables {
		tags = append(tags, tag)
	}
	sort.Strings(tags)

	// Calculate offsets
	numTables := uint16(len(tags))
	headerSize := 12 + int(numTables)*16
	
	// Calculate table offsets (must be 4-byte aligned)
	offset := uint32(headerSize)
	var tableEntries []TTFTable
	
	for _, tag := range tags {
		data := tables[tag]
		length := uint32(len(data))
		
		// Align to 4-byte boundary
		padding := (4 - (length % 4)) % 4
		
		tableEntries = append(tableEntries, TTFTable{
			Tag:      [4]byte{tag[0], tag[1], tag[2], tag[3]},
			Checksum: calculateTableChecksum(data),
			Offset:   offset,
			Length:   length,
		})
		
		offset += length + padding
	}

	// Write font file
	var buf bytes.Buffer
	
	// Write header
	binary.Write(&buf, binary.BigEndian, uint32(0x00010000)) // Version 1.0
	binary.Write(&buf, binary.BigEndian, numTables)
	
	// Calculate searchRange, entrySelector, rangeShift
	searchRange := uint16(1)
	entrySelector := uint16(0)
	for searchRange*2 <= numTables {
		searchRange *= 2
		entrySelector++
	}
	rangeShift := numTables - searchRange
	
	binary.Write(&buf, binary.BigEndian, searchRange)
	binary.Write(&buf, binary.BigEndian, entrySelector)
	binary.Write(&buf, binary.BigEndian, rangeShift)
	
	// Write table entries
	for _, table := range tableEntries {
		buf.Write(table.Tag[:])
		binary.Write(&buf, binary.BigEndian, table.Checksum)
		binary.Write(&buf, binary.BigEndian, table.Offset)
		binary.Write(&buf, binary.BigEndian, table.Length)
	}
	
	// Write table data with padding
	for i, tag := range tags {
		data := tables[tag]
		buf.Write(data)
		
		// Add padding
		padding := (4 - (len(data) % 4)) % 4
		for j := 0; j < padding; j++ {
			buf.WriteByte(0)
		}
		
		// Update checksum in table entry
		tableEntries[i].Checksum = calculateTableChecksum(data)
	}
	
	if err := os.WriteFile(outputPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write font file: %w", err)
	}
	return nil
}

// calculateTableChecksum calculates the checksum for a table
func calculateTableChecksum(data []byte) uint32 {
	var sum uint32
	for i := 0; i < len(data); i += 4 {
		var word uint32
		if i+4 <= len(data) {
			word = binary.BigEndian.Uint32(data[i:])
		} else {
			// Pad with zeros for the last partial word
			padded := make([]byte, 4)
			copy(padded, data[i:])
			word = binary.BigEndian.Uint32(padded)
		}
		sum += word
	}
	return sum
}

