/*
Copyright 2026 The Kruise Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package workqueue

import (
	"testing"

	"k8s.io/client-go/util/workqueue"
	_ "k8s.io/component-base/metrics/prometheus/workqueue"
	ctrlmetrics "sigs.k8s.io/controller-runtime/pkg/metrics"
)

func hasMetric(t *testing.T, name string) bool {
	t.Helper()
	families, err := ctrlmetrics.Registry.Gather()
	if err != nil {
		t.Fatalf("failed to gather metrics: %v", err)
	}
	for _, family := range families {
		if family.GetName() == name {
			return true
		}
	}
	return false
}

func TestInstall(t *testing.T) {
	original := ctrlmetrics.Registry
	defer func() { ctrlmetrics.Registry = original }()

	queue := workqueue.NewTypedRateLimitingQueueWithConfig(
		workqueue.DefaultTypedControllerRateLimiter[string](),
		workqueue.TypedRateLimitingQueueConfig[string]{Name: "install-test"},
	)
	defer queue.ShutDown()
	queue.Add("item")

	if hasMetric(t, "workqueue_depth") {
		t.Fatal("expected workqueue_depth to be missing before Install")
	}
	Install()
	for _, name := range []string{"workqueue_depth", "workqueue_adds_total"} {
		if !hasMetric(t, name) {
			t.Errorf("expected %s to be served after Install", name)
		}
	}
}
