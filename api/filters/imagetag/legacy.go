// Copyright 2020 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package imagetag

import (
	"sigs.k8s.io/kustomize/api/internal/image"
	"sigs.k8s.io/kustomize/api/types"
	"sigs.k8s.io/kustomize/kyaml/kio"
	"sigs.k8s.io/kustomize/kyaml/yaml"
	yamlv3 "sigs.k8s.io/yaml/goyaml.v3"
)

// LegacyFilter is an implementation of the kio.Filter interface
// that scans through the provided kyaml data structure and updates
// any values of any image fields that is inside a sequence under
// a field called either containers or initContainers. The field is only
// update if it has a value that matches and image reference and the name
// of the image is a match with the provided ImageTag.
type LegacyFilter struct {
	ImageTag types.Image `json:"imageTag,omitempty" yaml:"imageTag,omitempty"`
}

var _ kio.Filter = LegacyFilter{}

func (lf LegacyFilter) Filter(nodes []*yaml.RNode) ([]*yaml.RNode, error) {
	updater := imageTagUpdater{
		ImageTag: lf.ImageTag,
		matcher:  image.NewMatcher(lf.ImageTag.Name),
	}
	return kio.FilterAll(yaml.FilterFunc(func(node *yaml.RNode) (*yaml.RNode, error) {
		return lf.filter(node, updater)
	})).Filter(nodes)
}

func (lf LegacyFilter) filter(node *yaml.RNode, updater imageTagUpdater) (*yaml.RNode, error) {
	// We do not make any changes if the type of the resource
	// is CustomResourceDefinition.
	if getScalarMapField(node.YNode(), yaml.KindField) == `CustomResourceDefinition` {
		return node, nil
	}

	fff := findFieldsFilter{
		fields: map[string]struct{}{
			"containers":     {},
			"initContainers": {},
		},
		fieldCallback: checkImageTagsFn(updater),
	}
	if err := node.PipeE(fff); err != nil {
		return nil, err
	}
	return node, nil
}

type rawFieldCallback func(node *yamlv3.Node) error

// findFieldsFilter is an implementation of the kio.Filter
// interface. It will walk the data structure and look for fields
// that matches the provided list of field names. For each match,
// the value of the field will be passed in as a parameter to the
// provided fieldCallback.
// TODO: move this to kyaml/filterutils
type findFieldsFilter struct {
	fields map[string]struct{}

	fieldCallback rawFieldCallback
}

func (f findFieldsFilter) Filter(obj *yaml.RNode) (*yaml.RNode, error) {
	return obj, f.walk(obj.YNode())
}

func (f findFieldsFilter) walk(node *yamlv3.Node) error {
	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			key := node.Content[i]
			value := node.Content[i+1]
			if err := f.walk(value); err != nil {
				return err
			}
			if _, ok := f.fields[key.Value]; ok {
				if err := f.fieldCallback(value); err != nil {
					return err
				}
			}
		}
	case yaml.SequenceNode:
		for _, value := range node.Content {
			if err := f.walk(value); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkImageTagsFn(updater imageTagUpdater) rawFieldCallback {
	return func(node *yamlv3.Node) error {
		if node.Kind != yaml.SequenceNode {
			return nil
		}

		for _, element := range node.Content {
			imageNode := getMapValueNode(element, "image")
			if imageNode == nil {
				continue
			}
			if err := updater.SetImageYNode(imageNode); err != nil {
				return err
			}
		}
		return nil
	}
}

func getMapValueNode(node *yamlv3.Node, field string) *yamlv3.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == field {
			return node.Content[i+1]
		}
	}
	return nil
}

func getScalarMapField(node *yamlv3.Node, field string) string {
	valueNode := getMapValueNode(node, field)
	if valueNode == nil || valueNode.Kind != yaml.ScalarNode {
		return ""
	}
	return valueNode.Value
}
