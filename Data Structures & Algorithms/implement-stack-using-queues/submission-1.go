type MyStack struct {
	stack []int
}

func Constructor() MyStack {
	return MyStack{}
}

func (this *MyStack) Push(x int) {
	this.stack = append(this.stack, x)

	for range len(this.stack) - 1 {
		front := this.stack[0]
		this.stack = this.stack[1:]
		this.stack = append(this.stack, front)
	}
}

func (this *MyStack) Pop() int {
	item := this.stack[0]

	this.stack = this.stack[1:]

	return item
}

func (this *MyStack) Top() int {
	return this.stack[0]
}

func (this *MyStack) Empty() bool {
	return len(this.stack) == 0
}


/**
 * Your MyStack object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param2 := obj.Pop();
 * param3 := obj.Top();
 * param4 := obj.Empty();
 */
