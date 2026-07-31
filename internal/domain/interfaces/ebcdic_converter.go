package interfaces

// EBCDICConverter defines the contract for EBCDIC conversion
type EBCDICConverter interface {
	// to ASCII converts EBCDIC to UTF-8 String
	// returns error if conversion fails
	ToASCII(data []byte) (string, error)

	// to EBCDIC converts UTF-8 String to EBCDIC bytes
	// returns error if conversion fails
	ToEBCDIC(input string) ([]byte, error)
}
