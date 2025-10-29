package cache

import (
	"net/http"
	"sync"
	"time"
)

type ResponseData struct {
	Headers    http.Header
	Body       []byte
	StatusCode int
	CachedAt   time.Time
}

type Cache struct {
	sync.RWMutex
	store map[string]ResponseData
}

func NewCache() *Cache {
	return &Cache{
		store: make(map[string]ResponseData),
	}
}

func Key(r *http.Request) string {
	return r.Method + ":" + r.URL.String()
}

func (c *Cache) Get(key string) (ResponseData, bool) {
	c.RLock()
	defer c.RUnlock()
	data, ok := c.store[key]
	return data, ok
}

func (c *Cache) Set(key string, data ResponseData) {
	c.Lock()
	defer c.Unlock()
	data.CachedAt = time.Now()
	c.store[key] = data
}

func (c *Cache) Clear() {
	c.Lock()
	defer c.Unlock()
	c.store = make(map[string]ResponseData)
}