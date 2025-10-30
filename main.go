package main

import "math/rand"

// Node represents a single node in a Treap (Tree + Heap).
// It stores a score (the key), a randomly assigned priority,
// and a size field for order-statistic queries.
// The tree is ordered by score (BST property)
// and balanced by priority (min-heap property).
type Node struct {
	priority int64
	left     *Node
	right    *Node
	score    int
	size     int
}

// Insert adds a new score into the Treap while maintaining both
// the BST (by score) and heap (by priority) properties.
// It returns the (possibly new) root node after insertion.
func (n *Node) Insert(score int) *Node {
	if n == nil {
		return &Node{
			priority: rand.Int63(),
			score:    score,
			left:     nil,
			right:    nil,
			size:     1,
		}
	}

	if score < n.score {
		n.left = n.left.Insert(score)
		if n.left != nil && n.left.priority < n.priority {
			n = rotateRight(n)
		}
	} else {
		n.right = n.right.Insert(score)
		if n.right != nil && n.right.priority < n.priority {
			n = rotateLeft(n)
		}
	}

	UpdateSize(n)
	return n
}

// rotateRight performs a right rotation around node n.
// Used when the left child has a smaller priority (heap violation).
func rotateRight(n *Node) *Node {
	if n == nil || n.left == nil {
		return n
	}
	left := n.left
	n.left = left.right
	left.right = n
	UpdateSize(n)
	UpdateSize(left)
	return left
}

// rotateLeft performs a left rotation around node n.
// Used when the right child has a smaller priority (heap violation).
func rotateLeft(n *Node) *Node {
	if n == nil || n.right == nil {
		return n
	}
	right := n.right
	n.right = right.left
	right.left = n
	UpdateSize(n)
	UpdateSize(right)
	return right
}

// UpdateSize recalculates the size (subtree node count) of n.
// Must be called after every structural modification (insert/delete/rotation).
func UpdateSize(n *Node) {
	if n == nil {
		return
	}
	n.size = 1 + size(n.left) + size(n.right)
}

// size safely returns the size of a node's subtree.
// Returns 0 if the node is nil.
func size(n *Node) int {
	if n == nil {
		return 0
	}
	return n.size
}

// FindRank returns how many nodes (scores) in the Treap
// are strictly less than the given score.
// If the score does not exist, it still returns the count
// of smaller elements (i.e., the position where the score would appear).
func (n *Node) FindRank(score int) int {
	current := n
	if current != nil {
		if score < current.score {
			return current.left.FindRank(score)
		} else if score > current.score {
			return size(current.left) + 1 + current.right.FindRank(score)
		} else {
			return size(n.left)
		}
	}
	return 0
}

// FindKth returns the score of the node at the given rank (0-indexed).
// Returns -1 if the rank is out of bounds.
// Example: FindKth(0) returns the smallest score, FindKth(size-1) the largest.
func (n *Node) FindKth(rank int) int {
	if rank < 0 || rank >= size(n) {
		return -1
	}

	if n == nil {
		return -1
	}

	leftSize := size(n.left)

	if rank < leftSize {
		return n.left.FindKth(rank)
	} else if rank == leftSize {
		return n.score
	} else {
		newRank := rank - leftSize - 1
		return n.right.FindKth(newRank)
	}
}

// Delete removes a node with the given score from the Treap
// while maintaining both BST and heap properties.
// It returns the (possibly new) root node after deletion.
func Delete(n *Node, score int) *Node {
	if n == nil {
		return nil
	}

	if score < n.score {
		n.left = Delete(n.left, score)
	} else if score > n.score {
		n.right = Delete(n.right, score)
	} else {
		if n.left == nil && n.right == nil {
			return nil
		}
		if n.left == nil {
			return n.right
		} else if n.right == nil {
			return n.left
		}
		if n.left != nil && n.right != nil {
			if n.left.priority < n.right.priority {
				n = rotateRight(n)
				n.right = Delete(n.right, score)
			} else {
				n = rotateLeft(n)
				n.left = Delete(n.left, score)
			}

		}
	}

	UpdateSize(n)
	return n
}
