package main

import "fmt"

// Data structures: Bucket array + linked list + hash function.
// This implementation supports insert, find, erase and automatic resizing.

type Node struct {
	key   int
	value int
	next  *Node
}

type HashMap struct {
	buckets []*Node
	size    int
}

func NewHashMap(capacity int) *HashMap {
	if capacity < 1 {
		capacity = 4
	}

	return &HashMap{
		buckets: make([]*Node, capacity),
	}
}

func (h *HashMap) hash(key int) int {
	if key < 0 {
		key = -key
	}
	return key % len(h.buckets)
}

func (h *HashMap) Insert(key, value int) {
	index := h.hash(key)

	// Update existing key.
	for node := h.buckets[index]; node != nil; node = node.next {
		if node.key == key {
			node.value = value
			return
		}
	}

	// Insert new node.
	node := &Node{
		key:   key,
		value: value,
		next:  h.buckets[index],
	}

	h.buckets[index] = node
	h.size++

	if float64(h.size)/float64(len(h.buckets)) > 0.75 {
		h.resize()
	}
}

func (h *HashMap) Find(key int) (int, bool) {
	index := h.hash(key)

	for node := h.buckets[index]; node != nil; node = node.next {
		if node.key == key {
			return node.value, true
		}
	}

	return 0, false
}

func (h *HashMap) Erase(key int) bool {
	index := h.hash(key)

	var prev *Node
	curr := h.buckets[index]

	for curr != nil {
		if curr.key == key {
			if prev == nil {
				h.buckets[index] = curr.next
			} else {
				prev.next = curr.next
			}

			h.size--
			return true
		}

		prev = curr
		curr = curr.next
	}

	return false
}

func (h *HashMap) resize() {
	old := h.buckets
	h.buckets = make([]*Node, len(old)*2)

	for _, head := range old {
		for node := head; node != nil; {
			next := node.next
			index := h.hash(node.key)

			node.next = h.buckets[index]
			h.buckets[index] = node

			node = next
		}
	}
}

func main() {
	h := NewHashMap(4)

	h.Insert(1, 100)
	h.Insert(5, 500)
	h.Insert(9, 900)

	fmt.Println(h.Find(5)) // 500 true

	h.Erase(5)

	fmt.Println(h.Find(5)) // 0 false
}