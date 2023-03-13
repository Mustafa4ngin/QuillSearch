package suggest

import (
	"sort"
	"strings"
	"sync"
)

// Trie is a prefix tree for autocomplete suggestions. Each node stores
// a character, and paths from root to leaf represent stored strings.
// Nodes track frequency for ranking popular suggestions.
type Trie struct {
	mu   sync.RWMutex
	root *trieNode
	size int
}

type trieNode struct {
	children map[rune]*trieNode
	isEnd    bool
	freq     int
	payload  string
}

func newTrieNode() *trieNode {
	return &trieNode{children: make(map[rune]*trieNode)}
}

// NewTrie creates an empty trie.
func NewTrie() *Trie {
	return &Trie{root: newTrieNode()}
}

// Insert adds a word to the trie. If the word already exists, its
// frequency is incremented. An optional payload string can be associated
// with the entry (e.g., the original unprocessed text).
func (t *Trie) Insert(word string, payload string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	word = strings.ToLower(word)
	node := t.root

	for _, r := range word {
		if _, ok := node.children[r]; !ok {
			node.children[r] = newTrieNode()
		}
		node = node.children[r]
	}

	if !node.isEnd {
		t.size++
	}
	node.isEnd = true
	node.freq++
	if payload != "" {
		node.payload = payload
	}
}

// InsertWithFreq inserts with an explicit frequency count.
func (t *Trie) InsertWithFreq(word string, freq int) {
	t.mu.Lock()
	defer t.mu.Unlock()

	word = strings.ToLower(word)
	node := t.root

	for _, r := range word {
		if _, ok := node.children[r]; !ok {
			node.children[r] = newTrieNode()
		}
		node = node.children[r]
	}

	if !node.isEnd {
		t.size++
	}
	node.isEnd = true
	node.freq = freq
}

// Search returns true if the exact word exists in the trie.
func (t *Trie) Search(word string) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()

	node := t.findNode(strings.ToLower(word))
	return node != nil && node.isEnd
}

// HasPrefix returns true if any word in the trie starts with prefix.
func (t *Trie) HasPrefix(prefix string) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.findNode(strings.ToLower(prefix)) != nil
}

// Suggest returns up to maxResults completions for the given prefix,
// ordered by frequency (most frequent first).
func (t *Trie) Suggest(prefix string, maxResults int) []Suggestion {
	t.mu.RLock()
	defer t.mu.RUnlock()

	prefix = strings.ToLower(prefix)
	node := t.findNode(prefix)
	if node == nil {
		return nil
	}

	var results []Suggestion
	t.collectAll(node, prefix, &results)

	sort.Slice(results, func(i, j int) bool {
		if results[i].Freq != results[j].Freq {
			return results[i].Freq > results[j].Freq
		}
		return results[i].Text < results[j].Text
	})

	if maxResults > 0 && len(results) > maxResults {
		results = results[:maxResults]
	}

	return results
}

// Delete removes a word from the trie. Returns true if the word existed.
func (t *Trie) Delete(word string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	word = strings.ToLower(word)
	found := false
	t.deleteHelper(t.root, []rune(word), 0, &found)
	if found {
		t.size--
	}
	return found
}

func (t *Trie) deleteHelper(node *trieNode, runes []rune, depth int, found *bool) bool {
	if depth == len(runes) {
		if !node.isEnd {
			return false
		}
		*found = true
		node.isEnd = false
		node.freq = 0
		return len(node.children) == 0
	}

	r := runes[depth]
	child, ok := node.children[r]
	if !ok {
		return false
	}

	shouldDeleteChild := t.deleteHelper(child, runes, depth+1, found)
	if shouldDeleteChild {
		delete(node.children, r)
		return !node.isEnd && len(node.children) == 0
	}

	return false
}

// Size returns the number of words in the trie.
func (t *Trie) Size() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.size
}

// AllWords returns all words stored in the trie.
func (t *Trie) AllWords() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	var words []string
	var dfs func(node *trieNode, prefix string)
	dfs = func(node *trieNode, prefix string) {
		if node.isEnd {
			words = append(words, prefix)
		}
		for r, child := range node.children {
			dfs(child, prefix+string(r))
		}
	}
	dfs(t.root, "")
	sort.Strings(words)
	return words
}

func (t *Trie) findNode(prefix string) *trieNode {
	node := t.root
	for _, r := range prefix {
		child, ok := node.children[r]
		if !ok {
			return nil
		}
		node = child
	}
	return node
}

func (t *Trie) collectAll(node *trieNode, prefix string, results *[]Suggestion) {
	buf := make([]rune, 0, len(prefix)+16)
	buf = append(buf, []rune(prefix)...)
	t.collectAllBuf(node, buf, results)
}

func (t *Trie) collectAllBuf(node *trieNode, buf []rune, results *[]Suggestion) {
	if node.isEnd {
		*results = append(*results, Suggestion{
			Text:    string(buf),
			Freq:    node.freq,
			Payload: node.payload,
		})
	}
	for r, child := range node.children {
		buf = append(buf, r)
		t.collectAllBuf(child, buf, results)
		buf = buf[:len(buf)-1]
	}
}

// Suggestion represents a single autocomplete suggestion.
type Suggestion struct {
	Text    string
	Freq    int
	Payload string
	Score   float64
}