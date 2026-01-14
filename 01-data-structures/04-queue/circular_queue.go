package queue

// LeetCode 622: Design Circular Queue
// Ring buffer implementation

type MyCircularQueue struct {
	data       []int
	head, tail int
	size, cap  int
}

func ConstructorCircular(k int) MyCircularQueue {
	return MyCircularQueue{data: make([]int, k), cap: k, head: 0, tail: -1}
}

func (q *MyCircularQueue) EnQueue(value int) bool {
	if q.IsFull() {
		return false
	}
	q.tail = (q.tail + 1) % q.cap
	q.data[q.tail] = value
	q.size++
	return true
}

func (q *MyCircularQueue) DeQueue() bool {
	if q.IsEmpty() {
		return false
	}
	q.head = (q.head + 1) % q.cap
	q.size--
	return true
}

func (q *MyCircularQueue) Front() int {
	if q.IsEmpty() {
		return -1
	}
	return q.data[q.head]
}

func (q *MyCircularQueue) Rear() int {
	if q.IsEmpty() {
		return -1
	}
	return q.data[q.tail]
}

func (q *MyCircularQueue) IsEmpty() bool { return q.size == 0 }
func (q *MyCircularQueue) IsFull() bool  { return q.size == q.cap }
