package main

import "fmt"

type Node struct {
	data int
	prev *Node
	next *Node
}

type DoublyLinkedList struct {
	head *Node
	tail *Node
}

func (dll *DoublyLinkedList) InsertAtEnd(data int) {
	newNode := &Node{data: data}
	if dll.head == nil {
		dll.head = newNode
		dll.tail = newNode
		return
	}
	dll.tail.next = newNode
	newNode.prev = dll.tail
	dll.tail = newNode
}

func (dll *DoublyLinkedList) InsertAtBeginning(data int) {
	newNode := &Node{data: data}
	if dll.head == nil {
		dll.head = newNode
		dll.tail = newNode
		return
	}
	newNode.next = dll.head
	dll.head.prev = newNode
	dll.head = newNode
}

func (dll *DoublyLinkedList) DeleteNode(data int) {
	if dll.head == nil {
		return
	}

	current := dll.head
	for current != nil {
		if current.data == data {
			if current.prev != nil {
				current.prev.next = current.next
			} else {
				dll.head = current.next
			}

			if current.next != nil {
				current.next.prev = current.prev
			} else {
				dll.tail = current.prev
			}
			return
		}
		current = current.next
	}
}

func (dll *DoublyLinkedList) Display() {
	current := dll.head
	fmt.Print("Doubly Linked List: ")
	for current != nil {
		fmt.Printf("%d ", current.data)
		current = current.next
	}
	fmt.Println()
}

func (dll *DoublyLinkedList) DisplayReverse() {
	current := dll.tail
	fmt.Print("Reverse: ")
	for current != nil {
		fmt.Printf("%d ", current.data)
		current = current.prev
	}
	fmt.Println()
}

func main() {
	dll := DoublyLinkedList{}

	dll.InsertAtEnd(10)
	dll.InsertAtEnd(20)
	dll.InsertAtEnd(30)
	dll.Display()         
	dll.DisplayReverse()   

	dll.InsertAtBeginning(5)
	dll.Display()          
	dll.DisplayReverse()   

	dll.DeleteNode(20)
	dll.Display()         
	dll.DisplayReverse()   
}
