package main

import (
	"container/list"
	"fmt"
	"log"
	"sync"
	"time"
)

type Item struct {
	key    string
	value  interface{}
	expiry time.Time
}

type ItemExpiryCallback func(key string, value interface{})

type cacheOptions struct {
	shouldLog      bool
	expiryCallback ItemExpiryCallback
}

type LRUCache struct {
	cacheMap map[string]*list.Element
	list     *list.List
	capacity int
	options  cacheOptions
	sync.RWMutex
}

func NewLRUCacheWithTTL(capacity int, options cacheOptions) *LRUCache {
	if capacity <= 0 {
		return nil
	}

	return &LRUCache{
		capacity: capacity,
		list:     list.New(),
		options:  options,
		cacheMap: make(map[string]*list.Element),
	}
}

// Set sets a new key and value into the cache with a TTL option.
// It returns true if a new element has been created.
// TTL - time-to-live
func (lru *LRUCache) Set(key string, value interface{}, ttl time.Duration) bool {
	lru.Lock()
	defer lru.Unlock()

	expiry := time.Now().Add(ttl)

	// func() is set to run after the ttl set for a cache entry
	// It moves the list element to the tail of the doubly linked list
	// It will be removed at the next lru.Set Operation where the capacity of the cache is reached
	time.AfterFunc(ttl, func() {
		if lru.options.shouldLog {
			log.Printf("Expiring key: %s", key)
		}
		lru.Lock()
		defer lru.Unlock()

		if found, ok := lru.cacheMap[key]; ok {
			item := found.Value.(*Item)

			if time.Now().After(item.expiry) {
				lru.list.MoveToBack(found)
			}

			if lru.options.shouldLog {
				log.Printf("Item moved to tail of list")
			}
		}
	})

	if foundItem, ok := lru.cacheMap[key]; ok {
		item := foundItem.Value.(*Item)
		item.value = value
		item.expiry = expiry

		lru.list.MoveToFront(foundItem)

		if lru.options.shouldLog {
			log.Printf("Item %s moved to front of list", key)
			lru.printList()
		}

		return true
	}

	item := &Item{
		key:    key,
		value:  value,
		expiry: expiry,
	}

	e := lru.list.PushFront(item)

	lru.cacheMap[key] = e

	if lru.list.Len() > lru.capacity {
		lru.removeTailElement()
	}

	if lru.options.shouldLog {
		log.Printf("%s item added to front of list", key)
		lru.printList()
	}

	return true
}

// Get gets by key and returns the value and if the entry is expired.
// If expired it is moved to the back of the list else it gets
// moved  to front as the most recently used
func (lru *LRUCache) Get(key string) (value interface{}, expired bool) {
	lru.RLock()
	defer lru.RUnlock()

	if found, ok := lru.cacheMap[key]; ok {
		item := found.Value.(*Item)

		//treat expired data as cache miss
		expired := time.Now().After(item.expiry)
		if expired {
			return nil, expired
		}

		lru.list.MoveToFront(found)
		return item.value, expired
	}

	return nil, true
}

// removeElement removes an element of the referenced doubly linked list
// It also deletes the item from the cacheMap and calls the itemExpiryCallback
func (lru *LRUCache) removeElement(item *list.Element) {
	if item == nil {
		return
	}

	lru.list.Remove(item)

	found := item.Value.(*Item)
	delete(lru.cacheMap, found.key)

	if lru.options.shouldLog {
		log.Printf("removing item...key:%v, value:%v, exp:%v", found.key, found.value, found.expiry)
		lru.printList()
	}
	if lru.options.expiryCallback != nil {
		lru.options.expiryCallback(found.key, found.value)
	}
}

// removeTailElement removes the tail element of the list and deletes it from the cache
func (lru *LRUCache) removeTailElement() {
	lru.removeElement(lru.list.Back())
}

// printList logs all the elements of the doubly linked list from head to tail
func (lru *LRUCache) printList() {
	for p := lru.list.Front(); p != nil; p = p.Next() {
		item := p.Value.(*Item)
		fmt.Printf("key: %s, value: %v \n", item.key, item.value)
	}
}
