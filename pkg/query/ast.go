package query

import (
	"fmt"
	"strings"
)

// NodeType identifies the type of a query AST node.
type NodeType int

const (
	NodeTerm    NodeType = iota // single term match
	NodePhrase                  // exact phrase match
	NodeBoolAnd                 // AND of children
	NodeBoolOr                  // OR of children
	NodeBoolNot                 // NOT (negate single child)
	NodeField                   // field-scoped query
	NodeWildcard                // prefix/suffix wildcard
	NodeMatchAll                // matches all documents
)

func (nt NodeType) String() string {
	switch nt {
	case NodeTerm:
		return "TERM"
	case NodePhrase:
		return "PHRASE"
	case NodeBoolAnd:
		return "AND"
	case NodeBoolOr:
		return "OR"
	case NodeBoolNot:
		return "NOT"
	case NodeField:
		return "FIELD"
	case NodeWildcard:
		return "WILDCARD"
	case NodeMatchAll:
		return "MATCH_ALL"
	default:
		return "UNKNOWN"
	}
}

// Node represents a single node in the query AST.
type Node struct {
	Type     NodeType
	Term     string
	Field    string
	Children []*Node
	Boost    float64
}

// NewTermNode creates a simple term query node.
func NewTermNode(term string) *Node {
	return &Node{Type: NodeTerm, Term: term, Boost: 1.0}
}

// NewPhraseNode creates a phrase query node from quoted text.
func NewPhraseNode(phrase string) *Node {
	return &Node{Type: NodePhrase, Term: phrase, Boost: 1.0}
}

// NewAndNode creates a boolean AND node.
func NewAndNode(children ...*Node) *Node {
	return &Node{Type: NodeBoolAnd, Children: children, Boost: 1.0}
}

// NewOrNode creates a boolean OR node.
func NewOrNode(children ...*Node) *Node {
	return &Node{Type: NodeBoolOr, Children: children, Boost: 1.0}
}

// NewNotNode creates a boolean NOT node.
func NewNotNode(child *Node) *Node {
	return &Node{Type: NodeBoolNot, Children: []*Node{child}, Boost: 1.0}
}

// NewFieldNode creates a field-scoped query node.
func NewFieldNode(field string, child *Node) *Node {
	return &Node{Type: NodeField, Field: field, Children: []*Node{child}, Boost: 1.0}
}

// NewWildcardNode creates a wildcard query node.
func NewWildcardNode(pattern string) *Node {
	return &Node{Type: NodeWildcard, Term: pattern, Boost: 1.0}
}

// NewMatchAllNode matches every document.
func NewMatchAllNode() *Node {
	return &Node{Type: NodeMatchAll, Boost: 1.0}
}

// WithBoost sets the boost factor for this node.
func (n *Node) WithBoost(boost float64) *Node {
	n.Boost = boost
	return n
}

// String returns a human-readable representation of the query tree.
func (n *Node) String() string {
	var b strings.Builder
	n.format(&b, 0)
	return b.String()
}

func (n *Node) format(b *strings.Builder, depth int) {
	indent := strings.Repeat("  ", depth)
	switch n.Type {
	case NodeTerm:
		b.WriteString(fmt.Sprintf("%sTERM(%q)", indent, n.Term))
	case NodePhrase:
		b.WriteString(fmt.Sprintf("%sPHRASE(%q)", indent, n.Term))
	case NodeWildcard:
		b.WriteString(fmt.Sprintf("%sWILDCARD(%q)", indent, n.Term))
	case NodeMatchAll:
		b.WriteString(fmt.Sprintf("%sMATCH_ALL", indent))
	case NodeField:
		b.WriteString(fmt.Sprintf("%sFIELD(%s):\n", indent, n.Field))
		for _, c := range n.Children {
			c.format(b, depth+1)
		}
		return
	case NodeBoolAnd, NodeBoolOr, NodeBoolNot:
		b.WriteString(fmt.Sprintf("%s%s:\n", indent, n.Type))
		for _, c := range n.Children {
			c.format(b, depth+1)
			b.WriteString("\n")
		}
		return
	}
	if n.Boost != 1.0 {
		b.WriteString(fmt.Sprintf("^%.1f", n.Boost))
	}
}

// TermCount returns the total number of term/phrase nodes in the tree.
func (n *Node) TermCount() int {
	switch n.Type {
	case NodeTerm, NodePhrase, NodeWildcard:
		return 1
	default:
		count := 0
		for _, c := range n.Children {
			count += c.TermCount()
		}
		return count
	}
}

// CollectTerms gathers all term strings from the query tree.
func (n *Node) CollectTerms() []string {
	var terms []string
	n.collectTerms(&terms)
	return terms
}

func (n *Node) collectTerms(terms *[]string) {
	switch n.Type {
	case NodeTerm:
		*terms = append(*terms, n.Term)
	case NodePhrase:
		words := strings.Fields(n.Term)
		*terms = append(*terms, words...)
	default:
		for _, c := range n.Children {
			c.collectTerms(terms)
		}
	}
}