package tree

import (
	"bytes"
)


func BST(tree *RBTreeNode, key []byte) *RBTreeNode {
	current := tree
	for (current != nil) {
		compare := bytes.Compare(current.K, key)
		switch compare {
		case 0:
			return current
		case -1:
			current = current.Right
		case 1:
			current = current.Left
		}
	}
	return nil
}

func DFS(tree *RBTreeNode) {
	if (tree == nil) {
		return
	}
	DFS(tree.Left)
	// cast bytes to string for printing
	println(string(tree.K), string(tree.V))
	DFS(tree.Right)
}