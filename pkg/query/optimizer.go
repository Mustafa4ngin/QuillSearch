package query

import "sort"

// Optimize applies algebraic simplifications and reordering to a query tree
// to improve execution performance.
func Optimize(node *Node) *Node {
	if node == nil {
		return nil
	}

	node = flattenBooleans(node)
	node = eliminateRedundant(node)
	node = reorderBySelectivity(node)

	return node
}

// flattenBooleans merges nested AND(AND(...)) into a single AND, same for OR.
func flattenBooleans(node *Node) *Node {
	for i, child := range node.Children {
		node.Children[i] = flattenBooleans(child)
	}

	if node.Type != NodeBoolAnd && node.Type != NodeBoolOr {
		return node
	}

	var flattened []*Node
	for _, child := range node.Children {
		if child.Type == node.Type {
			flattened = append(flattened, child.Children...)
		} else {
			flattened = append(flattened, child)
		}
	}
	node.Children = flattened
	return node
}

// eliminateRedundant removes duplicate terms within the same boolean clause
// and simplifies single-child boolean nodes.
func eliminateRedundant(node *Node) *Node {
	for i, child := range node.Children {
		node.Children[i] = eliminateRedundant(child)
	}

	if node.Type == NodeBoolAnd || node.Type == NodeBoolOr {
		if len(node.Children) == 1 {
			return node.Children[0]
		}

		seen := make(map[string]bool)
		var unique []*Node
		for _, child := range node.Children {
			key := nodeKey(child)
			if !seen[key] {
				seen[key] = true
				unique = append(unique, child)
			}
		}
		node.Children = unique

		if len(node.Children) == 1 {
			return node.Children[0]
		}
	}

	// NOT(NOT(x)) = x
	if node.Type == NodeBoolNot && len(node.Children) == 1 && node.Children[0].Type == NodeBoolNot {
		return node.Children[0].Children[0]
	}

	return node
}

// reorderBySelectivity puts the most selective (fewest-matching) clauses first
// in AND queries so the intersections start small. For OR queries, puts the
// least selective (most-matching) clauses first.
func reorderBySelectivity(node *Node) *Node {
	for i, child := range node.Children {
		node.Children[i] = reorderBySelectivity(child)
	}

	if node.Type == NodeBoolAnd {
		sort.Slice(node.Children, func(i, j int) bool {
			return estimateCost(node.Children[i]) < estimateCost(node.Children[j])
		})
	} else if node.Type == NodeBoolOr {
		sort.Slice(node.Children, func(i, j int) bool {
			return estimateCost(node.Children[i]) > estimateCost(node.Children[j])
		})
	}

	return node
}

// estimateCost provides a rough cardinality estimate for query plan ordering.
func estimateCost(node *Node) int {
	switch node.Type {
	case NodeTerm:
		return 10
	case NodePhrase:
		return 5
	case NodeWildcard:
		return 100
	case NodeMatchAll:
		return 10000
	case NodeBoolNot:
		return 1000
	case NodeBoolAnd:
		min := 10000
		for _, c := range node.Children {
			cost := estimateCost(c)
			if cost < min {
				min = cost
			}
		}
		return min
	case NodeBoolOr:
		sum := 0
		for _, c := range node.Children {
			sum += estimateCost(c)
		}
		return sum
	case NodeRange:
		return 50
	case NodeFuzzy:
		return 80
	case NodeField:
		if len(node.Children) > 0 {
			return estimateCost(node.Children[0])
		}
		return 10
	default:
		return 10
	}
}

func nodeKey(n *Node) string {
	switch n.Type {
	case NodeTerm:
		return "T:" + n.Term
	case NodePhrase:
		return "P:" + n.Term
	case NodeWildcard:
		return "W:" + n.Term
	case NodeField:
		if len(n.Children) > 0 {
			return "F:" + n.Field + ":" + nodeKey(n.Children[0])
		}
		return "F:" + n.Field
	default:
		return n.Type.String()
	}
}