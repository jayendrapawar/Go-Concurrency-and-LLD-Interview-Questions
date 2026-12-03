package main

import (
	"hash/fnv"
	"sync"
)

// Follow-up questions:
// 1. How do you implement Range() across shards?
// 2. How do you avoid deadlocks when locking multiple shards?
// 3. What happens when multiple keys hash to the same shard?
// 4. How would you benchmark it against sync.Map?

const shardCount = 32

type Shard struct {
	mu sync.RWMutex
	m  map[string]interface{}
}

type ConcurrentMap struct {
	shards [shardCount]Shard
}

func NewConcurrentMap() *ConcurrentMap {
	c := &ConcurrentMap{}

	for i := range c.shards {
		c.shards[i].m = make(map[string]interface{})
	}

	return c
}

func (c *ConcurrentMap) getShard(key string) *Shard {
	h := fnv.New32a()
	h.Write([]byte(key))
	return &c.shards[h.Sum32()%shardCount]
}

func (c *ConcurrentMap) Set(key string, value interface{}) {
	s := c.getShard(key)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.m[key] = value
}

func (c *ConcurrentMap) Get(key string) (interface{}, bool) {
	s := c.getShard(key)

	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.m[key]
	return v, ok
}

func (c *ConcurrentMap) Delete(key string) {
	s := c.getShard(key)

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.m, key)
}