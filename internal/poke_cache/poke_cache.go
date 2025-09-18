package poke_cache

import (
	"time"
	"sync"
)

func NewCache(interval time.Duration) *Cache {
 	c := &Cache{
		cache: 		make(map[string]cacheEntry),
		interval: 	interval,
		mu:			sync.Mutex{},
 	}

	ticker:= time.NewTicker(interval)

 	go func() {
		defer ticker.Stop()

		for range ticker.C {
			c.reapCache()
		}
	}()

 	return c
}
func (c Cache) Add(key string, v []byte) {
	entry := cacheEntry{
		createdAt: time.Now(),
		value: v,
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = entry	
}
func (c Cache) Get(key string) (v []byte, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.cache[key]
	if !ok {
		return nil, false
	}
	return entry.value, true
}
func (c Cache) reapCache() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for key, entry := range c.cache {
		age := time.Since(entry.createdAt)
		
		if age > c.interval {
			delete(c.cache, key)
		}
	}
	
}