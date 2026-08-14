package converter

import (
	"testing"
)

// TEST: TestIBM037Converter_ToASCII
// Purpose: verify that EBCDIC bytes correctly convert to ASCII
func TestIBM037Converter_ToASCII(t *testing.T) {
	// new converter instance >> false = non-strict mode/no error on invald chars
	conv := NewIBM037Converter(false)

	// EBCDIC IBM037 hex values for "TRANSLATE":
	// T=0xE3 R=0xD9 A=0xC1 N=0xD5 S=0xE2 L=0xD3 A=0xC1 T=0xE3 E=0xC5
	t.Run("Uppercase letters", func(t *testing.T) {
		// prepare test data
		ebcdicData := []byte{0xE3, 0xD9, 0xC1, 0xD5, 0xE2, 0xD3, 0xC1, 0xE3, 0xC5}
		expected := "TRANSLATE"

		// call conversion function
		result, error := conv.ToASCII(ebcdicData)

		// verify results
		if error != nil {
			t.Fatalf("Unexpected error: %v", error)
		}
		if result != expected {
			t.Error("Expected '%s', got '%s', expected, result")
		}
	})
	// EBCDIC IMB037 hex values for "12345":
	// 1=0xF1, 2=0xF2, 3=0xF3, 4=0xF4, 5=0xF5
	t.Run("Numbers", func(t *testing.T) {
		ebcdicData := []byte{0xF1, 0xF2, 0xF3, 0xF4, 0xF5}
		expected := "12345"

		result, error := conv.ToASCII(ebcdicData)

		if error != nil {
			t.Fatalf("Unexpected error: %v", error)
		}
		if result != expected {
			t.Error("Expected '%s', got '%s', expected, result")
		}
	})
	t.Run("Mixed letters and numbers", func(t *testing.T) {
		// A=0xC1, 1=0xF1, B=0xC2, 2=0xF2, C=0xC3, 3=0xF3
		ebcdicData := []byte{0xC1, 0xF1, 0xC2, 0xF2, 0xC3, 0xF3}
		expected := "A1B2C3"

		result, error := conv.ToASCII(ebcdicData)

		if error != nil {
			t.Fatalf("Unexpected error: %v", error)
		}
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})
	t.Run("With spaces", func(t *testing.T) {
		ebcdicData := []byte{
			0xC8, 0xC5, 0xD3, 0xD3, 0xD6, // HELLO
			0x40,                         // Space (EBCDIC 0x40)
			0xE6, 0xD6, 0xD9, 0xD3, 0xC4, // WORLD
		}
		expected := "HELLO WORLD"

		result, error := conv.ToASCII(ebcdicData)

		if error != nil {
			t.Fatalf("Unexpected error: %v", error)
		}
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})
	t.Run("Empty input", func(t *testing.T) {
		ebcdicData := []byte{}
		expected := ""

		result, error := conv.ToASCII(ebcdicData)

		if error != nil {
			t.Fatalf("Unexpected error: %v", error)
		}
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})
}

func TestIBM037Converter_ToEBCDIC(t *testing.T) {
	conv := NewIBM037Converter(false)

	t.Run("Roundtrip conversion", func(t *testing.T) {
		original := "HELLO WORLD 12345"

		ebcdicBytes, error := conv.ToEBCDIC(original)
		if error != nil {
			t.Fatalf("Failed to convert to EBCDIC: %v", error)
		}

		result, error := conv.ToASCII(ebcdicBytes)
		if error != nil {
			t.Fatalf("Failed to convert back to ASCII: %v", error)
		}

		if result != original {
			t.Errorf("Roundtrip failed: expected '%s', got '%s'", original, result)
		}
	})
}

func TestIBM037Converter_StrictMode(t *testing.T) {
	conv := NewIBM037Converter(true)

	t.Run("Invalid character returns error", func(t *testing.T) {
		ebcdicData := []byte{0xFF} // Invalid EBCDIC character

		_, err := conv.ToASCII(ebcdicData)

		// ASSERT
		if err == nil {
			t.Error("Expected error for invalid character, got nil")
		}
	})
}
