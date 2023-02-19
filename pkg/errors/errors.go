package errors

import (
	"errors"
	"fmt"
)

var (
	ErrDocumentNotFound  = errors.New("document not found")
	ErrDuplicateDocument = errors.New("document already exists")
	ErrFieldNotFound     = errors.New("field not found")
	ErrInvalidQuery      = errors.New("invalid query syntax")
	ErrEmptyQuery        = errors.New("query string is empty")
	ErrIndexClosed       = errors.New("index is closed")
	ErrSchemaViolation   = errors.New("schema violation")
	ErrCorruptSegment    = errors.New("corrupt segment data")
	ErrWALCorrupt        = errors.New("write-ahead log is corrupt")
	ErrStorageFull       = errors.New("storage capacity exceeded")
	ErrInvalidFieldType  = errors.New("invalid field type")
	ErrTokenizerFailed   = errors.New("tokenizer failed")
)

// IndexError wraps an error with index-specific context.
type IndexError struct {
	Op      string
	DocID   string
	Field   string
	Wrapped error
}

func (e *IndexError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("%s: doc=%q field=%q: %v", e.Op, e.DocID, e.Field, e.Wrapped)
	}
	if e.DocID != "" {
		return fmt.Sprintf("%s: doc=%q: %v", e.Op, e.DocID, e.Wrapped)
	}
	return fmt.Sprintf("%s: %v", e.Op, e.Wrapped)
}

func (e *IndexError) Unwrap() error {
	return e.Wrapped
}

// QueryError wraps a query parsing or execution error with position info.
type QueryError struct {
	Query    string
	Position int
	Message  string
	Wrapped  error
}

func (e *QueryError) Error() string {
	if e.Position >= 0 {
		return fmt.Sprintf("query error at position %d: %s (query=%q)", e.Position, e.Message, e.Query)
	}
	return fmt.Sprintf("query error: %s (query=%q)", e.Message, e.Query)
}

func (e *QueryError) Unwrap() error {
	return e.Wrapped
}

// StorageError wraps a storage-layer error.
type StorageError struct {
	Op       string
	Path     string
	Wrapped  error
}

func (e *StorageError) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("storage %s: %s: %v", e.Op, e.Path, e.Wrapped)
	}
	return fmt.Sprintf("storage %s: %v", e.Op, e.Wrapped)
}

func (e *StorageError) Unwrap() error {
	return e.Wrapped
}

// Is reports whether target matches err using errors.Is.
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// Wrap creates an IndexError for the given operation.
func Wrap(op string, err error) error {
	return &IndexError{Op: op, Wrapped: err}
}

// WrapDoc creates an IndexError for the given operation and document.
func WrapDoc(op, docID string, err error) error {
	return &IndexError{Op: op, DocID: docID, Wrapped: err}
}

// WrapField creates an IndexError for the given operation, document, and field.
func WrapField(op, docID, field string, err error) error {
	return &IndexError{Op: op, DocID: docID, Field: field, Wrapped: err}
}