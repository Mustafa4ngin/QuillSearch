package analyzer

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func TestSynonymMap_Add(t *testing.T) {
	sm := NewSynonymMap()
	sm.Add("fast", "quick", "speedy")

	syns := sm.Lookup("fast")
	if len(syns) != 2 {
		t.Fatalf("expected 2 synonyms for 'fast', got %d", len(syns))
	}
}

func TestSynonymMap_Bidirectional(t *testing.T) {
	sm := NewSynonymMap()
	sm.AddBidirectional("happy", "glad", "joyful")

	for _, term := range []string{"happy", "glad", "joyful"} {
		syns := sm.Lookup(term)
		if len(syns) != 2 {
			t.Errorf("expected 2 synonyms for %q, got %d: %v", term, len(syns), syns)
		}
	}
}

func TestSynonymMap_CaseInsensitive(t *testing.T) {
	sm := NewSynonymMap()
	sm.Add("Fast", "Quick")

	syns := sm.Lookup("FAST")
	if len(syns) != 1 {
		t.Errorf("expected 1 synonym (case-insensitive), got %d", len(syns))
	}
}

func TestSynonymMap_NoMatch(t *testing.T) {
	sm := NewSynonymMap()
	sm.Add("fast", "quick")

	syns := sm.Lookup("slow")
	if len(syns) != 0 {
		t.Errorf("expected 0 synonyms for 'slow', got %d", len(syns))
	}
}

func TestSynonymFilter_Expand(t *testing.T) {
	sm := NewSynonymMap()
	sm.Add("fast", "quick")

	filter := NewSynonymFilter(sm)
	tokens := []document.Token{
		{Term: "fast", Position: 0},
		{Term: "car", Position: 1},
	}

	result := filter.Filter(tokens)
	if len(result) != 3 {
		t.Fatalf("expected 3 tokens (fast + quick + car), got %d", len(result))
	}
	if result[0].Term != "fast" {
		t.Errorf("expected original 'fast' first, got %q", result[0].Term)
	}
	if result[1].Term != "quick" {
		t.Errorf("expected synonym 'quick', got %q", result[1].Term)
	}
	// synonym at same position
	if result[1].Position != 0 {
		t.Errorf("expected synonym at position 0, got %d", result[1].Position)
	}
}

func TestSynonymFilter_Replace(t *testing.T) {
	sm := NewSynonymMap()
	sm.Add("fast", "quick")

	filter := NewSynonymReplaceFilter(sm)
	tokens := []document.Token{
		{Term: "fast", Position: 0},
		{Term: "car", Position: 1},
	}

	result := filter.Filter(tokens)
	if len(result) != 2 {
		t.Fatalf("expected 2 tokens (quick + car), got %d", len(result))
	}
	if result[0].Term != "quick" {
		t.Errorf("expected replaced 'quick', got %q", result[0].Term)
	}
}

func TestSynonymFilter_NoSynonym(t *testing.T) {
	sm := NewSynonymMap()
	filter := NewSynonymFilter(sm)
	tokens := []document.Token{
		{Term: "hello", Position: 0},
	}
	result := filter.Filter(tokens)
	if len(result) != 1 || result[0].Term != "hello" {
		t.Errorf("expected token unchanged, got %v", result)
	}
}

func TestSynonymMap_AddBidirectional_NoDuplicates(t *testing.T) {
	sm := NewSynonymMap()
	sm.AddBidirectional("a", "b")
	sm.AddBidirectional("a", "b")

	syns := sm.Lookup("a")
	if len(syns) != 1 {
		t.Errorf("expected 1 synonym for 'a', got %d: %v", len(syns), syns)
	}
}
