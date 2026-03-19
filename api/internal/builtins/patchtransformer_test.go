// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package builtins

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sigs.k8s.io/kustomize/api/provider"
	"sigs.k8s.io/kustomize/api/resmap"
	"sigs.k8s.io/kustomize/api/resource"
	"sigs.k8s.io/kustomize/kyaml/resid"
)

func makeResourceFactory() *resource.Factory {
	return provider.NewDefaultDepProvider().GetResourceFactory()
}

func makeStrategicMergeBaseResMap(t testing.TB) resmap.ResMap {
	t.Helper()

	rf := makeResourceFactory()
	base, err := rf.FromBytes([]byte(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: original
spec:
  replicas: 1
`))
	require.NoError(t, err)

	rm := resmap.New()
	require.NoError(t, rm.Append(base))
	return rm
}

func makeRenamePatch(t testing.TB) *resource.Resource {
	t.Helper()

	rf := makeResourceFactory()
	patch, err := rf.FromBytes([]byte(`apiVersion: apps/v1
kind: Deployment
metadata:
  annotations:
    internal.config.kubernetes.io/previousKinds: Deployment
    internal.config.kubernetes.io/previousNames: original
    internal.config.kubernetes.io/previousNamespaces: default
  name: renamed
`))
	require.NoError(t, err)
	patch.AllowNameChange()
	return patch
}

func makeLabelPatch(t testing.TB) *resource.Resource {
	t.Helper()

	rf := makeResourceFactory()
	patch, err := rf.FromBytes([]byte(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: renamed
  labels:
    patched: applied
`))
	require.NoError(t, err)
	return patch
}

func assertRenamedDeployment(t *testing.T, rm resmap.ResMap) {
	t.Helper()

	target, err := rm.GetByCurrentId(resid.NewResId(
		resid.Gvk{Group: "apps", Version: "v1", Kind: "Deployment"}, "renamed"))
	require.NoError(t, err)
	assert.Equal(t, "renamed", target.GetName())
	assert.Equal(t, "applied", target.GetLabels()["patched"])
}

func TestPatchStrategicMergeTransformerTransformSequentialLookupAfterRename(t *testing.T) {
	rm := makeStrategicMergeBaseResMap(t)
	plugin := &PatchStrategicMergeTransformerPlugin{
		loadedPatches: []*resource.Resource{makeRenamePatch(t), makeLabelPatch(t)},
	}

	require.NoError(t, plugin.Transform(rm))
	assertRenamedDeployment(t, rm)
}

func TestPatchTransformerTransformStrategicMergeSequentialLookupAfterRename(t *testing.T) {
	rm := makeStrategicMergeBaseResMap(t)
	plugin := &PatchTransformerPlugin{
		smPatches: []*resource.Resource{makeRenamePatch(t), makeLabelPatch(t)},
	}

	require.NoError(t, plugin.transformStrategicMerge(rm))
	assertRenamedDeployment(t, rm)
}

func BenchmarkPatchStrategicMergeTransformerTransform(b *testing.B) {
	rf := makeResourceFactory()
	base := resmap.New()
	patches := make([]*resource.Resource, 0, 200)

	for i := 0; i < 200; i++ {
		res, err := rf.FromBytes([]byte(fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: deploy-%03d
spec:
  replicas: 1
`, i)))
		if err != nil {
			b.Fatal(err)
		}
		if err := base.Append(res); err != nil {
			b.Fatal(err)
		}

		patch, err := rf.FromBytes([]byte(fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: deploy-%03d
  labels:
    bench: patched
`, i)))
		if err != nil {
			b.Fatal(err)
		}
		patches = append(patches, patch)
	}

	plugin := &PatchStrategicMergeTransformerPlugin{loadedPatches: patches}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rm := base.DeepCopy()
		if err := plugin.Transform(rm); err != nil {
			b.Fatal(err)
		}
	}
}
