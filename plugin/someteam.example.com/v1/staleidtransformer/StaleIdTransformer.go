// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"sigs.k8s.io/kustomize/api/resmap"
	"sigs.k8s.io/yaml"
)

type plugin struct {
	Suffix string `json:"suffix,omitempty" yaml:"suffix,omitempty"`
}

var KustomizePlugin plugin

func (p *plugin) Config(_ *resmap.PluginHelpers, c []byte) error {
	if err := yaml.Unmarshal(c, p); err != nil {
		return err
	}
	if p.Suffix == "" {
		p.Suffix = "-renamed"
	}
	return nil
}

func (p *plugin) Transform(m resmap.ResMap) error {
	r := m.GetByIndex(0)
	_, err := m.GetByCurrentId(r.CurId())
	if err != nil {
		return err
	}

	originalName := r.GetName()
	if err := r.SetName(originalName + p.Suffix); err != nil {
		return err
	}

	copy := r.DeepCopy()
	if err := copy.SetName(originalName); err != nil {
		return err
	}

	return m.Append(copy)
}
