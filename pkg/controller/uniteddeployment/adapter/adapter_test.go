/*
Copyright 2024 The Kruise Authors.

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
	"reflect"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/openkruise/kruise/apis/apps/v1beta1"
	appsv1beta1 "github.com/openkruise/kruise/apis/apps/v1beta1"
)

func TestPostUpdate(t *testing.T) {
	fakeClient, scheme := getClientAndScheme()
	testCases := []struct {
		name         string
		adapter      Adapter
		subsetGetter func() client.Object
	}{
		{
			name: "AdvancedStatefulSet",
			adapter: &AdvancedStatefulSetAdapter{
				Client: fakeClient,
				Scheme: scheme,
			},
			subsetGetter: func() client.Object {
				return nil
			},
		},
		{
			name: "CloneSet",
			adapter: &CloneSetAdapter{
				Client: fakeClient,
				Scheme: scheme,
			},
			subsetGetter: func() client.Object {
				return nil
			},
		},
		{
			name: "Deployment",
			adapter: &DeploymentAdapter{
				Client: fakeClient,
				Scheme: scheme,
			},
			subsetGetter: func() client.Object {
				return nil
			},
		},
		{
			name: "StatefulSet",
			adapter: &StatefulSetAdapter{
				Client: fakeClient,
				Scheme: scheme,
			},
			subsetGetter: func() client.Object {
				return &appsv1.StatefulSet{
					Spec: appsv1.StatefulSetSpec{
						UpdateStrategy: appsv1.StatefulSetUpdateStrategy{
							Type: appsv1.OnDeleteStatefulSetStrategyType,
						},
					},
				}
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.adapter.PostUpdate(nil, testCase.subsetGetter(), "", 0); err != nil {
				t.Errorf("PostUpdate() error = %v", err)
			}
		})
	}
}

func TestApplySubsetTemplate(t *testing.T) {
	var scheme = runtime.NewScheme()
	var fakeClient = fake.NewClientBuilder().WithScheme(scheme).Build()
	_ = appsv1beta1.AddToScheme(scheme)
	_ = appsv1beta1.AddToScheme(scheme)
	_ = appsv1.AddToScheme(scheme)

	testCases := []struct {
		name    string
		adapter Adapter
	}{
		{
			name: "AdvancedStatefulSet",
			adapter: &AdvancedStatefulSetAdapter{
				Client: fakeClient,
				Scheme: scheme,
			},
		},
		{
			name: "CloneSet",
			adapter: &CloneSetAdapter{
				Client: fakeClient,
				Scheme: scheme,
			},
		},
		{
			name: "Deployment",
			adapter: &DeploymentAdapter{
				Client: fakeClient,
				Scheme: scheme,
			},
		},
		{
			name: "StatefulSet",
			adapter: &StatefulSetAdapter{
				Client: fakeClient,
				Scheme: scheme,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			subset := testCase.adapter.NewResourceObject()
			ud := newUnitedDeploymentWithAdapter(testCase.adapter)
			revision := "abcd"
			subsetName := "subset-a"
			if err := testCase.adapter.ApplySubsetTemplate(ud, subsetName, revision, 2, 4, subset); err != nil {
				t.Fatalf("ApplySubsetTemplate() error = %v", err)
			}
			if subset.GetNamespace() != ud.Namespace {
				t.Errorf("compare namespace failed: ud %+v, subset %+v", subset.GetNamespace(), ud.Namespace)
			}
			compareMap(subset.GetLabels(), map[string]string{
				"custom-label-1":                           "custom-value-1",
				"selector-key":                             "selector-value",
				appsv1beta1.SubSetNameLabelKey:             subsetName,
				appsv1beta1.ControllerRevisionHashLabelKey: revision,
			}, t)
			compareMap(subset.GetAnnotations(), map[string]string{
				"annotation-key":                     "annotation-value",
				appsv1beta1.AnnotationSubsetPatchKey: `{"metadata":{"annotations":{"patched-key":"patched-value"}}}`,
			}, t)
			compareMap(getPodAnnotationsFromSubset(subset), map[string]string{"patched-key": "patched-value"}, t)

			t.Run("matchExpressions only", func(t *testing.T) {
				ud.Spec.Selector = &metav1.LabelSelector{
					MatchExpressions: []metav1.LabelSelectorRequirement{{
						Key: "app", Operator: metav1.LabelSelectorOpIn, Values: []string{"demo"},
					}},
				}
				ud.Spec.Topology.Subsets[0].Patch.Raw = []byte(`{"metadata":{"labels":{"app":"demo"}}}`)
				subset := testCase.adapter.NewResourceObject()
				if err := testCase.adapter.ApplySubsetTemplate(ud, subsetName, revision, 2, 4, subset); err != nil {
					t.Fatal(err)
				}
				var selector *metav1.LabelSelector
				switch set := subset.(type) {
				case *appsv1beta1.StatefulSet:
					selector = set.Spec.Selector
				case *appsv1beta1.CloneSet:
					selector = set.Spec.Selector
				case *appsv1.Deployment:
					selector = set.Spec.Selector
				case *appsv1.StatefulSet:
					selector = set.Spec.Selector
				}
				want := ud.Spec.Selector.DeepCopy()
				want.MatchLabels = map[string]string{appsv1beta1.SubSetNameLabelKey: subsetName}
				if !reflect.DeepEqual(selector, want) {
					t.Errorf("selector = %#v, want %#v", selector, want)
				}
				if ud.Spec.Selector.MatchLabels != nil {
					t.Error("UnitedDeployment selector was modified")
				}
			})
		})
	}
}

func TestGetSubsetPodsIgnoresOtherNamespaces(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = appsv1beta1.AddToScheme(scheme)
	_ = appsv1.AddToScheme(scheme)
	_ = corev1.AddToScheme(scheme)

	selectorLabels := map[string]string{"app": "demo"}
	selector := &metav1.LabelSelector{MatchLabels: selectorLabels}
	objectMeta := func(name, namespace, uid string) metav1.ObjectMeta {
		return metav1.ObjectMeta{Name: name, Namespace: namespace, UID: types.UID(uid), Labels: selectorLabels}
	}

	sts := &appsv1.StatefulSet{ObjectMeta: objectMeta("sts", "tenant-a", "sts-uid"), Spec: appsv1.StatefulSetSpec{Selector: selector}}
	asts := &v1beta1.StatefulSet{ObjectMeta: objectMeta("asts", "tenant-a", "asts-uid"), Spec: v1beta1.StatefulSetSpec{Selector: selector}}
	cs := &appsv1beta1.CloneSet{ObjectMeta: objectMeta("cs", "tenant-a", "cs-uid"), Spec: appsv1beta1.CloneSetSpec{Selector: selector}}
	deploy := &appsv1.Deployment{ObjectMeta: objectMeta("deploy", "tenant-a", "deploy-uid"), Spec: appsv1.DeploymentSpec{Selector: selector}}
	rs := &appsv1.ReplicaSet{ObjectMeta: objectMeta("deploy-rs", "tenant-a", "rs-uid"), Spec: appsv1.ReplicaSetSpec{Selector: selector}}
	rs.OwnerReferences = []metav1.OwnerReference{*metav1.NewControllerRef(deploy, appsv1.SchemeGroupVersion.WithKind("Deployment"))}

	// Orphans in another namespace that carry the same labels.
	foreignRS := &appsv1.ReplicaSet{ObjectMeta: objectMeta("other-rs", "tenant-b", ""), Spec: appsv1.ReplicaSetSpec{Selector: selector}}
	foreignPod := &corev1.Pod{ObjectMeta: objectMeta("other-pod", "tenant-b", "")}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(sts, asts, cs, deploy, rs, foreignRS, foreignPod).Build()

	testCases := []struct {
		name    string
		adapter Adapter
		subset  metav1.Object
	}{
		{name: "StatefulSet", adapter: &StatefulSetAdapter{Client: fakeClient, Scheme: scheme}, subset: sts},
		{name: "AdvancedStatefulSet", adapter: &AdvancedStatefulSetAdapter{Client: fakeClient, Scheme: scheme}, subset: asts},
		{name: "CloneSet", adapter: &CloneSetAdapter{Client: fakeClient, Scheme: scheme}, subset: cs},
		{name: "Deployment", adapter: &DeploymentAdapter{Client: fakeClient, Scheme: scheme}, subset: deploy},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			pods, err := tc.adapter.GetSubsetPods(tc.subset)
			if err != nil {
				t.Fatalf("GetSubsetPods() unexpected error: %v", err)
			}
			if len(pods) != 0 {
				t.Fatalf("GetSubsetPods() returned pods from another namespace: %+v", pods)
			}
		})
	}

	for _, obj := range []client.Object{foreignRS, foreignPod} {
		got := obj.DeepCopyObject().(client.Object)
		if err := fakeClient.Get(context.TODO(), client.ObjectKeyFromObject(obj), got); err != nil {
			t.Fatalf("failed to get %s: %v", client.ObjectKeyFromObject(obj), err)
		}
		if refs := got.GetOwnerReferences(); len(refs) != 0 {
			t.Fatalf("%s in another namespace was adopted: %+v", client.ObjectKeyFromObject(obj), refs)
		}
	}
}

func compareMap(actual, expect map[string]string, t *testing.T) {
	for k := range expect {
		ev := expect[k]
		av, ok := actual[k]
		if !ok {
			t.Errorf("missing key %s", k)
		}
		if ev != av {
			t.Errorf("diff in map key %s: expect %s, actual %s", k, ev, av)
		}
	}
}

func getClientAndScheme() (fakeClient client.Client, scheme *runtime.Scheme) {
	scheme = runtime.NewScheme()
	fakeClient = fake.NewClientBuilder().WithScheme(scheme).Build()
	_ = appsv1beta1.AddToScheme(scheme)
	_ = appsv1beta1.AddToScheme(scheme)
	_ = appsv1.AddToScheme(scheme)
	return
}

func getPodAnnotationsFromSubset(object client.Object) map[string]string {
	switch object.(type) {
	case *v1beta1.StatefulSet:
		return object.(*v1beta1.StatefulSet).Spec.Template.Annotations
	case *appsv1beta1.CloneSet:
		return object.(*appsv1beta1.CloneSet).Spec.Template.Annotations
	case *appsv1.Deployment:
		return object.(*appsv1.Deployment).Spec.Template.Annotations
	case *appsv1.StatefulSet:
		return object.(*appsv1.StatefulSet).Spec.Template.Annotations
	}
	return nil
}

func newUnitedDeploymentWithAdapter(adapter Adapter) *appsv1beta1.UnitedDeployment {
	ud := &appsv1beta1.UnitedDeployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: "test",
		},
		Spec: appsv1beta1.UnitedDeploymentSpec{
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{
				"selector-key": "selector-value",
			}},
			Topology: appsv1beta1.Topology{
				Subsets: []appsv1beta1.Subset{
					{
						Name: "subset-a",
						Patch: runtime.RawExtension{
							Raw: []byte(`{"metadata":{"annotations":{"patched-key":"patched-value"}}}`),
						},
					},
				},
			},
		},
	}
	object := adapter.NewResourceObject()
	switch object.(type) {
	case *v1beta1.StatefulSet:
		ud.Spec.Template.AdvancedStatefulSetTemplate = &appsv1beta1.AdvancedStatefulSetTemplateSpec{}
		ud.Spec.Template.AdvancedStatefulSetTemplate.Labels = map[string]string{"custom-label-1": "custom-value-1"}
		ud.Spec.Template.AdvancedStatefulSetTemplate.Annotations = map[string]string{"annotation-key": "annotation-value"}
	case *appsv1beta1.CloneSet:
		ud.Spec.Template.CloneSetTemplate = &appsv1beta1.CloneSetTemplateSpec{}
		ud.Spec.Template.CloneSetTemplate.Labels = map[string]string{"custom-label-1": "custom-value-1"}
		ud.Spec.Template.CloneSetTemplate.Annotations = map[string]string{"annotation-key": "annotation-value"}
	case *appsv1.Deployment:
		ud.Spec.Template.DeploymentTemplate = &appsv1beta1.DeploymentTemplateSpec{}
		ud.Spec.Template.DeploymentTemplate.Labels = map[string]string{"custom-label-1": "custom-value-1"}
		ud.Spec.Template.DeploymentTemplate.Annotations = map[string]string{"annotation-key": "annotation-value"}
	case *appsv1.StatefulSet:
		ud.Spec.Template.StatefulSetTemplate = &appsv1beta1.StatefulSetTemplateSpec{}
		ud.Spec.Template.StatefulSetTemplate.Labels = map[string]string{"custom-label-1": "custom-value-1"}
		ud.Spec.Template.StatefulSetTemplate.Annotations = map[string]string{"annotation-key": "annotation-value"}
	}
	return ud
}
