// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package meegle

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/larksuite/meegle-cli/internal/products/meegle/types"
)

const DefaultTTL = 24 * time.Hour

type cacheData struct {
	Timestamp int64                  `json:"timestamp"`
	Tools     []types.ToolDefinition `json:"tools"`
}

type ToolCache struct {
	storage   *jsonFileCache[cacheData]
	routesDir string
}

// CacheResult holds the retrieved tools and whether the cache is stale.
type CacheResult struct {
	Tools []types.ToolDefinition
	Stale bool
}

func NewToolCache(cacheDir string, profile string, ttl time.Duration) *ToolCache {
	cache := newToolCache(cacheDir, profile, ttl)
	cache.routesDir = toolRoutesDir(cacheDir, profile)
	return cache
}

func newToolCache(cacheDir string, profile string, ttl time.Duration) *ToolCache {
	return &ToolCache{storage: newJSONFileCache(cacheDir, "tools", profile, ttl, func(data cacheData) int64 {
		return data.Timestamp
	})}
}

func toolRoutesDir(cacheDir, profile string) string {
	if profile == "" {
		profile = "default"
	}
	return filepath.Join(cacheDir, "tool-routes", fmt.Sprintf("%x", sha256.Sum256([]byte(profile))))
}

func newRoutedToolCache(cacheDir, profile, routeKey string, ttl time.Duration) *ToolCache {
	if routeKey == "" {
		return NewToolCache(cacheDir, profile, ttl)
	}
	return newToolCache(toolRoutesDir(cacheDir, profile), routeKey, ttl)
}

func (c *ToolCache) Get() (*CacheResult, error) {
	cached, err := c.storage.Get()
	if err != nil {
		return nil, err
	}
	if cached == nil {
		return nil, nil
	}
	return &CacheResult{Tools: cached.Value.Tools, Stale: cached.Stale}, nil
}

func (c *ToolCache) Set(tools []types.ToolDefinition) error {
	return c.storage.Set(cacheData{Timestamp: time.Now().UnixMilli(), Tools: tools})
}

// Clear removes the cache and, for profile-level callers such as auth login,
// its routed variants. Missing caches are ignored.
func (c *ToolCache) Clear() error {
	if c.routesDir != "" {
		if err := os.RemoveAll(c.routesDir); err != nil {
			return err
		}
	}
	return c.storage.Clear()
}
