# QuillSearch

A high-performance full-text search engine library written in Go, featuring
inverted indexing, BM25/TF-IDF scoring, boolean query parsing, autocomplete,
and search result highlighting.

## Features

- **Inverted Index** with delta-encoded, variable-byte compressed posting lists
- **BM25 and TF-IDF** scoring with configurable parameters
- **Boolean Query Parser** supporting AND, OR, NOT, phrase queries, field scoping, wildcards, boosts
- **Text Analysis Pipeline** with configurable tokenizers (standard, whitespace, n-gram, edge n-gram), filters (lowercase, stopword, stemming, ASCII folding, length), and per-field analyzer selection
- **Porter Stemmer** for English language stemming
- **Trie-based Autocomplete** with fuzzy (edit-distance-1) and contextual completion
- **Segment-based Storage** with WAL, CRC32 integrity checks, and configurable merge policies
- **Search Result Highlighting** with best-passage snippet extraction
- **Schema Validation** with required fields, type checking, and custom validation rules
- **Skip List** for accelerated posting list traversal
- **Thread-safe** concurrent read/write access

## Installation

```bash
go get github.com/Mustafa4ngin/QuillSearch
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/Mustafa4ngin/QuillSearch/pkg/engine"
)

func main() {
    eng := engine.New(engine.DefaultConfig())
    defer eng.Close()

    eng.Index("doc1", map[string]string{
        "title": "Introduction to Search Engines",
        "body":  "Full-text search is a technique for searching documents.",
    })
    eng.Index("doc2", map[string]string{
        "title": "Building Inverted Indexes",
        "body":  "An inverted index maps terms to document IDs.",
    })

    results, _ := eng.Search("search", 10)
    for _, hit := range results.Hits {
        fmt.Printf("[%.4f] %s: %s\n", hit.Score, hit.DocID, hit.Fields["title"])
    }

    suggestions := eng.Suggest("sea", 5)
    for _, s := range suggestions {
        fmt.Printf("  suggestion: %s (freq: %d)\n", s.Text, s.Freq)
    }
}
```

## Architecture

```
pkg/engine/      - Top-level search engine (ties everything together)
pkg/query/       - Boolean query parser, executor, optimizer
pkg/scorer/      - BM25 and TF-IDF scoring algorithms
pkg/index/       - Inverted index, posting lists, skip list
pkg/analyzer/    - Text analysis pipeline with filters
pkg/tokenizer/   - Tokenizers and Porter stemmer
pkg/storage/     - WAL, segments, merge policies
pkg/highlight/   - Search result highlighting and snippets
pkg/suggest/     - Trie-based autocomplete with fuzzy matching
pkg/schema/      - Schema definitions and validation
pkg/document/    - Core document, field, and token types
pkg/errors/      - Custom error types
internal/encoding/ - Variable-byte encoding utilities
internal/util/     - Hash functions and math utilities
```

## Build & Test

```bash
make build          # Build CLI binary
make test           # Run all tests
make bench          # Run benchmarks
make cover          # Generate coverage report
go run ./cmd/quillsearch/  # Interactive CLI demo
```

## License

MIT