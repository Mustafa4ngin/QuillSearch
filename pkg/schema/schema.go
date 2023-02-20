package schema

import (
	"fmt"
	"strings"
	"sync"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// Schema defines the structure of documents in an index. It maps
// field names to their configurations and provides validation.
type Schema struct {
	mu     sync.RWMutex
	name   string
	fields map[string]*FieldConfig
	order  []string
}

// New creates a new empty schema with the given name.
func New(name string) *Schema {
	return &Schema{
		name:   name,
		fields: make(map[string]*FieldConfig),
	}
}

// Name returns the schema name.
func (s *Schema) Name() string {
	return s.name
}

// AddField adds a field configuration to the schema.
func (s *Schema) AddField(fc *FieldConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.fields[fc.Name]; exists {
		return fmt.Errorf("field %q already exists in schema %q", fc.Name, s.name)
	}

	s.fields[fc.Name] = fc
	s.order = append(s.order, fc.Name)
	return nil
}

// RemoveField removes a field from the schema.
func (s *Schema) RemoveField(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.fields[name]; !exists {
		return fmt.Errorf("field %q not found in schema %q", name, s.name)
	}

	delete(s.fields, name)
	for i, n := range s.order {
		if n == name {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	return nil
}

// GetField returns the field config for the given name.
func (s *Schema) GetField(name string) (*FieldConfig, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fc, ok := s.fields[name]
	return fc, ok
}

// Fields returns all field configs in definition order.
func (s *Schema) Fields() []*FieldConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*FieldConfig, len(s.order))
	for i, name := range s.order {
		result[i] = s.fields[name]
	}
	return result
}

// FieldNames returns field names in definition order.
func (s *Schema) FieldNames() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	names := make([]string, len(s.order))
	copy(names, s.order)
	return names
}

// IndexedFields returns only fields that are indexed.
func (s *Schema) IndexedFields() []*FieldConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*FieldConfig
	for _, name := range s.order {
		if s.fields[name].Indexed {
			result = append(result, s.fields[name])
		}
	}
	return result
}

// StoredFields returns only fields that are stored.
func (s *Schema) StoredFields() []*FieldConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*FieldConfig
	for _, name := range s.order {
		if s.fields[name].Stored {
			result = append(result, s.fields[name])
		}
	}
	return result
}

// RequiredFields returns only required fields.
func (s *Schema) RequiredFields() []*FieldConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*FieldConfig
	for _, name := range s.order {
		if s.fields[name].Required {
			result = append(result, s.fields[name])
		}
	}
	return result
}

// ValidateDocument checks that a document conforms to the schema.
// Returns a list of validation errors (empty if valid).
func (s *Schema) ValidateDocument(doc *document.Document) []error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var errs []error

	for _, name := range s.order {
		fc := s.fields[name]
		field, exists := doc.GetField(name)

		if fc.Required && (!exists || field.Value == "") {
			errs = append(errs, fmt.Errorf("required field %q is missing", name))
			continue
		}

		if exists {
			if err := fc.Validate(field.Value); err != nil {
				errs = append(errs, err)
			}
		}
	}

	for _, field := range doc.Fields {
		if _, ok := s.fields[field.Name]; !ok {
			errs = append(errs, fmt.Errorf("unknown field %q not in schema", field.Name))
		}
	}

	return errs
}

// ApplyDefaults fills in default values for missing optional fields.
func (s *Schema) ApplyDefaults(doc *document.Document) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, name := range s.order {
		fc := s.fields[name]
		if fc.DefaultValue == "" {
			continue
		}
		if _, exists := doc.GetField(name); !exists {
			doc.AddField(fc.ToDocumentField(fc.DefaultValue))
		}
	}
}

// PrepareDocument creates a document from a map of field values,
// applying schema validation and defaults.
func (s *Schema) PrepareDocument(id string, values map[string]string) (*document.Document, []error) {
	doc := document.NewDocument(id)

	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, name := range s.order {
		fc := s.fields[name]
		value, provided := values[name]
		if !provided {
			if fc.DefaultValue != "" {
				value = fc.DefaultValue
			} else {
				continue
			}
		}
		doc.AddField(fc.ToDocumentField(value))
	}

	errs := s.validateLocked(doc)
	return doc, errs
}

func (s *Schema) validateLocked(doc *document.Document) []error {
	var errs []error
	for _, name := range s.order {
		fc := s.fields[name]
		field, exists := doc.GetField(name)
		if fc.Required && (!exists || field.Value == "") {
			errs = append(errs, fmt.Errorf("required field %q is missing", name))
		}
		if exists {
			if err := fc.Validate(field.Value); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errs
}

// String returns a human-readable representation of the schema.
func (s *Schema) String() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var b strings.Builder
	b.WriteString(fmt.Sprintf("Schema(%s):\n", s.name))
	for _, name := range s.order {
		fc := s.fields[name]
		flags := ""
		if fc.Indexed {
			flags += "I"
		}
		if fc.Stored {
			flags += "S"
		}
		if fc.Required {
			flags += "R"
		}
		b.WriteString(fmt.Sprintf("  %s: %s [%s] analyzer=%s", name, fc.Type, flags, fc.Analyzer))
		if fc.Boost != 1.0 {
			b.WriteString(fmt.Sprintf(" boost=%.1f", fc.Boost))
		}
		if fc.DefaultValue != "" {
			b.WriteString(fmt.Sprintf(" default=%q", fc.DefaultValue))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// DefaultSchema creates a typical search schema with title, body, tags, url.
func DefaultSchema() *Schema {
	s := New("default")
	s.AddField(NewFieldConfig("title", document.FieldText).SetRequired(true).SetBoost(2.0))
	s.AddField(NewFieldConfig("body", document.FieldText).SetRequired(true))
	s.AddField(NewFieldConfig("tags", document.FieldKeyword).SetAnalyzer("keyword"))
	s.AddField(NewFieldConfig("url", document.FieldKeyword).SetIndexed(false))
	s.AddField(NewFieldConfig("timestamp", document.FieldDateTime).SetIndexed(false))
	return s
}