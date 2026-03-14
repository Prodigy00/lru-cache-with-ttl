package main

import (
	"fmt"
	"log"
	"time"
)

func expCallback(key string, value interface{}) {
	log.Printf("CB::key %v with value: %v removed from cache", key, value)
}

func main() {
	fmt.Println("Inititating new LRUCache...")

	cache := NewLRUCacheWithTTL(3, cacheOptions{
		shouldLog:      true,
		expiryCallback: expCallback,
	})

	cache.Set("1", 100, time.Duration(5*time.Second))
	cache.Set("2", 250, time.Duration(5*time.Second))
	cache.Get("1")
	cache.Set("4", 300, time.Duration(5*time.Second))
	cache.Set("3", 200, time.Duration(5*time.Second))
	cache.Get("4")
	cache.Set("5", 150, time.Duration(4*time.Second))
	time.Sleep(5 * time.Second)
	cache.Get("4")
	cache.Set("6", 350, time.Duration(5*time.Second))

	value, isExpired := cache.Get("5")
	fmt.Printf("value:%d, isExpired:%v\n", value, isExpired)
}
