package converter

import (
	"golang.org/x/encoding/ebcdic"

	"github.com/ahm-eng/ebcdic-translator/internal/domain/interfaces"
)

var _ interfaces.EBCDICConverter = (*IBM037Converter)(nil)

type IBM037Converter struct {
	strictMode bool
}

func NewIBM037Converter(strict bool) *IBM037Converter {
	return &IBM037Converter{
		strictMode: strict,
	}
}

// METHOD: ToASCII
// Purpose: convert EBCDIC bytes to ASCII string
// Params:
//
//	data: []byte - EBCDIC byptes from mainframe
//
// Returns:
//
//	string: ASCII/UTF-8 string
//	error: error if conversion fails and strictMode is true
//
// ----------------------------------------------------------------
// Implementation Details:
//  1. ebcdic.IBM037.NewDecoder() creates a decoder
//  2. decoder.Bytes(data) converts EBCDIC -> UTF-8
//  3. If error and strictMode = true, return error
//  4. If error and strictMode = false, return best-effort
//
// ----------------------------------------------------------------
func (c *IBM037Converter) ToASCII(data []byte) (string, error) {
	decoder := ebcdic.IBM037.NewDecoder()

	result, error := decoder.Bytes(data)
	if error != nil {
		if c.strictMode {
			return "", error
		}
		return string(data), nil
	}
	return string(result), nil
}
