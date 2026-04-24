// Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/onexstack/miniblog. The professional
// version of this repository is https://github.com/onexstack/onex.

package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/wire"

	"github.com/onexstack/miniblog/internal/pkg/log"
)

var ProviderSet = wire.NewSet(NewMemoryCache)

const (
	defaultTTL = 5 * time.Minute
)

type Cache interface {
	Get(ctx context.Context, key string, dest interface{}) bool
	Set(ctx context.Context, key string, value interface{}, ttl ...time.Duration)
	Delete(ctx context.Context, keys ...string)
	DeleteByPrefix(ctx context.Context, prefix string)
}

type cacheItem struct {
	value     []byte
	expiresAt time.Time
}

type memoryCache struct {
	mu    sync.RWMutex
	items map[string]cacheItem
}

func NewMemoryCache() Cache {
	c := &memoryCache{
		items: make(map[string]cacheItem),
	}
	go c.cleanup()
	return c
}

func (c *memoryCache) Get(ctx context.Context, key string, dest interface{}) bool {
	c.mu.RLock()
	item, ok := c.items[key]
	c.mu.RUnlock()

	if !ok {
		return false
	}

	if !item.expiresAt.IsZero() && time.Now().After(item.expiresAt) {
		c.mu.Lock()
		delete(c.items, key)
		c.mu.Unlock()
		return false
	}

	if err := json.Unmarshal(item.value, dest); err != nil {
		log.W(ctx).Errorw("Failed to unmarshal cache value", "key", key, "err", err)
		return false
	}

	return true
}

func (c *memoryCache) Set(ctx context.Context, key string, value interface{}, ttl ...time.Duration) {
	data, err := json.Marshal(value)
	if err != nil {
		log.W(ctx).Errorw("Failed to marshal cache value", "key", key, "err", err)
		return
	}

	item := cacheItem{
		value: data,
	}

	if len(ttl) > 0 && ttl[0] > 0 {
		item.expiresAt = time.Now().Add(ttl[0])
	} else {
		item.expiresAt = time.Now().Add(defaultTTL)
	}

	c.mu.Lock()
	c.items[key] = item
	c.mu.Unlock()
}

func (c *memoryCache) Delete(ctx context.Context, keys ...string) {
	c.mu.Lock()
	for _, key := range keys {
		delete(c.items, key)
	}
	c.mu.Unlock()
}

func (c *memoryCache) DeleteByPrefix(ctx context.Context, prefix string) {
	c.mu.Lock()
	for key := range c.items {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(c.items, key)
		}
	}
	c.mu.Unlock()
}

func (c *memoryCache) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, item := range c.items {
			if !item.expiresAt.IsZero() && now.After(item.expiresAt) {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}

func GenerateKey(prefix string, parts ...interface{}) string {
	if len(parts) == 0 {
		return prefix
	}

	h := sha256.New()
	for _, part := range parts {
		h.Write([]byte(fmt.Sprintf("%v|", part)))
	}
	hash := hex.EncodeToString(h.Sum(nil))[:16]

	return fmt.Sprintf("%s:%s", prefix, hash)
}

const (
	PrefixUserList = "user:list"
	PrefixPostList = "post:list"
)
