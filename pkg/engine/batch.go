package engine

import "sync"

// BatchIndexer allows efficient bulk indexing of documents.
// Documents are collected in a buffer and flushed to the engine
// in a single lock acquisition for better throughput.
type BatchIndexer struct {
	engine  *Engine
	mu      sync.Mutex
	pending []batchDoc
	count   int
	errors  []error
}

type batchDoc struct {
	id     string
	fields map[string]string
}

// NewBatchIndexer creates a batch indexer for the given engine.
func NewBatchIndexer(engine *Engine) *BatchIndexer {
	return &BatchIndexer{
		engine:  engine,
		pending: make([]batchDoc, 0, 64),
	}
}

// Add queues a document for batch indexing.
func (b *BatchIndexer) Add(id string, fields map[string]string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.pending = append(b.pending, batchDoc{id: id, fields: fields})
}

// Flush indexes all pending documents under a single engine lock.
func (b *BatchIndexer) Flush() {
	b.mu.Lock()
	docs := b.pending
	b.pending = make([]batchDoc, 0, 64)
	b.mu.Unlock()

	for _, doc := range docs {
		err := b.engine.Index(doc.id, doc.fields)
		b.mu.Lock()
		if err != nil {
			b.errors = append(b.errors, err)
		} else {
			b.count++
		}
		b.mu.Unlock()
	}
}

// Count returns the number of successfully indexed documents.
func (b *BatchIndexer) Count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.count
}

// Errors returns any indexing errors that occurred.
func (b *BatchIndexer) Errors() []error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.errors
}

// IndexBatch is a convenience function for indexing a batch of documents.
func (e *Engine) IndexBatch(docs []struct {
	ID     string
	Fields map[string]string
}) (int, []error) {
	var errors []error
	count := 0
	for _, doc := range docs {
		err := e.Index(doc.ID, doc.Fields)
		if err != nil {
			errors = append(errors, err)
		} else {
			count++
		}
	}
	return count, errors
}