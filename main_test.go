package main

import (
	"testing"
)

func TestTreapOperations(t *testing.T) {
	tests := []struct {
		name     string
		sequence []int
		ops      func(root *Node) bool
	}{
		{
			name:     "Insert single node",
			sequence: []int{10},
			ops: func(root *Node) bool {
				return size(root) == 1 && root.score == 10
			},
		},
		{
			name:     "Insert multiple nodes",
			sequence: []int{50, 20, 70, 10, 30, 60, 80},
			ops: func(root *Node) bool {
				if size(root) != 7 {
					return false
				}
				// Rank of 30 = 2 (10,20 are smaller)
				return root.FindRank(30) == 2
			},
		},
		{
			name:     "FindKth correctness",
			sequence: []int{50, 20, 70, 10, 30, 60, 80},
			ops: func(root *Node) bool {
				// sorted: 10,20,30,50,60,70,80
				return root.FindKth(0) == 10 &&
					root.FindKth(3) == 50 &&
					root.FindKth(6) == 80
			},
		},
		{
			name:     "FindKth out of range returns -1",
			sequence: []int{10, 20, 30},
			ops: func(root *Node) bool {
				return root.FindKth(-1) == -1 && root.FindKth(3) == -1
			},
		},
		{
			name:     "Delete leaf node",
			sequence: []int{10, 20, 30},
			ops: func(root *Node) bool {
				root = Delete(root, 30)
				return size(root) == 2 && root.FindRank(30) == 2
			},
		},
		{
			name:     "Delete node with one child",
			sequence: []int{10, 5, 1},
			ops: func(root *Node) bool {
				root = Delete(root, 5)
				return size(root) == 2 && root.FindRank(10) == 1
			},
		},
		{
			name:     "Delete node with two children",
			sequence: []int{50, 20, 70, 10, 30, 60, 80},
			ops: func(root *Node) bool {
				root = Delete(root, 20)
				return size(root) == 6 && root.FindRank(30) == 1
			},
		},
		{
			name:     "Delete from empty tree",
			sequence: []int{},
			ops: func(root *Node) bool {
				root = Delete(root, 10)
				return root == nil
			},
		},
		{
			name:     "Insert duplicates (right subtree policy)",
			sequence: []int{10, 10, 10},
			ops: func(root *Node) bool {
				// All inserted to right (duplicates allowed)
				return size(root) == 3 && root.FindRank(10) == 0
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var root *Node
			for _, v := range tt.sequence {
				root = root.Insert(v)
			}
			if !tt.ops(root) {
				t.Errorf("Test failed for %s", tt.name)
			}
		})
	}
}

func TestTreapSizeConsistency(t *testing.T) {
	var root *Node
	values := []int{10, 20, 30, 40, 50}
	for _, v := range values {
		root = root.Insert(v)
	}

	// Delete all one by one, size should decrement each time
	for i := len(values) - 1; i >= 0; i-- {
		expected := i
		root = Delete(root, values[i])
		if size(root) != expected {
			t.Fatalf("expected size %d, got %d after deleting %d", expected, size(root), values[i])
		}
	}
}
