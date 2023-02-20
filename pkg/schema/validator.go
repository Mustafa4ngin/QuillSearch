package schema

import (
	"fmt"
	"strings"
)

// ValidationRule defines a custom validation rule for field values.
type ValidationRule interface {
	Validate(fieldName, value string) error
	Name() string
}

// MaxLengthRule ensures a field value doesn't exceed a maximum length.
type MaxLengthRule struct {
	MaxLen int
}

func NewMaxLengthRule(maxLen int) *MaxLengthRule {
	return &MaxLengthRule{MaxLen: maxLen}
}

func (r *MaxLengthRule) Validate(fieldName, value string) error {
	if len(value) > r.MaxLen {
		return fmt.Errorf("field %q exceeds max length %d (got %d)", fieldName, r.MaxLen, len(value))
	}
	return nil
}

func (r *MaxLengthRule) Name() string { return "max_length" }

// MinLengthRule ensures a field value meets a minimum length.
type MinLengthRule struct {
	MinLen int
}

func NewMinLengthRule(minLen int) *MinLengthRule {
	return &MinLengthRule{MinLen: minLen}
}

func (r *MinLengthRule) Validate(fieldName, value string) error {
	if value != "" && len(value) < r.MinLen {
		return fmt.Errorf("field %q below min length %d (got %d)", fieldName, r.MinLen, len(value))
	}
	return nil
}

func (r *MinLengthRule) Name() string { return "min_length" }

// PatternRule validates values against allowed patterns.
type PatternRule struct {
	AllowedPrefixes []string
}

func NewPatternRule(prefixes []string) *PatternRule {
	return &PatternRule{AllowedPrefixes: prefixes}
}

func (r *PatternRule) Validate(fieldName, value string) error {
	if value == "" {
		return nil
	}
	for _, prefix := range r.AllowedPrefixes {
		if strings.HasPrefix(value, prefix) {
			return nil
		}
	}
	return fmt.Errorf("field %q value %q doesn't match any allowed prefix", fieldName, value)
}

func (r *PatternRule) Name() string { return "pattern" }

// EnumRule ensures values are from an allowed set.
type EnumRule struct {
	AllowedValues map[string]struct{}
}

func NewEnumRule(values []string) *EnumRule {
	m := make(map[string]struct{}, len(values))
	for _, v := range values {
		m[v] = struct{}{}
	}
	return &EnumRule{AllowedValues: m}
}

func (r *EnumRule) Validate(fieldName, value string) error {
	if value == "" {
		return nil
	}
	if _, ok := r.AllowedValues[value]; !ok {
		return fmt.Errorf("field %q value %q is not in allowed values", fieldName, value)
	}
	return nil
}

func (r *EnumRule) Name() string { return "enum" }

// Validator holds per-field validation rules and validates documents.
type Validator struct {
	rules map[string][]ValidationRule
}

// NewValidator creates a new validator.
func NewValidator() *Validator {
	return &Validator{rules: make(map[string][]ValidationRule)}
}

// AddRule adds a validation rule for a field.
func (v *Validator) AddRule(fieldName string, rule ValidationRule) {
	v.rules[fieldName] = append(v.rules[fieldName], rule)
}

// Validate checks a field name and value against registered rules.
func (v *Validator) Validate(fieldName, value string) []error {
	rules, ok := v.rules[fieldName]
	if !ok {
		return nil
	}

	var errs []error
	for _, rule := range rules {
		if err := rule.Validate(fieldName, value); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// ValidateAll checks all fields in a map against registered rules.
func (v *Validator) ValidateAll(fields map[string]string) []error {
	var errs []error
	for fieldName, value := range fields {
		fieldErrs := v.Validate(fieldName, value)
		errs = append(errs, fieldErrs...)
	}
	return errs
}