package main

import (
	"container/list"
	"errors"
	"net/http"
	"strings"
	"sync"
)

// cacheConfig controls aggregate and per-object limits across all hostnames.
type cacheConfig struct {
	// MaxBytes is the shared body budget in bytes.
	MaxBytes int `json:"max_bytes"`
	// MaxFileBytes is the largest file eligible for caching.
	MaxFileBytes int `json:"max_file_bytes"`
	// MaxEntries bounds metadata even for zero-byte files.
	MaxEntries int `json:"max_entries"`
}

// cachedFile is immutable after insertion. Readers can finish after eviction.
type cachedFile struct {
	// key includes the hostname, release and object path.
	key string
	// header contains only public representation metadata.
	header http.Header
	// body contains a complete response.
	body []byte
}

// fileCache limits both resident body bytes and the number of small objects.
type fileCache struct {
	// mu protects the index, recency list and byte count, never network I/O.
	mu sync.Mutex
	// index locates entries by the full storage key.
	index map[string]*list.Element
	// recent holds the most recently used file at the front.
	recent list.List
	// bytes counts the allocated body buffers currently in the list.
	bytes int
	// limits are fixed for the lifetime of the guest.
	limits cacheConfig
}

// newFileCache leaves caching disabled when the startup document omits it.
func newFileCache(limits *cacheConfig) (*fileCache, error) {
	if limits == nil {
		return nil, nil
	}
	if limits.MaxBytes <= 0 || limits.MaxFileBytes <= 0 || limits.MaxEntries <= 0 || limits.MaxFileBytes > limits.MaxBytes {
		return nil, errors.New("invalid file cache limits")
	}
	return &fileCache{index: make(map[string]*list.Element), limits: *limits}, nil
}

// get touches a hit before releasing the lock.
func (c *fileCache) get(key string) *cachedFile {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.index[key]
	if e == nil {
		return nil
	}
	c.recent.MoveToFront(e)
	return e.Value.(*cachedFile)
}

// put admits one complete file and evicts the least recently used files first.
func (c *fileCache) put(file *cachedFile) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.index[file.key] != nil || cap(file.body) > c.limits.MaxBytes {
		return
	}
	c.index[file.key] = c.recent.PushFront(file)
	c.bytes += cap(file.body)
	for c.bytes > c.limits.MaxBytes || c.recent.Len() > c.limits.MaxEntries {
		oldest := c.recent.Remove(c.recent.Back()).(*cachedFile)
		delete(c.index, oldest.key)
		c.bytes -= cap(oldest.body)
	}
}

// cacheable keeps unknown lengths, large objects and restricted responses streaming.
func (c *fileCache) cacheable(length *int64, policy string) bool {
	if c == nil || length == nil || *length < 0 || *length > int64(c.limits.MaxFileBytes) {
		return false
	}
	for directive := range strings.SplitSeq(policy, ",") {
		name, _, _ := strings.Cut(directive, "=")
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "no-store", "private":
			return false
		}
	}
	return true
}
