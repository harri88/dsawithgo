package linkedlist

import "fmt"

// Node represents an element in the linked list.
type Node struct {
	data int
	next *Node
}

// LinkedList represents the linked list itself.
type LinkedList struct {
	head *Node
	len  int
}

// Append adds a new node with the given data to the end of the list.
func (l *LinkedList) Append(data int) {
	newNode := &Node{data: data}

	// If the list is empty, the new node becomes the head.
	if l.head == nil {
		l.head = newNode
	} else {
		// Traverse to the end of the list.
		current := l.head
		for current.next != nil {
			current = current.next
		}
		// Add the new node at the end.
		current.next = newNode
	}
	l.len++
}

// Prepend adds a new node with the given data to the beginning of the list.
func (l *LinkedList) Prepend(data int) {
	newNode := &Node{data: data}
	// The new node's next pointer points to the current head.
	newNode.next = l.head
	// The new node becomes the new head.
	l.head = newNode
	l.len++
}

// Print displays the data of each node in the list.
func (l *LinkedList) Print() {
	if l.head == nil {
		fmt.Println("List is empty.")
		return
	}
	current := l.head
	for current != nil {
		fmt.Printf("%d -> ", current.data)
		current = current.next
	}
	fmt.Println("nil")
}

// func main() {
// 	// Create a new linked list.
// 	myList := LinkedList{}

// 	// Append some values.
// 	fmt.Println("Appending values...")
// 	myList.Append(10)
// 	myList.Append(20)
// 	myList.Append(30)
// 	myList.Print() // Output: 10 -> 20 -> 30 -> nil

// 	// Prepend a value.
// 	fmt.Println("\nPrepending a value...")
// 	myList.Prepend(5)
// 	myList.Print() // Output: 5 -> 10 -> 20 -> 30 -> nil
// }
