package tree

import "bytes"

type RBTree struct {
	Root *RBTreeNode
}

type RBTreeNode struct {
	K, V	[]byte
	Left, Right, Parent *RBTreeNode
	Color               bool // true for red, false for black
}

func (tree  *RBTree) Insert(key, value []byte) {
	z := &RBTreeNode{
		K: key,
		V: value,
		Color: true,
		Left: nil,
		Right: nil,
		Parent: nil,
	}

	var parent *RBTreeNode
	current := tree.Root
	for(current != nil) {
		parent = current
		compare := bytes.Compare(current.K, key)
		switch compare {
		case -1:
			current = current.Right
		case 1:
			current = current.Left
		default:
			current.V = value
			return
		}
	}

	z.Parent = parent

	if (parent == nil) {
		tree.Root = z
	} else if(bytes.Compare(z.K, parent.K) == -1) {
		parent.Left = z
	} else {
		parent.Right = z
	}

	tree.InsertFixup(z)
}

func (tree *RBTree) InsertFixup(z *RBTreeNode) {
	for(z.Parent != nil && z.Parent.Color) {
		if(z.Parent == z.Parent.Parent.Left) {
			uncle := z.Parent.Parent.Right
			if (uncle != nil && uncle.Color) {
				z.Parent.Color = false
				uncle.Color = false
				z.Parent.Parent.Color = true

				z = z.Parent.Parent
			} else {
				if (z == z.Parent.Right) {
					z = z.Parent
					tree.LeftRotate(z)
				}
				z.Parent.Color = false
				z.Parent.Parent.Color = true
				tree.RightRotate(z.Parent.Parent)
			}
		} else {
			uncle := z.Parent.Parent.Left
			if (uncle != nil && uncle.Color) {
				z.Parent.Color = false
				uncle.Color = false
				z.Parent.Parent.Color = true

				z = z.Parent.Parent
			} else {
				if (z == z.Parent.Left) {
					z = z.Parent
					tree.RightRotate(z)
				}
				z.Parent.Color = false
				z.Parent.Parent.Color = true
				tree.LeftRotate(z.Parent.Parent)
			}
		}
	}
	tree.Root.Color = false
}

func (tree *RBTree) LeftRotate(x *RBTreeNode) {
	y := x.Right
	x.Right = y.Left
	if (y.Left != nil) {
		y.Left.Parent = x
	}
	y.Parent = x.Parent

	if (x.Parent == nil) {
		tree.Root = y
 	} else if (x == x.Parent.Left) {
		x.Parent.Left = y
	} else {
		x.Parent.Right = y
	}
	y.Left = x
	x.Parent = y
}

func (tree *RBTree) RightRotate(x *RBTreeNode) {
	y := x.Left
	x.Left = y.Right
	if (y.Right != nil) {
		y.Right.Parent = x
	}
	y.Parent = x.Parent

	if (x.Parent == nil) {
		tree.Root = y
	} else if (x == x.Parent.Right) {
		x.Parent.Right = y
	} else {
		x.Parent.Left = y
	}
	y.Right = x
	x.Parent = y
}

func isRed(n *RBTreeNode) bool {
	return n != nil && n.Color
}

func (tree *RBTree) Delete(key []byte) {
	z := BST(tree.Root, key)

	if (z == nil) {
		return
	}

	y := z
	originalColor := y.Color
	var x, xParent *RBTreeNode

	if (z.Left == nil) {
		x = z.Right
		xParent = z.Parent
		tree.Transplant(z, z.Right)
	} else if (z.Right == nil) {
		x = z.Left
		xParent = z.Parent
		tree.Transplant(z, z.Left)
	} else {
		y = tree.Minimum(z.Right)
		originalColor = y.Color
		x = y.Right

		if (y.Parent == z) {
			xParent = y
		} else {
			xParent = y.Parent
			tree.Transplant(y, y.Right)
			y.Right = z.Right
			y.Right.Parent = y
		}
		tree.Transplant(z, y)

		y.Left = z.Left
		y.Left.Parent = y
		y.Color = z.Color
	}
	if (!originalColor) {
		tree.DeleteFixup(x, xParent)
	}
}

func (tree *RBTree) DeleteFixup(x, parent *RBTreeNode) {
	for (x != tree.Root && !isRed(x)) {
		if (x == parent.Left) {
			sibling := parent.Right
			if (isRed(sibling)) {
				sibling.Color = false
				parent.Color = true
				tree.LeftRotate(parent)
				sibling = parent.Right
			}
			if (!isRed(sibling.Left) && !isRed(sibling.Right)) {
				sibling.Color = true
				x = parent
				parent = x.Parent
			} else {
				if (!isRed(sibling.Right)) {
					sibling.Left.Color = false
					sibling.Color = true
					tree.RightRotate(sibling)
					sibling = parent.Right
				}
				sibling.Color = parent.Color
				parent.Color = false
				sibling.Right.Color = false
				tree.LeftRotate(parent)
				x = tree.Root
				parent = nil
			}
		} else {
			sibling := parent.Left
			if (isRed(sibling)) {
				sibling.Color = false
				parent.Color = true
				tree.RightRotate(parent)
				sibling = parent.Left
			}
			if (!isRed(sibling.Right) && !isRed(sibling.Left)) {
				sibling.Color = true
				x = parent
				parent = x.Parent
			} else {
				if (!isRed(sibling.Left)) {
					sibling.Right.Color = false
					sibling.Color = true
					tree.LeftRotate(sibling)
					sibling = parent.Left
				}
				sibling.Color = parent.Color
				parent.Color = false
				sibling.Left.Color = false
				tree.RightRotate(parent)
				x = tree.Root
				parent = nil
			}
		}
	}
	if (x != nil) {
		x.Color = false
	}
}

func (tree *RBTree) Transplant(u, v *RBTreeNode) {
	if (u.Parent == nil) {
		tree.Root = v
	} else if (u == u.Parent.Left) {
		u.Parent.Left = v
	} else {
		u.Parent.Right = v
	}
	if (v != nil) {
		v.Parent = u.Parent
	}
}

func (tree *RBTree) Minimum(node *RBTreeNode) *RBTreeNode {
	for (node.Left != nil) {
		node = node.Left
	}
	return node
}

func (tree *RBTree) Search(key []byte) *RBTreeNode {
	return BST(tree.Root, key)
}

func (tree *RBTree) Print() {
	DFS(tree.Root)
}