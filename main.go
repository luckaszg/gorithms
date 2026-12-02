package main

import (
	"gorithms/tree"
)

func main() {
	rbTree := &tree.RBTree{}

	rbTree.Insert([]byte("key1"), []byte("value1"))
	
	rbTree.Insert([]byte("key2"), []byte("value2"))
	
	rbTree.Insert([]byte("key3"), []byte("value3"))

	rbTree.Delete([]byte("key1"))

	rbTree.Print()
}