// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package krusty_test

import (
	"testing"

	kusttest_test "sigs.k8s.io/kustomize/api/testutils/kusttest"
)

func skipGoPluginRegressionWithCoverage(t *testing.T) {
	t.Helper()
	if testing.CoverMode() != "" {
		t.Skip("Go plugins are not compatible with covered test binaries; run via make test-go-plugin-regressions")
	}
}

func TestCustomPluginRenameThenAppendOldId(t *testing.T) {
	skipGoPluginRegressionWithCoverage(t)

	th := kusttest_test.MakeEnhancedHarness(t).
		BuildGoPlugin("someteam.example.com", "v1", "StaleIdTransformer")
	defer th.Reset()

	th.WriteK(".", `
resources:
- cm.yaml
transformers:
- staleid.yaml
`)
	th.WriteF("cm.yaml", `
apiVersion: v1
kind: ConfigMap
metadata:
  name: demo
data:
  key: value
`)
	th.WriteF("staleid.yaml", `
apiVersion: someteam.example.com/v1
kind: StaleIdTransformer
metadata:
  name: repro
suffix: -new
`)

	m := th.Run(".", th.MakeOptionsPluginsEnabled())
	th.AssertActualEqualsExpectedNoIdAnnotations(m, `
apiVersion: v1
data:
  key: value
kind: ConfigMap
metadata:
  name: demo-new
---
apiVersion: v1
data:
  key: value
kind: ConfigMap
metadata:
  name: demo
`)
}

func TestCustomPluginOrgIdReflectsUpdatedApiVersion(t *testing.T) {
	skipGoPluginRegressionWithCoverage(t)

	th := kusttest_test.MakeEnhancedHarness(t).
		BuildGoPlugin("someteam.example.com", "v1", "PrevIdApiVersionTransformer")
	defer th.Reset()

	th.WriteK(".", `
resources:
- deployment.yaml
transformers:
- transformer.yaml
`)
	th.WriteF("deployment.yaml", `
apiVersion: apps/v1beta1
kind: Deployment
metadata:
  name: demo
  namespace: default
  annotations:
    internal.config.kubernetes.io/previousKinds: Deployment
    internal.config.kubernetes.io/previousNames: demo-old
    internal.config.kubernetes.io/previousNamespaces: default
spec:
  selector:
    matchLabels:
      app: demo
  template:
    metadata:
      labels:
        app: demo
    spec:
      containers:
      - name: nginx
        image: nginx
`)
	th.WriteF("transformer.yaml", `
apiVersion: someteam.example.com/v1
kind: PrevIdApiVersionTransformer
metadata:
  name: repro
targetApiVersion: apps/v1
`)

	m := th.Run(".", th.MakeOptionsPluginsEnabled())
	th.AssertActualEqualsExpectedNoIdAnnotations(m, `
apiVersion: apps/v1
kind: Deployment
metadata:
  annotations:
    example.com/observed-org-id: Deployment.v1.apps/demo-old.default
  name: demo
  namespace: default
spec:
  selector:
    matchLabels:
      app: demo
  template:
    metadata:
      labels:
        app: demo
    spec:
      containers:
      - image: nginx
        name: nginx
`)
}
