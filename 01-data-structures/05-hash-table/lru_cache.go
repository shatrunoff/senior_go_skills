package hashtable

// LeetCode 146: LRU Cache
// Hash map + Doubly linked list
// Time: O(1) для get и put

type LRUCache struct {
	cap        int
	cache      map[int]*node
	head, tail *node
}

type node struct {
	key, val   int
	prev, next *node
}

func ConstructorLRU(capacity int) LRUCache {
	head, tail := &node{}, &node{}
	head.next, tail.prev = tail, head
	return LRUCache{cap: capacity, cache: make(map[int]*node), head: head, tail: tail}
}

func (c *LRUCache) Get(key int) int {
	if n, ok := c.cache[key]; ok {
		c.moveToHead(n)
		return n.val
	}
	return -1
}

func (c *LRUCache) Put(key int, value int) {
	if n, ok := c.cache[key]; ok {
		n.val = value
		c.moveToHead(n)
		return
	}

	n := &node{key: key, val: value}
	c.cache[key] = n
	c.addToHead(n)

	if len(c.cache) > c.cap {
		removed := c.removeTail()
		delete(c.cache, removed.key)
	}
}

func (c *LRUCache) addToHead(n *node) {
	n.prev = c.head
	n.next = c.head.next
	c.head.next.prev = n
	c.head.next = n
}

func (c *LRUCache) remove(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *LRUCache) moveToHead(n *node) {
	c.remove(n)
	c.addToHead(n)
}

func (c *LRUCache) removeTail() *node {
	n := c.tail.prev
	c.remove(n)
	return n
}
