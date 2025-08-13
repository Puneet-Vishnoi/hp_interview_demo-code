package main

import "fmt"

type Node struct {
	val   int
	left  *Node
	right *Node
}

func Insert(n *Node, val int) *Node {
	if n == nil {
		n = &Node{val: val}
		return n
	}
	if val <= n.val {
		n.left = Insert(n.left, val)
	} else {
		n.right = Insert(n.right, val)
	}
	return n
}

func Inorder(n *Node) {
	if n == nil {
		return
	}
	Inorder(n.left)
	fmt.Println(n.val)
	Inorder(n.right)
}

func Search(n *Node, v int) bool {
	if n == nil {
		return false
	}
	if n.val == v {
		return true
	}
	if v < n.val {
		return Search(n.left, v)
	} else {
		return Search(n.right, v)
	}
}

func main() {
	var n *Node
	arr := []int{4, 5, 1, 3, 9}
	for _, v := range arr {
		n = Insert(n, v)
	}

	fmt.Println("Inorder Traversal:")
	Inorder(n)

	fmt.Println("Search 8:", Search(n, 8)) // Output: false
	fmt.Println("Search 5:", Search(n, 5)) // Output: true
}
