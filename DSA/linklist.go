package main

import "fmt"

type Node struct {
	val  int
	next *Node
}

func Insert(n *Node, val int) *Node {
	if n == nil {
		n = &Node{
			val: val,
		}
		return n
	}
	curr := n
	for curr.next != nil {
		curr = curr.next
	}
	curr.next = &Node{
		val: val,
	}
	return n
}

func Print(n *Node) {
	if n == nil {
		fmt.Println("list is empty")
		return
	}
	curr := n

	for curr != nil {
		fmt.Println(curr.val)
		curr = curr.next
	}
	return
}

func Search(n *Node, v int) bool {
	if n == nil {
		return false
	}
	curr := n

	for curr != nil {
		if curr.val == v {
			return true
		}
		curr = curr.next
	}
	return false
}

func Delete(n *Node, v int) *Node{
	if n == nil {
		return nil
	}
	curr := n

	if curr.val == v {
		curr = curr.next
		return curr
	}

	for curr.next != nil {
		if curr.next.val == v {
			curr.next = curr.next.next
			break
		}
		curr = curr.next
	}
	return n
}
func main() {
	var head *Node

	arr := []int{2, 5, 6}
	for _, v := range arr {
		head = Insert(head, v)
	}

	Print(head)
	Search(head, 2)
	Search(head, 5)
	Search(head, 6)

	head = Delete(head, 6)
	Print(head)

	head = Delete(head, 2)
	Print(head)


}
