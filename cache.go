package main

import (
	"encoding/json"
	"slices"
	"sync"
	"time"
)

type Cache struct {
	cacheMap sync.Map
}

type CacheItem struct {
	Value      interface{}
	Expiration time.Time
}

type Message struct {
	Method string
	Params json.RawMessage
}

var CacheAllowList = []string{"a", "b", "c"}

func (c *Cache) Set(key string, value interface{}, expiration time.Duration) {
	c.cacheMap.Store(key, CacheItem{value, time.Now().Add(expiration)})

}

func (c *Cache) Get(key string) (interface{}, bool) {
	if val, ok := c.cacheMap.Load(key); ok {
		item := val.(CacheItem)
		if time.Now().Before(item.Expiration) {
			return item.Value, true
		}
		c.Delete(key)
	}
	return nil, false
}

func (c *Cache) Delete(key string) {
	c.cacheMap.Delete(key)
}

func (c *Cache) checkCache(data []byte) (key string, cacheable bool) {
	var message Message
	err := json.Unmarshal(data, &message)
	if err != nil {
		return "", false
	}
	if !slices.Contains(CacheAllowList, message.Method) {
		return "", false
	}

	key = message.Method + ":" + string(message.Params)
	return key, true
}

func (c *Cache) StartCacheCleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		c.cacheMap.Range(func(key, value any) bool {
			if !now.Before(value.(CacheItem).Expiration) {
				c.Delete(key.(string))
			}
			return true
		})
	}
}
