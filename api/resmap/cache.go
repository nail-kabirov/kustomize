// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package resmap

import (
	"sync"

	"sigs.k8s.io/kustomize/api/internal/utils"
	"sigs.k8s.io/kustomize/api/resource"
	"sigs.k8s.io/kustomize/kyaml/resid"
)

type resWranglerCache struct {
	currentIDIndex         map[resid.ResId][]*resource.Resource
	currentNamespaceIndex  map[string][]*resource.Resource
	originalNamespaceIndex map[string][]*resource.Resource
	resourceIndex          map[*resource.Resource]int
	resourceVersions       map[*resource.Resource]uint64
}

var resWranglerCaches sync.Map

func canonicalCurrentID(id resid.ResId) resid.ResId {
	id.Namespace = id.EffectiveNamespace()
	return id
}

func buildResWranglerCache(resources []*resource.Resource) *resWranglerCache {
	cache := &resWranglerCache{
		currentIDIndex:         make(map[resid.ResId][]*resource.Resource, len(resources)),
		currentNamespaceIndex:  make(map[string][]*resource.Resource),
		originalNamespaceIndex: make(map[string][]*resource.Resource),
		resourceIndex:          make(map[*resource.Resource]int, len(resources)),
		resourceVersions:       make(map[*resource.Resource]uint64, len(resources)),
	}
	for index, res := range resources {
		cache.add(res, index)
	}
	return cache
}

func (c *resWranglerCache) add(res *resource.Resource, index int) {
	c.currentIDIndex[canonicalCurrentID(res.CurId())] = append(c.currentIDIndex[canonicalCurrentID(res.CurId())], res)
	c.currentNamespaceIndex[res.CurId().EffectiveNamespace()] = append(c.currentNamespaceIndex[res.CurId().EffectiveNamespace()], res)
	c.originalNamespaceIndex[originalID(res).EffectiveNamespace()] = append(c.originalNamespaceIndex[originalID(res).EffectiveNamespace()], res)
	c.resourceIndex[res] = index
	c.resourceVersions[res] = res.IdentityMutationVersion()
}

func (c *resWranglerCache) isValid(resources []*resource.Resource) bool {
	if len(resources) != len(c.resourceIndex) {
		return false
	}
	for index, res := range resources {
		if cachedIndex, ok := c.resourceIndex[res]; !ok || cachedIndex != index {
			return false
		}
		if c.resourceVersions[res] != res.IdentityMutationVersion() {
			return false
		}
	}
	return true
}

func (m *resWrangler) cache() *resWranglerCache {
	cache, ok := resWranglerCaches.Load(m)
	if ok {
		cached := cache.(*resWranglerCache)
		if cached.isValid(m.rList) {
			return cached
		}
		resWranglerCaches.Delete(m)
	}
	built := buildResWranglerCache(m.rList)
	actual, _ := resWranglerCaches.LoadOrStore(m, built)
	return actual.(*resWranglerCache)
}

func (m *resWrangler) loadCache() (*resWranglerCache, bool) {
	cache, ok := resWranglerCaches.Load(m)
	if !ok {
		return nil, false
	}
	return cache.(*resWranglerCache), true
}

func (m *resWrangler) invalidateCache() {
	resWranglerCaches.Delete(m)
}

func (m *resWrangler) currentIDMatches(id resid.ResId) []*resource.Resource {
	return m.cache().currentIDIndex[canonicalCurrentID(id)]
}

func cloneResourceSlice(resources []*resource.Resource) []*resource.Resource {
	if resources == nil {
		return nil
	}
	result := make([]*resource.Resource, len(resources))
	copy(result, resources)
	return result
}

func cloneGroupedResources(groups map[string][]*resource.Resource) map[string][]*resource.Resource {
	result := make(map[string][]*resource.Resource, len(groups))
	for namespace, resources := range groups {
		result[namespace] = cloneResourceSlice(resources)
	}
	return result
}

func originalID(res *resource.Resource) resid.ResId {
	prevIDs, err := utils.CachedPrevIds(res, &res.RNode)
	if err != nil {
		panic(err)
	}
	if len(prevIDs) > 0 {
		return prevIDs[0]
	}
	return res.CurId()
}
