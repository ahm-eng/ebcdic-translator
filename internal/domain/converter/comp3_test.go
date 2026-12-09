package converter

import (
	"testing"
)

func TestCOMP3Unpacker_Unpack(t *testing.T) {
	unpacker := NewCOMP3Unpacker()

	t.Run("Positive number with decimals", func(t *testing.T) {
		data := []byte{0x12, 0x34, 0x5C}
		expected := 123.45

		result, err := unpacker.Unpack(data, 2)
		if err != nil {
			t.Fatalf("expected %v, result %v", expected, result)
		}
		if result != expected {
			t.Errorf("expected %v, result %v", expected, result)
		}
	})
}
