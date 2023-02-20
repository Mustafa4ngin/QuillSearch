package schema

import (
	"fmt"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// FieldConfig defines the configuration for a single schema field.
type FieldConfig struct {
	Name         string
	Type         document.FieldType
	Indexed      bool
	Stored       bool
	Required     bool
	Analyzer     string
	DefaultValue string
	Boost        float64
}

// NewFieldConfig creates a field config with sensible defaults.
func NewFieldConfig(name string, fieldType document.FieldType) *FieldConfig {
	return &FieldConfig{
		Name:     name,
		Type:     fieldType,
		Indexed:  true,
		Stored:   true,
		Required: false,
		Analyzer: "standard",
		Boost:    1.0,
	}
}

// SetIndexed sets whether this field is indexed.
func (fc *FieldConfig) SetIndexed(v bool) *FieldConfig {
	fc.Indexed = v
	return fc
}

// SetStored sets whether this field is stored.
func (fc *FieldConfig) SetStored(v bool) *FieldConfig {
	fc.Stored = v
	return fc
}

// SetRequired marks this field as required.
func (fc *FieldConfig) SetRequired(v bool) *FieldConfig {
	fc.Required = v
	return fc
}

// SetAnalyzer sets the analyzer name for this field.
func (fc *FieldConfig) SetAnalyzer(name string) *FieldConfig {
	fc.Analyzer = name
	return fc
}

// SetDefault sets the default value when the field is missing.
func (fc *FieldConfig) SetDefault(val string) *FieldConfig {
	fc.DefaultValue = val
	return fc
}

// SetBoost sets the scoring boost for this field.
func (fc *FieldConfig) SetBoost(b float64) *FieldConfig {
	fc.Boost = b
	return fc
}

// ToDocumentField creates a document.Field from a field config and value.
func (fc *FieldConfig) ToDocumentField(value string) document.Field {
	return document.Field{
		Name:  fc.Name,
		Value: value,
		Type:  fc.Type,
		Store: fc.Stored,
		Index: fc.Indexed,
	}
}

// Validate checks if a value is valid for this field type.
func (fc *FieldConfig) Validate(value string) error {
	if fc.Required && value == "" {
		return fmt.Errorf("field %q is required", fc.Name)
	}

	if value == "" {
		return nil
	}

	switch fc.Type {
	case document.FieldNumeric:
		if !isNumeric(value) {
			return fmt.Errorf("field %q: %q is not a valid number", fc.Name, value)
		}
	case document.FieldBool:
		if value != "true" && value != "false" {
			return fmt.Errorf("field %q: %q is not a valid boolean", fc.Name, value)
		}
	}

	return nil
}

func isNumeric(s string) bool {
	if len(s) == 0 {
		return false
	}
	dotSeen := false
	start := 0
	if s[0] == '-' || s[0] == '+' {
		start = 1
	}
	if start >= len(s) {
		return false
	}
	for i := start; i < len(s); i++ {
		if s[i] == '.' {
			if dotSeen {
				return false
			}
			dotSeen = true
		} else if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}