// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package utils

import (
	"sync"

	"sigs.k8s.io/kustomize/kyaml/resid"
	"sigs.k8s.io/kustomize/kyaml/yaml"
)

type prevIDsCacheEntry struct {
	ids []resid.ResId
}

var prevIDsCache sync.Map

// CachedPrevIds returns a cached, read-only view of the resource's previous ids.
func CachedPrevIds(key any, n *yaml.RNode) ([]resid.ResId, error) {
	cache, ok := prevIDsCache.Load(key)
	if ok {
		return cache.(prevIDsCacheEntry).ids, nil
	}
	ids, err := PrevIds(n)
	if err != nil {
		return nil, err
	}
	entry := prevIDsCacheEntry{ids: ids}
	actual, loaded := prevIDsCache.LoadOrStore(key, entry)
	if loaded {
		return actual.(prevIDsCacheEntry).ids, nil
	}
	return entry.ids, nil
}

func ResetCachedPrevIds(key any) {
	prevIDsCache.Delete(key)
}
