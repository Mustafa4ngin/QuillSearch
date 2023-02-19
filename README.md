# QuillSearch

A high-performance full-text search engine library written in Go.

## Features

- Inverted index with compressed posting lists
- BM25 and TF-IDF scoring algorithms
- Boolean query parser with AND, OR, NOT operators
- Configurable text analysis pipeline (tokenizers, filters, stemmers)
- Trie-based autocomplete with fuzzy matching
- Segment-based storage with background merging
- Search result highlighting and snippet extraction
- Schema-based field management

## Installation

```bash
go get github.com/Mustafa4ngin/QuillSearch
```

## Quick Start

```go
package main

import "github.com/Mustafa4ngin/QuillSearch/pkg/engine"

func main() {
    eng, _ := engine.New(engine.DefaultConfig())
    defer eng.Close()

    eng.Index("doc1", map[string]string{
        "title": "Introduction to Search Engines",
        "body":  "Full-text search is a technique for searching documents.",
    })

    results, _ := eng.Search("search engines", 10)
    for _, r := range results {
        println(r.DocID, r.Score)
    }
}
```

## License

MIT