package media

import (
	"sync"
	"time"
)

const (
	previewCacheTTL        = 10 * time.Minute
	previewCacheMaxEntries = 24
)

type compressPreviewEntry struct {
	Token         string
	FileID        int64
	OriginalHash  string
	OriginalSize  int64
	TargetSizeKB  int64
	ConvertToWebP bool
	Encoded       *encodedImageResult
	ExpiresAt     time.Time
}

type compressPreviewCache struct {
	mu      sync.Mutex
	entries map[string]*compressPreviewEntry
}

func newCompressPreviewCache() *compressPreviewCache {
	return &compressPreviewCache{
		entries: make(map[string]*compressPreviewEntry),
	}
}

func (c *compressPreviewCache) Put(entry *compressPreviewEntry) string {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	c.evictExpiredLocked(now)
	for len(c.entries) >= previewCacheMaxEntries {
		c.evictOldestLocked()
	}

	token := randomHex(24)
	entry.Token = token
	entry.ExpiresAt = now.Add(previewCacheTTL)
	c.entries[token] = entry
	return token
}

func (c *compressPreviewCache) Get(token string) (*compressPreviewEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[token]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.ExpiresAt) {
		delete(c.entries, token)
		return nil, false
	}
	return entry, true
}

func (c *compressPreviewCache) Take(token string) (*compressPreviewEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[token]
	if !ok {
		return nil, false
	}
	delete(c.entries, token)
	if time.Now().After(entry.ExpiresAt) {
		return nil, false
	}
	return entry, true
}

func (c *compressPreviewCache) evictExpiredLocked(now time.Time) {
	for k, v := range c.entries {
		if now.After(v.ExpiresAt) {
			delete(c.entries, k)
		}
	}
}

func (c *compressPreviewCache) evictOldestLocked() {
	var oldestKey string
	var oldestTime time.Time
	for k, v := range c.entries {
		if oldestKey == "" || v.ExpiresAt.Before(oldestTime) {
			oldestKey = k
			oldestTime = v.ExpiresAt
		}
	}
	if oldestKey != "" {
		delete(c.entries, oldestKey)
	}
}
