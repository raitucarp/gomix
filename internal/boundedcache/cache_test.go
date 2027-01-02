package boundedcache

import (
	"strconv"
	"sync"
	"testing"
)

// weighOne weighs every entry the same, so a limit counts entries.
func weighOne(string, int) int { return 1 }

func TestCacheRemembersValues(t *testing.T) {
	cache := New(10, weighOne)
	if _, found := cache.Get("a"); found {
		t.Fatal("an empty cache found a value")
	}
	cache.Put("a", 1)
	cache.Put("a", 2)
	if value, found := cache.Get("a"); !found || value != 2 {
		t.Fatalf("Get(a) = %d, %v; want 2, true", value, found)
	}
	if cache.Length() != 1 {
		t.Errorf("Length = %d after putting one key twice, want 1", cache.Length())
	}
}

// However many keys go in, the cache holds no more than two generations.
func TestCacheStaysWithinItsLimit(t *testing.T) {
	cache := New(3, weighOne)
	for index := range 100 {
		cache.Put(strconv.Itoa(index), index)
		if cache.Length() > 6 {
			t.Fatalf("after %d keys the cache holds %d, more than twice its limit", index+1, cache.Length())
		}
	}
	if _, found := cache.Get("0"); found {
		t.Error("the first key was kept after 100 others")
	}
	if value, found := cache.Get("99"); !found || value != 99 {
		t.Errorf("the last key was lost: %d, %v", value, found)
	}
}

// A value asked for again moves into the current generation and outlives
// values no longer asked for.
func TestCacheKeepsWhatIsInUse(t *testing.T) {
	cache := New(2, weighOne)
	cache.Put("used", 1)
	for index := range 20 {
		cache.Put(strconv.Itoa(index), index)
		if _, found := cache.Get("used"); !found {
			t.Fatalf("a key asked for after every put was dropped after %d puts", index+1)
		}
	}
}

// An entry heavier than the limit is still remembered, in a generation of
// its own.
func TestCacheKeepsAHeavyEntry(t *testing.T) {
	cache := New(4, func(key string, _ int) int { return len(key) })
	cache.Put("ab", 1)
	cache.Put("heavier than the limit", 2)
	if _, found := cache.Get("heavier than the limit"); !found {
		t.Error("a heavy entry was not remembered")
	}
	if _, found := cache.Get("ab"); !found {
		t.Error("the entry before a heavy one was dropped at once")
	}
}

func TestCacheIsSafeForConcurrentUse(t *testing.T) {
	cache := New(50, weighOne)
	var group sync.WaitGroup
	for worker := range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			for index := range 1000 {
				key := strconv.Itoa((worker*7 + index) % 120)
				if value, found := cache.Get(key); found && strconv.Itoa(value) != key {
					t.Errorf("Get(%s) = %d", key, value)
					return
				}
				number, _ := strconv.Atoi(key)
				cache.Put(key, number)
			}
		}()
	}
	group.Wait()
	if cache.Length() > 100 {
		t.Errorf("the cache holds %d, more than twice its limit", cache.Length())
	}
}
