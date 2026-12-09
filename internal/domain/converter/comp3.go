package converter

import (
	"fmt"
	"math"

	"github.com/ahm-eng/ebcdic-translator/internal/domain/interfaces"
)

var _ interfaces.COMP3Converter = (*COMP3Unpacker)(nil)

type COMP3Unpacker struct{}

func NewCOMP3Unpacker() *COMP3Unpacker {
	return &COMP3Unpacker{}
}

func (u *COMP3Unpacker) Unpack(data []byte, decimalPlaces int) (float64, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("comp3: empty data")
	}

	var rawValue int64
	lastIdx := len(data) - 1

	for i, b := range data {
		high := (b >> 4) & 0x0F
		low := b & 0x0F

		if high > 9 {
			return 0, fmt.Errorf("comp3: invalid high digit")
		}
		rawValue = rawValue*10 + int64(high)

		if i < lastIdx {
			if low > 9 {
				return 0, fmt.Errorf("comp3: invalid low digit")
			}
			rawValue = rawValue*10 + int64(low)
		} else {
			if low == 0x0D || low == 0x0B {
				rawValue = -rawValue
			} else if low != 0x0C && low != 0x0F && low != 0x0A && low != 0x0E {
				return 0, fmt.Errorf("comp3: invalid sign")
			}
		}
	}

	if decimalPlaces > 0 {
		return float64(rawValue) / math.Pow10(decimalPlaces), nil
	}
	return float64(rawValue), nil
}
