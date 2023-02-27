# QuillSearch - Developer Notes

## Overview
QuillSearch is a full-text search engine library written in Go. It provides
inverted indexing, BM25/TF-IDF scoring, boolean query parsing, autocomplete,
and search result highlighting.

**Language**: Go 1.22  
**LOC**: ~10,000+  
**Tests**: 258+ (all passing)  
**Files**: 54 Go source files  

## Build & Test

```bash
go build ./...
go test ./... -count=1
go test ./... -bench=.     # run benchmarks
go run ./cmd/quillsearch/  # interactive CLI demo
```

## Project Structure

### Core Types (`pkg/document/`)
- `document.go` (~210 lines): Document, Field, Token, SearchResult types. Foundation types used by every other package.

### Error Types (`pkg/errors/`)
- `errors.go` (~100 lines): Sentinel errors and typed error wrappers (IndexError, QueryError, StorageError).

### Tokenizer (`pkg/tokenizer/`)
- `tokenizer.go` (~160 lines): StandardTokenizer (UTF-8 safe), WhitespaceTokenizer, LetterTokenizer, CharDelimiterTokenizer.
- `ngram.go` (~100 lines): NGramTokenizer, EdgeNGramTokenizer for character n-gram generation.
- `stemmer.go` (~240 lines): Porter stemming algorithm (5-step pipeline) for English.
- `tokenizer_test.go` (~260 lines): 32 tests covering all tokenizers and stemmer.

### Analyzer (`pkg/analyzer/`)
- `analyzer.go` (~85 lines): Analyzer composing tokenizer + filters; built-in Standard, Simple, Keyword, Whitespace analyzers.
- `filter.go` (~195 lines): Lowercase, StopWord, Stem, Length, Trim, Unique, ASCIIFolding filters.
- `pipeline.go` (~180 lines): Registry (thread-safe named analyzers), AnalyzerBuilder (fluent API), FieldAnalyzers (per-field mapping).
- `analyzer_test.go` (~230 lines): 22 tests for analyzers, filters, registry, builder.

### Inverted Index (`pkg/index/`)
- `inverted.go` (~250 lines): Thread-safe InvertedIndex with per-field posting lists, document indexing/deletion.
- `posting.go` (~260 lines): PostingList with sorted insertion, Intersect/Union/Subtract, delta+vbyte encode/decode.
- `skiplist.go` (~170 lines): Probabilistic skip list for O(log n) ordered lookups and range queries.
- `index_test.go` (~340 lines): 28 tests for index, posting lists, skip list.

### Variable-Byte Encoding (`internal/encoding/`)
- `vbyte.go` (~180 lines): VByte encoder/decoder, delta encode/decode, float64 lexicographic encoding.
- `vbyte_test.go` (~180 lines): 14 tests.

### Storage Engine (`pkg/storage/`)
- `wal.go` (~230 lines): Write-ahead log with CRC32 checksums, append/replay/truncate.
- `segment.go` (~200 lines): Immutable segment files with sorted terms and checksum validation.
- `merger.go` (~140 lines): TieredMergePolicy, LogMergePolicy, segment merging.
- `engine.go` (~200 lines): Storage engine managing WAL + segments + merge coordination.
- `storage_test.go` (~230 lines): 17 tests.

### Query Parser (`pkg/query/`)
- `ast.go` (~160 lines): AST node types (Term, Phrase, AND, OR, NOT, Field, Wildcard, MatchAll).
- `parser.go` (~260 lines): Recursive descent parser with custom lexer; supports terms, phrases, booleans, field scoping, boosts.
- `executor.go` (~220 lines): Evaluates AST against InvertedIndex; phrase matching with positional verification.
- `optimizer.go` (~120 lines): Flattens booleans, eliminates duplicates, reorders by selectivity.
- `query_test.go` (~240 lines): 27 tests.

### Scorer (`pkg/scorer/`)
- `bm25.go` (~130 lines): Okapi BM25 with configurable k1/b, multi-term scoring, document ranking.
- `tfidf.go` (~130 lines): TF-IDF with pluggable TF (Raw/Log/Boolean) and IDF (Standard/Smooth/Prob) schemes.
- `scorer_test.go` (~200 lines): 22 tests.

### Schema (`pkg/schema/`)
- `field.go` (~120 lines): FieldConfig with type, indexed, stored, required, analyzer, boost; numeric/bool validation.
- `schema.go` (~230 lines): Schema with ordered fields, document validation, defaults, PrepareDocument.
- `validator.go` (~120 lines): MaxLength, MinLength, Pattern, Enum validation rules.
- `schema_test.go` (~230 lines): 28 tests.

### Autocomplete (`pkg/suggest/`)
- `trie.go` (~220 lines): Prefix trie with frequency tracking, insert/search/delete/suggest.
- `completion.go` (~140 lines): CompletionEngine with fuzzy (edit-distance-1) and contextual suggestions.
- `suggest_test.go` (~220 lines): 23 tests.

### Highlight (`pkg/highlight/`)
- `highlighter.go` (~100 lines): Term highlighting with configurable tags, overlapping span merging.
- `snippet.go` (~200 lines): Best-passage extraction with sentence scoring (density + coverage).
- `highlight_test.go` (~200 lines): 23 tests.

### Search Engine (`pkg/engine/`)
- `engine.go` (~300 lines): Top-level Engine orchestrating index, query, score, highlight, suggest.
- `config.go` (~80 lines): Config with fluent builder; BM25/TF-IDF selection, data dir, thresholds.
- `batch.go` (~60 lines): BatchIndexer for bulk document loading.
- `engine_test.go` (~290 lines): 28 tests.

### Utilities (`internal/util/`)
- `hash.go` (~110 lines): FNV hash, consistent hashing, math utils, percentile, median.

### Integration Tests (`tests/`)
- `integration_test.go` (~270 lines): 18 end-to-end tests covering the full pipeline.
- `benchmark_test.go` (~190 lines): 12 benchmarks across all subsystems.

### CLI (`cmd/quillsearch/`)
- `main.go` (~100 lines): Interactive CLI demo with search, suggest, stats commands.

## Module Dependency Graph

```
engine → query, scorer, index, analyzer, highlight, suggest, schema, document
query  → index, analyzer
scorer → index
index  → analyzer, document, encoding
highlight → analyzer, document
suggest → analyzer
schema → document
analyzer → tokenizer, document
storage → index, encoding
```

## Cross-Cutting Concerns

1. **Tokenizer changes** → affect analyzer, index (what gets indexed), query (what gets searched), suggest (what gets suggested)
2. **Analyzer changes** → affect index content, query term expansion, highlight matching, suggestion quality
3. **Posting list format** → affects index storage, query execution, segment encoding
4. **Schema changes** → affect document validation in engine, per-field analyzer selection, field boosting
5. **Scorer parameters** → affect ranking order in engine, multi-field search weights

## Task Writing Notes

- All core types are in `pkg/document/document.go` — changes here ripple everywhere
- The `pkg/index/inverted.go:IndexDocument` method at line ~55 is the indexing hot path
- Query parsing starts at `pkg/query/parser.go:Parse` (line ~55)
- BM25 scoring formula is in `pkg/scorer/bm25.go:Score` (line ~55)
- The engine's `Search` method at `pkg/engine/engine.go` orchestrates the full pipeline
- Posting list encoding uses delta+vbyte from `internal/encoding/vbyte.go`
- Segment format is documented in `pkg/storage/segment.go:SegmentWriter`

## Dockerfile

Located at `environment/Dockerfile`. Uses `golang:1.22.4-bookworm` with pinned tag.
WORKDIR is `/testbed/QuillSearch`. Builds and runs all tests.