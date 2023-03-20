package query

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// tokenType for the query lexer.
type tokenType int

const (
	tokWord tokenType = iota
	tokQuotedString
	tokAND
	tokOR
	tokNOT
	tokLParen
	tokRParen
	tokColon
	tokCaret
	tokStar
	tokLBracket
	tokRBracket
	tokTO
	tokTilde
	tokEOF
)

type token struct {
	typ tokenType
	val string
	pos int
}

// Parser implements a recursive descent parser for boolean queries.
// Supported syntax:
//   term                     -> simple term
//   "phrase query"           -> exact phrase
//   term1 AND term2          -> boolean AND
//   term1 OR term2           -> boolean OR
//   NOT term                 -> boolean NOT
//   field:term               -> field-scoped query
//   field:"phrase"           -> field-scoped phrase
//   (term1 OR term2) AND x  -> grouping with parentheses
//   term^2.0                 -> boosting
//   term*                    -> prefix wildcard
type Parser struct {
	defaultField string
}

// NewParser creates a parser with the given default field for unscoped terms.
func NewParser(defaultField string) *Parser {
	return &Parser{defaultField: defaultField}
}

// Parse parses a query string into an AST.
func (p *Parser) Parse(input string) (*Node, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, fmt.Errorf("empty query")
	}
	if input == "*" {
		return NewMatchAllNode(), nil
	}

	tokens, err := lex(input)
	if err != nil {
		return nil, err
	}

	parser := &parseState{tokens: tokens, pos: 0, input: input, defaultField: p.defaultField}
	node, err := parser.parseExpression()
	if err != nil {
		return nil, err
	}

	return node, nil
}

func lex(input string) ([]token, error) {
	var tokens []token
	i := 0
	runes := []rune(input)

	for i < len(runes) {
		r := runes[i]

		if unicode.IsSpace(r) {
			i++
			continue
		}

		pos := i

		switch r {
		case '(':
			tokens = append(tokens, token{tokLParen, "(", pos})
			i++
		case ')':
			tokens = append(tokens, token{tokRParen, ")", pos})
			i++
		case ':':
			tokens = append(tokens, token{tokColon, ":", pos})
			i++
		case '^':
			tokens = append(tokens, token{tokCaret, "^", pos})
			i++
		case '*':
			tokens = append(tokens, token{tokStar, "*", pos})
			i++
		case '[':
			tokens = append(tokens, token{tokLBracket, "[", pos})
			i++
		case ']':
			tokens = append(tokens, token{tokRBracket, "]", pos})
			i++
		case '~':
			tokens = append(tokens, token{tokTilde, "~", pos})
			i++
		case '"':
			i++
			start := i
			for i < len(runes) && runes[i] != '"' {
				i++
			}
			if i >= len(runes) {
				return nil, fmt.Errorf("unterminated quoted string at position %d", pos)
			}
			tokens = append(tokens, token{tokQuotedString, string(runes[start:i]), pos})
			i++
		default:
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
				start := i
				for i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_' || runes[i] == '-' || runes[i] == '.') {
					i++
				}
				word := string(runes[start:i])
				switch strings.ToUpper(word) {
				case "AND":
					tokens = append(tokens, token{tokAND, word, pos})
				case "OR":
					tokens = append(tokens, token{tokOR, word, pos})
				case "NOT":
					tokens = append(tokens, token{tokNOT, word, pos})
				case "TO":
					tokens = append(tokens, token{tokTO, word, pos})
				default:
					tokens = append(tokens, token{tokWord, word, pos})
				}
			} else {
				return nil, fmt.Errorf("unexpected character %q at position %d", r, pos)
			}
		}
	}

	tokens = append(tokens, token{tokEOF, "", len(runes)})
	return tokens, nil
}

type parseState struct {
	tokens       []token
	pos          int
	input        string
	defaultField string
}

func (ps *parseState) peek() token {
	if ps.pos >= len(ps.tokens) {
		return token{tokEOF, "", len(ps.input)}
	}
	return ps.tokens[ps.pos]
}

func (ps *parseState) next() token {
	t := ps.peek()
	if ps.pos < len(ps.tokens) {
		ps.pos++
	}
	return t
}

func (ps *parseState) expect(typ tokenType) (token, error) {
	t := ps.next()
	if t.typ != typ {
		return t, fmt.Errorf("expected %d at position %d, got %q", typ, t.pos, t.val)
	}
	return t, nil
}

// parseExpression: orExpr
func (ps *parseState) parseExpression() (*Node, error) {
	return ps.parseOr()
}

// parseOr: andExpr (OR andExpr)*
func (ps *parseState) parseOr() (*Node, error) {
	left, err := ps.parseAnd()
	if err != nil {
		return nil, err
	}

	for ps.peek().typ == tokOR {
		ps.next()
		right, err := ps.parseAnd()
		if err != nil {
			return nil, err
		}
		left = NewOrNode(left, right)
	}

	return left, nil
}

// parseAnd: unary (AND? unary)*
func (ps *parseState) parseAnd() (*Node, error) {
	left, err := ps.parseUnary()
	if err != nil {
		return nil, err
	}

	for {
		t := ps.peek()
		if t.typ == tokAND {
			ps.next()
			right, err := ps.parseUnary()
			if err != nil {
				return nil, err
			}
			left = NewAndNode(left, right)
		} else if t.typ == tokWord || t.typ == tokQuotedString || t.typ == tokLParen || t.typ == tokNOT {
			right, err := ps.parseUnary()
			if err != nil {
				return nil, err
			}
			left = NewAndNode(left, right)
		} else {
			break
		}
	}

	return left, nil
}

// parseUnary: NOT? primary
func (ps *parseState) parseUnary() (*Node, error) {
	if ps.peek().typ == tokNOT {
		ps.next()
		child, err := ps.parsePrimary()
		if err != nil {
			return nil, err
		}
		return NewNotNode(child), nil
	}
	return ps.parsePrimary()
}

// parsePrimary: term | "phrase" | field:term | (expr) | term* | term^boost
func (ps *parseState) parsePrimary() (*Node, error) {
	t := ps.peek()

	switch t.typ {
	case tokLParen:
		ps.next()
		node, err := ps.parseExpression()
		if err != nil {
			return nil, err
		}
		if _, err := ps.expect(tokRParen); err != nil {
			return nil, fmt.Errorf("missing closing parenthesis at position %d", t.pos)
		}
		return ps.parsePostfix(node)

	case tokQuotedString:
		ps.next()
		node := NewPhraseNode(t.val)
		return ps.parsePostfix(node)

	case tokWord:
		ps.next()
		if ps.peek().typ == tokColon {
			ps.next()
			// Check for range syntax: field:[min TO max]
			if ps.peek().typ == tokLBracket {
				rangeNode, err := ps.parseRange(t.val)
				if err != nil {
					return nil, err
				}
				return ps.parsePostfix(rangeNode)
			}
			child, err := ps.parsePrimary()
			if err != nil {
				return nil, err
			}
			node := NewFieldNode(t.val, child)
			return ps.parsePostfix(node)
		}

		if ps.peek().typ == tokStar {
			ps.next()
			node := NewWildcardNode(t.val + "*")
			return ps.parsePostfix(node)
		}

		// Check for fuzzy syntax: term~N
		if ps.peek().typ == tokTilde {
			ps.next()
			maxEdits := 1 // default edit distance
			if ps.peek().typ == tokWord {
				editTok := ps.next()
				n, err := strconv.Atoi(editTok.val)
				if err == nil {
					maxEdits = n
				}
			}
			node := NewFuzzyNode(strings.ToLower(t.val), maxEdits, 0)
			return ps.parsePostfix(node)
		}

		node := NewTermNode(strings.ToLower(t.val))
		return ps.parsePostfix(node)

	case tokStar:
		ps.next()
		return NewMatchAllNode(), nil

	default:
		return nil, fmt.Errorf("unexpected token %q at position %d", t.val, t.pos)
	}
}

// parseRange parses [min TO max] syntax for numeric range queries.
func (ps *parseState) parseRange(field string) (*Node, error) {
	// consume '['
	if _, err := ps.expect(tokLBracket); err != nil {
		return nil, fmt.Errorf("expected '[' for range query")
	}

	// consume min value
	minTok, err := ps.expect(tokWord)
	if err != nil {
		return nil, fmt.Errorf("expected minimum value in range query")
	}

	// consume 'TO'
	if _, err := ps.expect(tokTO); err != nil {
		return nil, fmt.Errorf("expected 'TO' in range query")
	}

	// consume max value
	maxTok, err := ps.expect(tokWord)
	if err != nil {
		return nil, fmt.Errorf("expected maximum value in range query")
	}

	// consume ']'
	if _, err := ps.expect(tokRBracket); err != nil {
		return nil, fmt.Errorf("expected ']' for range query")
	}

	minVal, err := strconv.ParseFloat(minTok.val, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid minimum value %q in range query", minTok.val)
	}
	maxVal, err := strconv.ParseFloat(maxTok.val, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid maximum value %q in range query", maxTok.val)
	}

	return NewRangeNode(field, minVal, maxVal, true, true), nil
}

func (ps *parseState) parsePostfix(node *Node) (*Node, error) {
	if ps.peek().typ == tokCaret {
		ps.next()
		boostTok, err := ps.expect(tokWord)
		if err != nil {
			return nil, fmt.Errorf("expected boost value after ^")
		}
		boost, err := strconv.ParseFloat(boostTok.val, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid boost value %q", boostTok.val)
		}
		node.Boost = boost
	}
	return node, nil
}