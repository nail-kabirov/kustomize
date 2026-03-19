// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"sigs.k8s.io/kustomize/api/resmap"
	"sigs.k8s.io/yaml"
)

type plugin struct {
	TargetAPIVersion string `json:"targetApiVersion,omitempty" yaml:"targetApiVersion,omitempty"`
}

var KustomizePlugin plugin

func (p *plugin) Config(_ *resmap.PluginHelpers, c []byte) error {
	if err := yaml.Unmarshal(c, p); err != nil {
		return err
	}
	if p.TargetAPIVersion == "" {
		p.TargetAPIVersion = "apps/v1"
	}
	return nil
}

func (p *plugin) Transform(m resmap.ResMap) error {
	r := m.GetByIndex(0)

	_ = r.OrgId()

	r.SetApiVersion(p.TargetAPIVersion)

	annotations := r.GetAnnotations()
	annotations["example.com/observed-org-id"] = r.OrgId().String()
	return r.SetAnnotations(annotations)
}
