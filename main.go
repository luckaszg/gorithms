package main

import (
	"github.com/luckaszg/gorithms/tree"
)

func main() {
	rbTree := &tree.RBTree{}

	rbTree.Insert([]byte{1}, []byte("value1"))
	
	rbTree.Insert([]byte{3}, []byte("value3"))
	
	rbTree.Insert([]byte{5}, []byte("value5"))

	rbTree.Insert([]byte{2}, []byte("value2"))

	rbTree.Insert([]byte{4}, []byte("value4"))

	// rbTree.Delete([]byte{1})

	rbTree.Print()
}