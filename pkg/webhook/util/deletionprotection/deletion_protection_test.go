/*
Copyright 2025 The Kruise Authors.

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

package deletionprotection

import (
	"strings"
	"testing"

	v1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	policyv1alpha1 "github.com/openkruise/kruise/apis/policy/v1alpha1"
	"github.com/openkruise/kruise/pkg/features"
	utilfeature "github.com/openkruise/kruise/pkg/util/feature"
)

func TestValidateDeletion(t *testing.T) {
	const (
		always    = "forbidden by ResourcesProtectionDeletion for policy.kruise.io/delete-protection=Always"
		cascading = "forbidden by ResourcesProtectionDeletion for policy.kruise.io/delete-protection=Cascading and"
		unknown   = "forbidden by ResourcesProtectionDeletion for unknown value"
	)
	crGVK := schema.GroupVersionKind{Group: "example.com", Version: "v1", Kind: "Foo"}

	kinds := []struct {
		name string
		// alwaysOnly is true for the kinds that do not support Cascading.
		alwaysOnly bool
		validate   func(c client.Client, meta metav1.ObjectMeta, active bool) error
	}{
		{
			name: "workload",
			validate: func(_ client.Client, meta metav1.ObjectMeta, active bool) error {
				if active {
					return ValidateWorkloadDeletion(&meta, ptr.To[int32](3))
				}
				return ValidateWorkloadDeletion(&meta, ptr.To[int32](0))
			},
		},
		{
			name: "namespace",
			validate: func(c client.Client, meta metav1.ObjectMeta, _ bool) error {
				return ValidateNamespaceDeletion(c, &v1.Namespace{ObjectMeta: meta})
			},
		},
		{
			name: "crd",
			validate: func(c client.Client, meta metav1.ObjectMeta, _ bool) error {
				return ValidateCRDDeletion(c, &meta, crGVK)
			},
		},
		{
			name:       "service",
			alwaysOnly: true,
			validate: func(_ client.Client, meta metav1.ObjectMeta, _ bool) error {
				return ValidateServiceDeletion(&v1.Service{ObjectMeta: meta})
			},
		},
		{
			name:       "ingress",
			alwaysOnly: true,
			validate: func(_ client.Client, meta metav1.ObjectMeta, _ bool) error {
				return ValidateIngressDeletion(&networkingv1.Ingress{ObjectMeta: meta})
			},
		},
	}

	cases := []struct {
		name  string
		value *string
		// active means the object has replicas, active pods or CRs
		active      bool
		terminating bool
		gateOff     bool
		// expected part of the error, empty if the deletion is allowed
		expect           string
		expectAlwaysOnly string
	}{
		{name: "no label", active: true},
		{name: "empty value", value: ptr.To(""), active: true},
		{name: "Always", value: ptr.To("Always"), expect: always, expectAlwaysOnly: always},
		{name: "Cascading, active", value: ptr.To("Cascading"), active: true, expect: cascading},
		{name: "Cascading, not active", value: ptr.To("Cascading")},
		{name: "wrong case of Always", value: ptr.To("always"), expect: unknown, expectAlwaysOnly: unknown},
		{name: "wrong case of Cascading", value: ptr.To("cascading"), active: true, expect: unknown, expectAlwaysOnly: unknown},
		{name: "misspelled Cascading", value: ptr.To("Cascade"), active: true, expect: unknown, expectAlwaysOnly: unknown},
		{name: "unknown word", value: ptr.To("false"), expect: unknown, expectAlwaysOnly: unknown},
		{name: "Always, feature gate off", value: ptr.To("Always"), gateOff: true},
		{name: "unknown word, feature gate off", value: ptr.To("always"), gateOff: true},
		{name: "Always, terminating", value: ptr.To("Always"), terminating: true},
		{name: "unknown word, terminating", value: ptr.To("always"), terminating: true},
	}

	for _, cs := range cases {
		for _, kind := range kinds {
			t.Run(kind.name+"/"+cs.name, func(t *testing.T) {
				defer utilfeature.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.ResourcesDeletionProtection, !cs.gateOff)()
				defer utilfeature.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.DeletionProtectionForCRDCascadingGate, true)()

				meta := metav1.ObjectMeta{Name: "test"}
				if cs.value != nil {
					meta.Labels = map[string]string{policyv1alpha1.DeletionProtectionKey: *cs.value}
				}
				if cs.terminating {
					now := metav1.Now()
					meta.DeletionTimestamp = &now
				}

				scheme := runtime.NewScheme()
				if err := v1.AddToScheme(scheme); err != nil {
					t.Fatal(err)
				}
				builder := fake.NewClientBuilder().WithScheme(scheme)
				if cs.active {
					cr := &unstructured.Unstructured{}
					cr.SetGroupVersionKind(crGVK)
					cr.SetNamespace("test")
					cr.SetName("foo")
					pod := &v1.Pod{
						ObjectMeta: metav1.ObjectMeta{Namespace: "test", Name: "pod"},
						Status:     v1.PodStatus{Phase: v1.PodRunning},
					}
					builder.WithObjects(pod, cr)
				}

				expect, supported := cs.expect, "supported values: Always, Cascading;"
				if kind.alwaysOnly {
					expect, supported = cs.expectAlwaysOnly, "supported values: Always;"
				}
				err := kind.validate(builder.Build(), meta, cs.active)
				if expect == "" {
					if err != nil {
						t.Fatalf("expected deletion to be allowed, got %v", err)
					}
					return
				}
				if err == nil {
					t.Fatalf("expected deletion to be refused with %q", expect)
				}
				if !strings.Contains(err.Error(), expect) {
					t.Fatalf("expected error with %q, got %v", expect, err)
				}
				if expect == unknown {
					for _, s := range []string{policyv1alpha1.DeletionProtectionKey, `"` + *cs.value + `"`, supported} {
						if !strings.Contains(err.Error(), s) {
							t.Fatalf("expected error with %q, got %v", s, err)
						}
					}
				}
			})
		}
	}
}
