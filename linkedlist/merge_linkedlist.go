package linkedlist

// CreateLinkedList creates a linked list from the given slice of integers and returns the head of the linked list.
func CreateLinkedList(nums []int) *Node {
	if len(nums) == 0 {
		return nil
	}
	head := &Node{data: nums[0]}
	current := head
	for i := 1; i < len(nums); i++ {
		current.next = &Node{data: nums[i]}
		current = current.next
	}
	return head
}

// MergeTwoLists merges two sorted linked lists.
func MergeTwoLists(list1 *Node, list2 *Node) *Node {
	dummy := &Node{}
	current := dummy

	for list1 != nil && list2 != nil {
		if list1.data < list2.data {
			current.next = list1
			list1 = list1.next
		} else {
			current.next = list2
			list2 = list2.next
		}
		current = current.next
	}

	if list1 != nil {
		current.next = list1
	} else {
		current.next = list2
	}

	return dummy.next
}
