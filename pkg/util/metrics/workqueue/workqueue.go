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

// Package workqueue serves the workqueue metrics on the controller-runtime metrics endpoint.
//
// k8s.io/component-base/metrics/prometheus/workqueue is imported indirectly and its init()
// claims the client-go workqueue metrics provider before controller-runtime can, so the
// workqueue_* metrics end up in the component-base legacy registry instead.
package workqueue

import (
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"k8s.io/component-base/metrics/legacyregistry"
	ctrlmetrics "sigs.k8s.io/controller-runtime/pkg/metrics"
)

const metricPrefix = "workqueue_"

type registry struct {
	ctrlmetrics.RegistererGatherer
	legacy prometheus.Gatherer
}

// Gather returns the wrapped registry's metrics plus the legacy workqueue metrics.
// A metric that the wrapped registry already serves is not taken from the legacy registry,
// because a duplicate would fail the whole scrape.
func (r *registry) Gather() ([]*dto.MetricFamily, error) {
	families, err := r.RegistererGatherer.Gather()
	served := make(map[string]bool, len(families))
	for _, family := range families {
		served[family.GetName()] = true
	}
	return prometheus.Gatherers{
		prometheus.GathererFunc(func() ([]*dto.MetricFamily, error) { return families, err }),
		prometheus.GathererFunc(func() ([]*dto.MetricFamily, error) { return r.gatherWorkqueue(served) }),
	}.Gather()
}

func (r *registry) gatherWorkqueue(served map[string]bool) ([]*dto.MetricFamily, error) {
	families, err := r.legacy.Gather()
	var result []*dto.MetricFamily
	for _, family := range families {
		if strings.HasPrefix(family.GetName(), metricPrefix) && !served[family.GetName()] {
			result = append(result, family)
		}
	}
	return result, err
}

// Install adds the workqueue metrics to the controller-runtime registry.
// It must be called before the metrics server starts. Calling it again has no effect.
func Install() {
	if _, ok := ctrlmetrics.Registry.(*registry); ok {
		return
	}
	ctrlmetrics.Registry = &registry{
		RegistererGatherer: ctrlmetrics.Registry,
		legacy:             legacyregistry.DefaultGatherer,
	}
}
