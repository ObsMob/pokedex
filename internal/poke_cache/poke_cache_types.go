package poke_cache

import (
	"time"
	"sync"
)

type Cache struct {
	cache	  map[string]cacheEntry
	interval  time.Duration
	mu		  sync.Mutex 
}
type cacheEntry struct {
	createdAt 	time.Time
	value		[]byte
}