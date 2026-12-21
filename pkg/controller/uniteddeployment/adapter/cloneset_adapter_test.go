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

package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	evanjsonpatch "github.com/evanphx/json-patch/v5"
	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	appspub "github.com/openkruise/kruise/apis/apps/pub"
	appsv1alpha1 "github.com/openkruise/kruise/apis/apps/v1alpha1"
	appsv1beta1 "github.com/openkruise/kruise/apis/apps/v1beta1"
	clonesetmutating "github.com/openkruise/kruise/pkg/webhook/cloneset/mutating"
	clonesetvalidating "github.com/openkruise/kruise/pkg/webhook/cloneset/validating"
)

func TestCloneSetAdapterApplySubsetTemplateUpdateStrategy(t *testing.T) {
	maxUnavailableOne := intstr.FromInt32(1)
	maxSurgeOne := intstr.FromInt32(1)
	partition := intstr.FromInt32(2)
	defaultMaxUnavailable := intstr.FromString(appsv1beta1.DefaultCloneSetMaxUnavailable)
	zero := intstr.FromInt32(0)

	cases := []struct {
		name     string
		strategy appsv1beta1.CloneSetUpdateStrategy
		// expected is the updateStrategy of the subset CloneSet after the CloneSet webhooks admitted it.
		expected appsv1beta1.CloneSetUpdateStrategy
	}{
		{
			name:     "OnDelete without rollingUpdate",
			strategy: appsv1beta1.CloneSetUpdateStrategy{Type: appsv1beta1.OnDeleteCloneSetUpdateStrategyType},
			expected: appsv1beta1.CloneSetUpdateStrategy{
				Type: appsv1beta1.OnDeleteCloneSetUpdateStrategyType,
				RollingUpdate: &appsv1beta1.RollingUpdateCloneSetStrategy{
					Partition:      &partition,
					MaxUnavailable: &defaultMaxUnavailable,
				},
			},
		},
		{
			name: "OnDelete with rollingUpdate.maxUnavailable",
			strategy: appsv1beta1.CloneSetUpdateStrategy{
				Type:          appsv1beta1.OnDeleteCloneSetUpdateStrategyType,
				RollingUpdate: &appsv1beta1.RollingUpdateCloneSetStrategy{MaxUnavailable: &maxUnavailableOne},
			},
			expected: appsv1beta1.CloneSetUpdateStrategy{
				Type: appsv1beta1.OnDeleteCloneSetUpdateStrategyType,
				RollingUpdate: &appsv1beta1.RollingUpdateCloneSetStrategy{
					Partition:      &partition,
					MaxUnavailable: &maxUnavailableOne,
				},
			},
		},
		{
			name: "OnDelete with rollingUpdate.maxSurge",
			strategy: appsv1beta1.CloneSetUpdateStrategy{
				Type:          appsv1beta1.OnDeleteCloneSetUpdateStrategyType,
				RollingUpdate: &appsv1beta1.RollingUpdateCloneSetStrategy{MaxSurge: &maxSurgeOne},
			},
			expected: appsv1beta1.CloneSetUpdateStrategy{
				Type: appsv1beta1.OnDeleteCloneSetUpdateStrategyType,
				RollingUpdate: &appsv1beta1.RollingUpdateCloneSetStrategy{
					Partition:      &partition,
					MaxUnavailable: &defaultMaxUnavailable,
					MaxSurge:       &maxSurgeOne,
				},
			},
		},
		{
			name:     "RollingUpdate without rollingUpdate",
			strategy: appsv1beta1.CloneSetUpdateStrategy{Type: appsv1beta1.RollingUpdateCloneSetUpdateStrategyType},
			expected: appsv1beta1.CloneSetUpdateStrategy{
				Type: appsv1beta1.RollingUpdateCloneSetUpdateStrategyType,
				RollingUpdate: &appsv1beta1.RollingUpdateCloneSetStrategy{
					Partition:       &partition,
					MaxUnavailable:  &defaultMaxUnavailable,
					MaxSurge:        &zero,
					PodUpdatePolicy: appsv1beta1.RecreateCloneSetPodUpdateStrategyType,
				},
			},
		},
		{
			name:     "empty type",
			strategy: appsv1beta1.CloneSetUpdateStrategy{},
			expected: appsv1beta1.CloneSetUpdateStrategy{
				Type: appsv1beta1.RollingUpdateCloneSetUpdateStrategyType,
				RollingUpdate: &appsv1beta1.RollingUpdateCloneSetStrategy{
					Partition:       &partition,
					MaxUnavailable:  &defaultMaxUnavailable,
					MaxSurge:        &zero,
					PodUpdatePolicy: appsv1beta1.RecreateCloneSetPodUpdateStrategyType,
				},
			},
		},
		{
			name: "RollingUpdate with InPlaceIfPossible and maxSurge",
			strategy: appsv1beta1.CloneSetUpdateStrategy{
				Type: appsv1beta1.RollingUpdateCloneSetUpdateStrategyType,
				RollingUpdate: &appsv1beta1.RollingUpdateCloneSetStrategy{
					MaxSurge:        &maxSurgeOne,
					PodUpdatePolicy: appsv1beta1.InPlaceIfPossibleCloneSetPodUpdateStrategyType,
				},
			},
			expected: appsv1beta1.CloneSetUpdateStrategy{
				Type: appsv1beta1.RollingUpdateCloneSetUpdateStrategyType,
				RollingUpdate: &appsv1beta1.RollingUpdateCloneSetStrategy{
					Partition:             &partition,
					MaxUnavailable:        &defaultMaxUnavailable,
					MaxSurge:              &maxSurgeOne,
					PodUpdatePolicy:       appsv1beta1.InPlaceIfPossibleCloneSetPodUpdateStrategyType,
					InPlaceUpdateStrategy: &appspub.InPlaceUpdateStrategy{},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeClient, scheme := getClientAndScheme()
			a := &CloneSetAdapter{Client: fakeClient, Scheme: scheme}
			ud := newCloneSetUnitedDeployment(tc.strategy)
			udTemplate := ud.Spec.Template.CloneSetTemplate.DeepCopy()

			set := &appsv1beta1.CloneSet{}
			if err := a.ApplySubsetTemplate(ud, "subset-a", "rev-1", 5, 2, set); err != nil {
				t.Fatalf("ApplySubsetTemplate() error = %v", err)
			}
			created, err := admitCloneSet(t, set, nil)
			if err != nil {
				t.Fatalf("subset CloneSet rejected on create: %v", err)
			}
			if !reflect.DeepEqual(created.Spec.UpdateStrategy, tc.expected) {
				t.Errorf("updateStrategy = %s, want %s", toJSON(t, created.Spec.UpdateStrategy), toJSON(t, tc.expected))
			}
			if got := a.GetSpecPartition(created, nil); !reflect.DeepEqual(got, ptr.To[int32](2)) {
				t.Errorf("GetSpecPartition() = %s, want 2", toJSON(t, got))
			}
			if !reflect.DeepEqual(ud.Spec.Template.CloneSetTemplate, udTemplate) {
				t.Errorf("ApplySubsetTemplate() modified the UnitedDeployment cloneSetTemplate")
			}

			// The controller applies the template again on every subset update: the
			// result must be accepted and must not change the stored spec.
			reapplied := created.DeepCopy()
			if err := a.ApplySubsetTemplate(ud, "subset-a", "rev-1", 5, 2, reapplied); err != nil {
				t.Fatalf("ApplySubsetTemplate() error = %v", err)
			}
			updated, err := admitCloneSet(t, reapplied, created)
			if err != nil {
				t.Fatalf("subset CloneSet rejected on update: %v", err)
			}
			if !equality.Semantic.DeepEqual(updated.Spec, created.Spec) {
				t.Errorf("re-applying the same template changed the subset spec:\nbefore: %s\nafter:  %s",
					toJSON(t, created.Spec), toJSON(t, updated.Spec))
			}
		})
	}
}

// TestCloneSetAdapterUpdateExistingOnDeleteSubset covers OnDelete subsets that exist
// before the controller applies the template again, for example to change replicas.
func TestCloneSetAdapterUpdateExistingOnDeleteSubset(t *testing.T) {
	partitionZero := intstr.FromInt32(0)

	cases := []struct {
		name string
		// existing turns a freshly applied subset into the stored object the controller reads.
		existing func(t *testing.T, set *appsv1beta1.CloneSet)
	}{
		{
			// An OnDelete subset without rollingUpdate, the shape the v1alpha1 to v1beta1
			// conversion returns, because it drops rollingUpdate for OnDelete.
			name: "OnDelete subset without rollingUpdate",
			existing: func(t *testing.T, set *appsv1beta1.CloneSet) {
				stored := &appsv1alpha1.CloneSet{}
				if err := stored.ConvertFrom(set); err != nil {
					t.Fatal(err)
				}
				maxUnavailable := intstr.FromString(appsv1alpha1.DefaultCloneSetMaxUnavailable)
				stored.Spec.UpdateStrategy.Partition = &partitionZero
				stored.Spec.UpdateStrategy.MaxUnavailable = &maxUnavailable
				maxSurge := intstr.FromInt32(0)
				stored.Spec.UpdateStrategy.MaxSurge = &maxSurge
				*set = appsv1beta1.CloneSet{}
				if err := stored.ConvertTo(set); err != nil {
					t.Fatal(err)
				}
				if set.Spec.UpdateStrategy.Type != appsv1beta1.OnDeleteCloneSetUpdateStrategyType || set.Spec.UpdateStrategy.RollingUpdate != nil {
					t.Fatalf("converted updateStrategy = %s, want OnDelete without rollingUpdate", toJSON(t, set.Spec.UpdateStrategy))
				}
			},
		},
		{
			// With zero replicas the CloneSet validation accepts a rollingUpdate
			// that sets only the partition.
			name: "created with zero replicas and only a partition",
			existing: func(t *testing.T, set *appsv1beta1.CloneSet) {
				set.Spec.Replicas = new(int32)
				set.Spec.UpdateStrategy.RollingUpdate = &appsv1beta1.RollingUpdateCloneSetStrategy{Partition: &partitionZero}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeClient, scheme := getClientAndScheme()
			a := &CloneSetAdapter{Client: fakeClient, Scheme: scheme}
			ud := newCloneSetUnitedDeployment(appsv1beta1.CloneSetUpdateStrategy{Type: appsv1beta1.OnDeleteCloneSetUpdateStrategyType})

			set := &appsv1beta1.CloneSet{}
			if err := a.ApplySubsetTemplate(ud, "subset-a", "rev-1", 3, 0, set); err != nil {
				t.Fatalf("ApplySubsetTemplate() error = %v", err)
			}
			tc.existing(t, set)
			existing, err := admitCloneSet(t, set, nil)
			if err != nil {
				t.Fatalf("existing subset CloneSet rejected on create: %v", err)
			}

			// Reading the partition of the existing subset must not panic.
			_ = a.GetSpecPartition(existing, nil)

			workload := existing.DeepCopy()
			if err := a.ApplySubsetTemplate(ud, "subset-a", "rev-2", 5, 1, workload); err != nil {
				t.Fatalf("ApplySubsetTemplate() error = %v", err)
			}
			updated, err := admitCloneSet(t, workload, existing)
			if err != nil {
				t.Fatalf("subset CloneSet rejected on update: %v", err)
			}
			if got := *updated.Spec.Replicas; got != 5 {
				t.Errorf("replicas = %d, want 5", got)
			}
			if got := a.GetSpecPartition(updated, nil); !reflect.DeepEqual(got, ptr.To[int32](1)) {
				t.Errorf("GetSpecPartition() = %s, want 1", toJSON(t, got))
			}
			wantMaxUnavailable := intstr.FromString(appsv1beta1.DefaultCloneSetMaxUnavailable)
			if got := updated.Spec.UpdateStrategy.RollingUpdate.MaxUnavailable; !reflect.DeepEqual(got, &wantMaxUnavailable) {
				t.Errorf("maxUnavailable = %s, want %s", toJSON(t, got), toJSON(t, &wantMaxUnavailable))
			}
		})
	}
}

func newCloneSetUnitedDeployment(strategy appsv1beta1.CloneSetUpdateStrategy) *appsv1beta1.UnitedDeployment {
	labels := map[string]string{"app": "demo"}
	return &appsv1beta1.UnitedDeployment{
		ObjectMeta: metav1.ObjectMeta{Name: "demo", Namespace: "default", UID: "demo-uid"},
		Spec: appsv1beta1.UnitedDeploymentSpec{
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: appsv1beta1.SubsetTemplate{
				CloneSetTemplate: &appsv1beta1.CloneSetTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: labels},
					Spec: appsv1beta1.CloneSetSpec{
						Selector: &metav1.LabelSelector{MatchLabels: labels},
						Template: corev1.PodTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{Labels: labels},
							Spec: corev1.PodSpec{
								Containers: []corev1.Container{{Name: "main", Image: "nginx:alpine"}},
							},
						},
						UpdateStrategy: strategy,
					},
				},
			},
			Topology: appsv1beta1.Topology{
				Subsets: []appsv1beta1.Subset{{Name: "subset-a"}},
			},
		},
	}
}

// admitCloneSet sends a subset CloneSet through the CloneSet mutating and validating
// webhook handlers, the way kube-apiserver does when the UnitedDeployment controller
// creates (old is nil) or updates it. It returns the mutated CloneSet, or an error
// when the validating webhook denies the request.
func admitCloneSet(t *testing.T, obj, old *appsv1beta1.CloneSet) (*appsv1beta1.CloneSet, error) {
	t.Helper()
	if old == nil && obj.Name == "" {
		// kube-apiserver generates the name before it calls the admission webhooks.
		obj = obj.DeepCopy()
		obj.Name = obj.GenerateName + "x7k2p"
	}
	scheme := runtime.NewScheme()
	if err := appsv1beta1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	decoder := admission.NewDecoder(scheme)

	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{
		Operation: admissionv1.Create,
		Resource: metav1.GroupVersionResource{
			Group:    appsv1beta1.GroupVersion.Group,
			Version:  appsv1beta1.GroupVersion.Version,
			Resource: "clonesets",
		},
		Object: runtime.RawExtension{Raw: toJSON(t, obj)},
	}}
	if old != nil {
		req.Operation = admissionv1.Update
		req.OldObject = runtime.RawExtension{Raw: toJSON(t, old)}
	}

	mutating := &clonesetmutating.CloneSetCreateUpdateHandler{Decoder: decoder}
	resp := mutating.Handle(context.TODO(), req)
	if !resp.Allowed {
		t.Fatalf("mutating webhook denied the request: %v", resp.Result)
	}
	if len(resp.Patches) > 0 {
		patch, err := evanjsonpatch.DecodePatch(toJSON(t, resp.Patches))
		if err != nil {
			t.Fatal(err)
		}
		if req.Object.Raw, err = patch.Apply(req.Object.Raw); err != nil {
			t.Fatal(err)
		}
	}

	validating := &clonesetvalidating.CloneSetCreateUpdateHandler{Decoder: decoder}
	if resp = validating.Handle(context.TODO(), req); !resp.Allowed {
		return nil, errors.New(resp.Result.Message)
	}

	admitted := &appsv1beta1.CloneSet{}
	if err := json.Unmarshal(req.Object.Raw, admitted); err != nil {
		t.Fatal(err)
	}
	if old == nil {
		// kube-apiserver sets the resourceVersion when it stores the object.
		admitted.ResourceVersion = "1"
	}
	return admitted, nil
}

func toJSON(t *testing.T, v interface{}) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
