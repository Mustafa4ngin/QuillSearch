package index

import (
	"math/rand"
)

const maxLevel = 16

// SkipList is a probabilistic data structure for fast ordered lookups.
// Used for accelerating posting list traversal during query execution.
type SkipList struct {
	head  *skipNode
	level int
	size  int
	rng   *rand.Rand
}

type skipNode struct {
	key   uint64
	value interface{}
	next  []*skipNode
}

func newSkipNode(key uint64, value interface{}, level int) *skipNode {
	return &skipNode{
		key:   key,
		value: value,
		next:  make([]*skipNode, level),
	}
}

// NewSkipList creates an empty skip list.
func NewSkipList() *SkipList {
	return &SkipList{
		head:  newSkipNode(0, nil, maxLevel),
		level: 1,
		rng:   rand.New(rand.NewSource(42)),
	}
}

func (sl *SkipList) randomLevel() int {
	level := 1
	for level < maxLevel && sl.rng.Float64() < 0.5 {
		level++
	}
	return level
}

// Insert adds a key-value pair to the skip list. If the key already
// exists, its value is updated.
func (sl *SkipList) Insert(key uint64, value interface{}) {
	update := make([]*skipNode, maxLevel)
	current := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for current.next[i] != nil && current.next[i].key < key {
			current = current.next[i]
		}
		update[i] = current
	}

	if current.next[0] != nil && current.next[0].key == key {
		current.next[0].value = value
		return
	}

	newLevel := sl.randomLevel()
	if newLevel > sl.level {
		for i := sl.level; i < newLevel; i++ {
			update[i] = sl.head
		}
		sl.level = newLevel
	}

	node := newSkipNode(key, value, newLevel)
	for i := 0; i < newLevel; i++ {
		node.next[i] = update[i].next[i]
		update[i].next[i] = node
	}
	sl.size++
}

// Search returns the value for the given key and true, or nil and false.
func (sl *SkipList) Search(key uint64) (interface{}, bool) {
	current := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for current.next[i] != nil && current.next[i].key < key {
			current = current.next[i]
		}
	}
	current = current.next[0]
	if current != nil && current.key == key {
		return current.value, true
	}
	return nil, false
}

// Delete removes the entry for the given key, returning true if found.
func (sl *SkipList) Delete(key uint64) bool {
	update := make([]*skipNode, maxLevel)
	current := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for current.next[i] != nil && current.next[i].key < key {
			current = current.next[i]
		}
		update[i] = current
	}

	target := current.next[0]
	if target == nil || target.key != key {
		return false
	}

	for i := 0; i < sl.level; i++ {
		if update[i].next[i] != target {
			break
		}
		update[i].next[i] = target.next[i]
	}

	for sl.level > 1 && sl.head.next[sl.level-1] == nil {
		sl.level--
	}
	sl.size--
	return true
}

// Len returns the number of entries in the skip list.
func (sl *SkipList) Len() int {
	return sl.size
}

// AdvanceTo finds the first key >= target, returning (key, value, found).
// This is the core operation for skip-list accelerated posting list traversal.
func (sl *SkipList) AdvanceTo(target uint64) (uint64, interface{}, bool) {
	current := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for current.next[i] != nil && current.next[i].key < target {
			current = current.next[i]
		}
	}
	current = current.next[0]
	if current != nil {
		return current.key, current.value, true
	}
	return 0, nil, false
}

// Range iterates over all entries with keys in [lo, hi] calling fn for each.
func (sl *SkipList) Range(lo, hi uint64, fn func(key uint64, value interface{}) bool) {
	current := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for current.next[i] != nil && current.next[i].key < lo {
			current = current.next[i]
		}
	}

	current = current.next[0]
	for current != nil && current.key <= hi {
		if !fn(current.key, current.value) {
			return
		}
		current = current.next[0]
	}
}

// Keys returns all keys in ascending order.
func (sl *SkipList) Keys() []uint64 {
	keys := make([]uint64, 0, sl.size)
	current := sl.head.next[0]
	for current != nil {
		keys = append(keys, current.key)
		current = current.next[0]
	}
	return keys
}