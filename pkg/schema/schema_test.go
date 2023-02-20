package schema

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func TestSchema_AddField(t *testing.T) {
	s := New("test")
	err := s.AddField(NewFieldConfig("title", document.FieldText))
	if err != nil {
		t.Fatal(err)
	}

	err = s.AddField(NewFieldConfig("title", document.FieldText))
	if err == nil {
		t.Fatal("expected error for duplicate field")
	}
}

func TestSchema_RemoveField(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText))
	err := s.RemoveField("title")
	if err != nil {
		t.Fatal(err)
	}

	err = s.RemoveField("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent field")
	}
}

func TestSchema_GetField(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText).SetBoost(2.0))

	fc, ok := s.GetField("title")
	if !ok {
		t.Fatal("expected to find field")
	}
	if fc.Boost != 2.0 {
		t.Errorf("expected boost 2.0, got %f", fc.Boost)
	}

	_, ok = s.GetField("nonexistent")
	if ok {
		t.Error("expected not found")
	}
}

func TestSchema_FieldNames(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("body", document.FieldText))
	s.AddField(NewFieldConfig("title", document.FieldText))

	names := s.FieldNames()
	if len(names) != 2 || names[0] != "body" || names[1] != "title" {
		t.Errorf("unexpected field order: %v", names)
	}
}

func TestSchema_IndexedFields(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText))
	s.AddField(NewFieldConfig("url", document.FieldKeyword).SetIndexed(false))

	indexed := s.IndexedFields()
	if len(indexed) != 1 {
		t.Errorf("expected 1 indexed field, got %d", len(indexed))
	}
}

func TestSchema_StoredFields(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText).SetStored(false))
	s.AddField(NewFieldConfig("body", document.FieldText))

	stored := s.StoredFields()
	if len(stored) != 1 {
		t.Errorf("expected 1 stored field, got %d", len(stored))
	}
}

func TestSchema_RequiredFields(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText).SetRequired(true))
	s.AddField(NewFieldConfig("tags", document.FieldKeyword))

	required := s.RequiredFields()
	if len(required) != 1 {
		t.Errorf("expected 1 required field, got %d", len(required))
	}
}

func TestSchema_ValidateDocument_Valid(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText).SetRequired(true))
	s.AddField(NewFieldConfig("body", document.FieldText))

	doc := document.NewDocument("doc1")
	doc.AddField(document.NewTextField("title", "Hello"))
	doc.AddField(document.NewTextField("body", "World"))

	errs := s.ValidateDocument(doc)
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
}

func TestSchema_ValidateDocument_MissingRequired(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText).SetRequired(true))

	doc := document.NewDocument("doc1")

	errs := s.ValidateDocument(doc)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %d: %v", len(errs), errs)
	}
}

func TestSchema_ValidateDocument_UnknownField(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText))

	doc := document.NewDocument("doc1")
	doc.AddField(document.NewTextField("title", "Hello"))
	doc.AddField(document.NewTextField("extra", "Extra"))

	errs := s.ValidateDocument(doc)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error for unknown field, got %d: %v", len(errs), errs)
	}
}

func TestSchema_ValidateDocument_NumericField(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("count", document.FieldNumeric))

	doc := document.NewDocument("doc1")
	doc.AddField(document.Field{Name: "count", Value: "not_a_number", Type: document.FieldNumeric, Store: true, Index: true})

	errs := s.ValidateDocument(doc)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error for invalid numeric, got %d: %v", len(errs), errs)
	}
}

func TestSchema_ValidateDocument_BoolField(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("active", document.FieldBool))

	doc := document.NewDocument("doc1")
	doc.AddField(document.Field{Name: "active", Value: "yes", Type: document.FieldBool, Store: true, Index: true})

	errs := s.ValidateDocument(doc)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error for invalid bool, got %d: %v", len(errs), errs)
	}
}

func TestSchema_ApplyDefaults(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText))
	s.AddField(NewFieldConfig("status", document.FieldKeyword).SetDefault("draft"))

	doc := document.NewDocument("doc1")
	doc.AddField(document.NewTextField("title", "Hello"))

	s.ApplyDefaults(doc)

	f, ok := doc.GetField("status")
	if !ok {
		t.Fatal("expected default to be applied")
	}
	if f.Value != "draft" {
		t.Errorf("expected 'draft', got %q", f.Value)
	}
}

func TestSchema_PrepareDocument(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText).SetRequired(true))
	s.AddField(NewFieldConfig("body", document.FieldText))
	s.AddField(NewFieldConfig("status", document.FieldKeyword).SetDefault("published"))

	doc, errs := s.PrepareDocument("doc1", map[string]string{
		"title": "Hello World",
		"body":  "This is the body",
	})

	if len(errs) != 0 {
		t.Fatalf("expected no errors, got %v", errs)
	}

	f, ok := doc.GetField("status")
	if !ok {
		t.Fatal("expected status field with default")
	}
	if f.Value != "published" {
		t.Errorf("expected 'published', got %q", f.Value)
	}
}

func TestSchema_DefaultSchema(t *testing.T) {
	s := DefaultSchema()
	names := s.FieldNames()
	if len(names) != 5 {
		t.Errorf("expected 5 fields in default schema, got %d: %v", len(names), names)
	}
}

func TestSchema_String(t *testing.T) {
	s := New("test")
	s.AddField(NewFieldConfig("title", document.FieldText).SetRequired(true).SetBoost(2.0))
	str := s.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
}

func TestFieldConfig_Validate_Numeric(t *testing.T) {
	fc := NewFieldConfig("price", document.FieldNumeric)

	if err := fc.Validate("123"); err != nil {
		t.Errorf("valid number rejected: %v", err)
	}
	if err := fc.Validate("12.5"); err != nil {
		t.Errorf("valid decimal rejected: %v", err)
	}
	if err := fc.Validate("-42"); err != nil {
		t.Errorf("valid negative rejected: %v", err)
	}
	if err := fc.Validate("abc"); err == nil {
		t.Error("invalid number accepted")
	}
	if err := fc.Validate("12.3.4"); err == nil {
		t.Error("double dot accepted")
	}
}

func TestMaxLengthRule(t *testing.T) {
	r := NewMaxLengthRule(10)
	if err := r.Validate("title", "short"); err != nil {
		t.Errorf("valid length rejected: %v", err)
	}
	if err := r.Validate("title", "this is too long string"); err == nil {
		t.Error("over-length accepted")
	}
}

func TestMinLengthRule(t *testing.T) {
	r := NewMinLengthRule(3)
	if err := r.Validate("title", "hello"); err != nil {
		t.Errorf("valid length rejected: %v", err)
	}
	if err := r.Validate("title", "ab"); err == nil {
		t.Error("under-length accepted")
	}
	if err := r.Validate("title", ""); err != nil {
		t.Error("empty string should pass min length")
	}
}

func TestEnumRule(t *testing.T) {
	r := NewEnumRule([]string{"draft", "published", "archived"})
	if err := r.Validate("status", "draft"); err != nil {
		t.Errorf("valid enum rejected: %v", err)
	}
	if err := r.Validate("status", "invalid"); err == nil {
		t.Error("invalid enum accepted")
	}
}

func TestPatternRule(t *testing.T) {
	r := NewPatternRule([]string{"http://", "https://"})
	if err := r.Validate("url", "https://example.com"); err != nil {
		t.Errorf("valid URL rejected: %v", err)
	}
	if err := r.Validate("url", "ftp://example.com"); err == nil {
		t.Error("invalid URL prefix accepted")
	}
}

func TestValidator_MultipleRules(t *testing.T) {
	v := NewValidator()
	v.AddRule("title", NewMinLengthRule(3))
	v.AddRule("title", NewMaxLengthRule(100))

	errs := v.Validate("title", "ok")
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %d: %v", len(errs), errs)
	}

	errs = v.Validate("title", "hello")
	if len(errs) != 0 {
		t.Fatalf("expected no errors, got %v", errs)
	}
}

func TestValidator_ValidateAll(t *testing.T) {
	v := NewValidator()
	v.AddRule("title", NewMinLengthRule(3))
	v.AddRule("url", NewPatternRule([]string{"https://"}))

	errs := v.ValidateAll(map[string]string{
		"title": "ok",
		"url":   "ftp://bad",
	})
	if len(errs) != 2 {
		t.Fatalf("expected 2 errors, got %d: %v", len(errs), errs)
	}
}

func TestFieldConfig_ToDocumentField(t *testing.T) {
	fc := NewFieldConfig("title", document.FieldText).SetStored(true).SetIndexed(true)
	df := fc.ToDocumentField("Hello")

	if df.Name != "title" || df.Value != "Hello" || !df.Store || !df.Index {
		t.Errorf("unexpected document field: %+v", df)
	}
}