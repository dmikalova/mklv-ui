package preview

import (
	"container/list"
	"sync"
)

// Cache keeps the encoded images of a site by key, such as a day, and drops
// the least recently used one past its size. A site that draws its previews
// at run time draws each one once.
type Cache struct {
	mu    sync.Mutex
	size  int
	order *list.List
	items map[string]*list.Element
}

type cacheEntry struct {
	key string
	b   []byte
}

// NewCache returns a Cache of up to size images.
func NewCache(size int) *Cache {
	return &Cache{size: max(size, 1), order: list.New(), items: map[string]*list.Element{}}
}

// Get returns the image of key. On a miss it calls draw and keeps the
// result. A draw that fails, or that tells with keep false that the image
// is a fallback, is not kept.
func (c *Cache) Get(
	key string,
	draw func() (b []byte, keep bool, err error),
) ([]byte, bool, error) {
	c.mu.Lock()
	if e, ok := c.items[key]; ok {
		c.order.MoveToFront(e)
		ce, _ := e.Value.(cacheEntry)
		c.mu.Unlock()

		return ce.b, true, nil
	}
	c.mu.Unlock()

	b, keep, err := draw()
	if err != nil || !keep {
		return b, keep, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.items[key]; !ok {
		c.items[key] = c.order.PushFront(cacheEntry{key, b})
	}

	for c.order.Len() > c.size {
		last := c.order.Back()
		c.order.Remove(last)
		ce, _ := last.Value.(cacheEntry)
		delete(c.items, ce.key)
	}

	return b, true, nil
}
