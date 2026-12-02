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