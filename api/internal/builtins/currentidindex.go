// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package builtins

import (
	"fmt"

	"sigs.k8s.io/kustomize/api/resmap"
	"sigs.k8s.io/kustomize/api/resource"
	"sigs.k8s.io/kustomize/kyaml/resid"
)

type currentIDIndex map[resid.ResId][]*resource.Resource

func canonicalCurrentID(id resid.ResId) resid.ResId {
	id.Namespace = id.EffectiveNamespace()
	return id
}

func newCurrentIDIndex(m resmap.ResMap) currentIDIndex {
	index := make(currentIDIndex, len(m.Resources()))
	for _, res := range m.Resources() {
		index.add(res.CurId(), res)
	}
	return index
}

func (i currentIDIndex) add(id resid.ResId, res *resource.Resource) {
	id = canonicalCurrentID(id)
	i[id] = append(i[id], res)
}

func (i currentIDIndex) remove(id resid.ResId, res *resource.Resource) {
	id = canonicalCurrentID(id)
	resources := i[id]
	for idx, candidate := range resources {
		if candidate != res {
			continue
		}
		resources = append(resources[:idx], resources[idx+1:]...)
		if len(resources) == 0 {
			delete(i, id)
		} else {
			i[id] = resources
		}
		return
	}
}

func (i currentIDIndex) lookup(id resid.ResId) (*resource.Resource, error) {
	id = canonicalCurrentID(id)
	matches := i[id]
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("no matches for Current %s", id)
	case 1:
		return matches[0], nil
	default:
		return nil, fmt.Errorf("multiple matches for Current %s", id)
	}
}

func (i currentIDIndex) update(res *resource.Resource, oldID resid.ResId) {
	i.remove(oldID, res)
	if !res.IsNilOrEmpty() {
		i.add(res.CurId(), res)
	}
}
