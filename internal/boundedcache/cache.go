// Package boundedcache remembers values computed from keys, up to a limit,
// so work that many requests repeat is done once without the memory growing
// for as long as a server runs.
package boundedcache

import "sync"

// Cache remembers values by key in two generations. New values go into the
// current generation; once its entries weigh more than the limit, it
// becomes the previous generation and the one before is dropped. A value
// found in the previous generation moves back into the current one, so the
// values still in use stay and those no longer asked for go. A cache holds
// at most twice its limit, plus the last entry that filled a generation.
//
// A cache is safe for concurrent use.
type Cache[Key comparable, Value any] struct {
	mutex sync.Mutex
	// limit is how much the entries of one generation may weigh.
	limit int
	// weigh tells how much an entry weighs, such as its size in bytes.
	weigh func(Key, Value) int
	// current and previous are the two generations; currentWeight is what
	// the entries of the current one weigh.
	current, previous map[Key]Value
	currentWeight     int
}

// New returns an empty cache whose generations each hold entries weighing
// up to limit, as weigh weighs them.
func New[Key comparable, Value any](limit int, weigh func(Key, Value) int) *Cache[Key, Value] {
	return &Cache[Key, Value]{limit: limit, weigh: weigh, current: map[Key]Value{}, previous: map[Key]Value{}}
}

// Get returns the value remembered for key, and whether there is one.
func (cache *Cache[Key, Value]) Get(key Key) (Value, bool) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	if value, found := cache.current[key]; found {
		return value, true
	}
	value, found := cache.previous[key]
	if found {
		delete(cache.previous, key)
		cache.keep(key, value)
	}
	return value, found
}

// Put remembers value for key, in place of any value remembered before.
func (cache *Cache[Key, Value]) Put(key Key, value Value) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	delete(cache.previous, key)
	cache.keep(key, value)
}

// Length is how many values the cache remembers.
func (cache *Cache[Key, Value]) Length() int {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	return len(cache.current) + len(cache.previous)
}

// keep puts an entry into the current generation, starting a new one first
// when the entry would make it weigh more than the limit.
func (cache *Cache[Key, Value]) keep(key Key, value Value) {
	weight := cache.weigh(key, value)
	if kept, found := cache.current[key]; found {
		cache.currentWeight -= cache.weigh(key, kept)
	} else if cache.currentWeight+weight > cache.limit && len(cache.current) > 0 {
		cache.previous = cache.current
		cache.current = map[Key]Value{}
		cache.currentWeight = 0
	}
	cache.current[key] = value
	cache.currentWeight += weight
}
