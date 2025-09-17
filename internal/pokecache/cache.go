package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	mutex    sync.RWMutex
	entries  map[string]cacheEntry
	interval time.Duration
	done     chan struct{}
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		interval: interval,
		entries:  map[string]cacheEntry{},
		done:     make(chan struct{}),
	}

	go cache.reapLoop()

	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mutex.Lock()

	if _, ok := c.entries[key]; !ok {
		c.entries[key] = cacheEntry{
			createdAt: time.Now(),
			val:       val,
		}
	}

	c.mutex.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mutex.RLock()

	entry, ok := c.entries[key]

	c.mutex.RUnlock()

	return entry.val, ok
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.mutex.Lock()
			for key, entry := range c.entries {
				if time.Since(entry.createdAt) > c.interval {
					delete(c.entries, key)
				}
			}
			c.mutex.Unlock()

		case <-c.done:
			return
		}
	}
}

func (c *Cache) Close() {
	close(c.done)
}
