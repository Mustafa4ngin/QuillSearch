package engine

// Config holds all configuration for the search engine.
type Config struct {
	DataDir        string
	DefaultField   string
	MaxResults     int
	EnableWAL      bool
	ScorerType     string
	BM25K1         float64
	BM25B          float64
	AutocompleteMax int
	SnippetMaxLen  int
	SnippetFrags   int
	FlushThreshold int
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		DataDir:        "",
		DefaultField:   "body",
		MaxResults:     100,
		EnableWAL:      true,
		ScorerType:     "bm25",
		BM25K1:         1.2,
		BM25B:          0.75,
		AutocompleteMax: 10,
		SnippetMaxLen:  200,
		SnippetFrags:   3,
		FlushThreshold: 1000,
	}
}

// WithDataDir sets the data directory.
func (c Config) WithDataDir(dir string) Config {
	c.DataDir = dir
	return c
}

// WithDefaultField sets the default search field.
func (c Config) WithDefaultField(field string) Config {
	c.DefaultField = field
	return c
}

// WithMaxResults sets the maximum number of results.
func (c Config) WithMaxResults(n int) Config {
	c.MaxResults = n
	return c
}

// WithScorer sets the scorer type ("bm25" or "tfidf").
func (c Config) WithScorer(scorer string) Config {
	c.ScorerType = scorer
	return c
}

// WithBM25Params sets BM25 parameters.
func (c Config) WithBM25Params(k1, b float64) Config {
	c.BM25K1 = k1
	c.BM25B = b
	return c
}

// WithWAL enables/disables write-ahead logging.
func (c Config) WithWAL(enable bool) Config {
	c.EnableWAL = enable
	return c
}

// WithSnippetConfig sets snippet extraction parameters.
func (c Config) WithSnippetConfig(maxLen, frags int) Config {
	c.SnippetMaxLen = maxLen
	c.SnippetFrags = frags
	return c
}

// WithFlushThreshold sets the document count threshold for auto-flush.
func (c Config) WithFlushThreshold(n int) Config {
	c.FlushThreshold = n
	return c
}