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
		if(bytes.Compare(current.K, key) == -1) {
			current = current.Right
		} else if(bytes.Compare(current.K, key) == 1) {
			current = current.Left
		} else {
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

func (tree *RBTree) Delete(key []byte) {}

func (tree *RBTree) Search(key []byte) *RBTreeNode {
	BST()
	return nil
}

func (tree *RBTree) Print() {}