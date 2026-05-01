package pokecache

import (
	"sync"
	"time"
)

func NewCache(interval time.Duration) *Cache {
	c := Cache{cache: map[string]cacheEntry{}, mu: sync.Mutex{}}
	go c.reapLoop(interval)
	return &c
}

type Cache struct {
	cache map[string]cacheEntry
	mu    sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func (c Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = cacheEntry{createdAt: time.Now(), val: val}
}

func (c Cache) Get(key string) ([]byte, bool) {
	entry, exists := c.cache[key]
	if exists {
		return entry.val, true
	}
	return []byte{}, false
}

func (c Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		//check entries and remove any created older than interval
		for key, entry := range c.cache {
			if time.Since(entry.createdAt) > interval {
				c.mu.Lock()
				delete(c.cache, key)
				c.mu.Unlock()
			}
		}
	}
}
