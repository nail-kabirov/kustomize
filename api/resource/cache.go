// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package resource

import (
	"sync"

	"sigs.k8s.io/kustomize/api/internal/utils"
	"sigs.k8s.io/kustomize/kyaml/resid"
	yamlv3 "sigs.k8s.io/yaml/goyaml.v3"
)

type resourceIdentityCache struct {
	currentID       resid.ResId
	hasCurrentID    bool
	mutationVersion uint64
}

var resourceIdentityCaches sync.Map

func copyResIDs(ids []resid.ResId) []resid.ResId {
	if ids == nil {
		return nil
	}
	result := make([]resid.ResId, len(ids))
	copy(result, ids)
	return result
}

func (r *Resource) identityCache() resourceIdentityCache {
	cache, ok := resourceIdentityCaches.Load(r)
	if !ok {
		return resourceIdentityCache{}
	}
	return cache.(resourceIdentityCache)
}

func (r *Resource) setIdentityCache(cache resourceIdentityCache) {
	if !cache.hasCurrentID && cache.mutationVersion == 0 {
		resourceIdentityCaches.Delete(r)
		return
	}
	resourceIdentityCaches.Store(r, cache)
}

func (r *Resource) resetIdentityCaches() {
	cache := r.identityCache()
	cache.currentID = resid.ResId{}
	cache.hasCurrentID = false
	cache.mutationVersion++
	r.setIdentityCache(cache)
	utils.ResetCachedPrevIds(r)
}

func (r *Resource) resetCurrentIDCache() {
	cache := r.identityCache()
	cache.currentID = resid.ResId{}
	cache.hasCurrentID = false
	cache.mutationVersion++
	r.setIdentityCache(cache)
}

func (r *Resource) resetPreviousIDCache() {
	cache := r.identityCache()
	cache.mutationVersion++
	r.setIdentityCache(cache)
	utils.ResetCachedPrevIds(r)
}

// IdentityMutationVersion increments whenever identity-relevant resource fields mutate.
func (r *Resource) IdentityMutationVersion() uint64 {
	return r.identityCache().mutationVersion
}

func (r *Resource) SetKind(kind string) {
	r.resetCurrentIDCache()
	r.RNode.SetKind(kind)
}

func (r *Resource) SetApiVersion(apiVersion string) {
	r.resetIdentityCaches()
	r.RNode.SetApiVersion(apiVersion)
}

func (r *Resource) SetName(name string) error {
	r.resetCurrentIDCache()
	return r.RNode.SetName(name)
}

func (r *Resource) SetNamespace(namespace string) error {
	r.resetCurrentIDCache()
	return r.RNode.SetNamespace(namespace)
}

func (r *Resource) SetAnnotations(annotations map[string]string) error {
	r.resetPreviousIDCache()
	return r.RNode.SetAnnotations(annotations)
}

func (r *Resource) SetYNode(node *yamlv3.Node) {
	r.resetIdentityCaches()
	r.RNode.SetYNode(node)
}
