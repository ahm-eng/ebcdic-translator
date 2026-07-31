package interfaces

// CopybookField represents a single field from a COBOL copybook
type CopybookField struct {
	Name     string          `json:"name"`
	Level    int             `json:"level"`
	Type     string          `json:"type"`
	Length   int             `json:"length"`
	Scale    int             `json:"scale"`
	Children []CopybookField `json:"children,omitempty"`
	IsGroup  bool            `json:"is_group"`
}

// CopybookParser defines the contract for parsing COBOL copybooks
type CopybookParser interface {
	// Parse converts COBOL copybook text to field definitions
	// returns: fields, totalRecordLength, error
	Parse(text string) ([]CopybookField, error)
}
