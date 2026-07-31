package interfaces

// COMP3Converter defines the contract for COMP-3 unpacking
type COMP3Converter interface {
	// Unpack converts packed decimal bytes to float64
	// decimalPlaces >> number of digits after decimal point
	// returns error if data is invalid
	Unpack(data []byte, decimalPlaces int) (float64, error)
}
