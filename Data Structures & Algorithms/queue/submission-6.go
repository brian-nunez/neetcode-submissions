type Node struct {
	Value int
	Next *Node
	Previous *Node
}

func NewNode(value int, next *Node, previous *Node) *Node {
	return &Node{
		Value: value,
		Next: next,
		Previous: previous,
	}	
}

type Deque struct {
	head *Node
	tail *Node
	length int
}


func NewDeque() *Deque {
	return &Deque{
		head: nil,
		tail: nil,
		length: 0,
	}
}

func (d *Deque) IsEmpty() bool {
	return d.length == 0
}

func (d *Deque) Append(value int) {
	n := NewNode(value, nil, d.tail)

	if d.tail != nil {
		d.tail.Next = n
	}

	d.tail = n
	d.length++

	if d.head == nil {
		d.head = d.tail
	}
}

func (d *Deque) AppendLeft(value int) {
	n := NewNode(value, d.head, nil)

	if d.head != nil {
		d.head.Previous = n
	}

	d.head = n
	d.length++

	if d.tail == nil {
		d.tail = d.head
	}
}

func (d *Deque) Pop() int {
	node := d.tail

	if node == nil {
		return -1
	}

	d.tail = d.tail.Previous
	d.length--

	if d.tail != nil {
		d.tail.Next = nil
	}

	if d.length == 0 {
		d.head = d.tail
	}


	return node.Value
}

func (d *Deque) PopLeft() int {
	node := d.head

	if node == nil {
		return -1
	}

	d.head = d.head.Next
	d.length--

	if d.head != nil {
		d.head.Previous = nil
	}

	if d.length == 0 {
		d.tail = d.head
	}

	return node.Value
}
