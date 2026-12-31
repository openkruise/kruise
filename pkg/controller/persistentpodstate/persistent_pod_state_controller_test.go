/*
Copyright 2022 The Kruise Authors.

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

package persistentpodstate

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/kubernetes/pkg/apis/apps"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	appsv1alpha1 "github.com/openkruise/kruise/apis/apps/v1alpha1"
	appsv1beta1 "github.com/openkruise/kruise/apis/apps/v1beta1"
	"github.com/openkruise/kruise/pkg/util"
	"github.com/openkruise/kruise/pkg/util/controllerfinder"
	"github.com/openkruise/kruise/pkg/util/fieldindex"
)

var (
	scheme *runtime.Scheme

	kruiseStsDemo = appsv1beta1.StatefulSet{
		TypeMeta: metav1.TypeMeta{
			APIVersion: KruiseKindSts.GroupVersion().String(),
			Kind:       KruiseKindSts.Kind,
		},
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "ns-test",
			Name:      "test-sts",
			UID:       "012d18d5-5eb9-449d-b670-3da8fec8852f",
		},
		Spec: appsv1beta1.StatefulSetSpec{
			Replicas: ptr.To[int32](10),
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{},
				},
			},
		},
	}

	podDemo = corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "ns-test",
			OwnerReferences: []metav1.OwnerReference{
				{
					Controller: ptr.To(true),
				},
			},
			Annotations: map[string]string{
				"test-annotations": "test-value",
			},
			Labels: map[string]string{
				"test-labels": "test-value",
			},
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "nginx",
					Image: "nginx:1.15.1",
				},
			},
			Affinity: &corev1.Affinity{
				NodeAffinity: &corev1.NodeAffinity{
					RequiredDuringSchedulingIgnoredDuringExecution: &corev1.NodeSelector{
						NodeSelectorTerms: []corev1.NodeSelectorTerm{
							{
								MatchExpressions: []corev1.NodeSelectorRequirement{
									{
										Key:      "node/gpu",
										Operator: corev1.NodeSelectorOpExists,
									},
								},
							},
						},
					},
				},
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			Conditions: []corev1.PodCondition{
				{
					Type:   corev1.PodReady,
					Status: corev1.ConditionTrue,
				},
			},
		},
	}

	nodeDemo = corev1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Labels: map[string]string{
				podStateZoneTopologyLabel: "cn-beijing",
				podStateNodeTopologyLabel: "kube-resource011162007216",
			},
		},
	}

	staticIPDemo = appsv1beta1.PersistentPodState{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-sts",
			Namespace: "ns-test",
		},
		Spec: appsv1beta1.PersistentPodStateSpec{
			TargetReference: appsv1beta1.TargetReference{
				APIVersion: KruiseKindSts.GroupVersion().String(),
				Kind:       KruiseKindSts.Kind,
				Name:       "test-sts",
			},
			RequiredPersistentTopology: &appsv1beta1.NodeTopologyTerm{
				Keys: []string{podStateZoneTopologyLabel},
			},
			PreferredPersistentTopology: []appsv1beta1.PreferredTopologyTerm{
				{
					Weight: 10,
					Preference: appsv1beta1.NodeTopologyTerm{
						Keys: []string{podStateNodeTopologyLabel},
					},
				},
			},
		},
		Status: appsv1beta1.PersistentPodStateStatus{
			PodStates: map[string]appsv1beta1.PodState{},
		},
	}

	podStateZoneTopologyLabel = "topology.kubernetes.io/zone"
	podStateNodeTopologyLabel = "kubernetes.io/hostname"
)

func init() {
	scheme = runtime.NewScheme()
	utilruntime.Must(appsv1alpha1.AddToScheme(scheme))
	utilruntime.Must(corev1.AddToScheme(scheme))
	utilruntime.Must(appsv1.AddToScheme(scheme))
	utilruntime.Must(appsv1beta1.AddToScheme(scheme))
}

func TestReconcilePersistentPodState(t *testing.T) {
	cases := []struct {
		name                     string
		getSts                   func() (*apps.StatefulSet, *appsv1beta1.StatefulSet)
		getPods                  func() []*corev1.Pod
		getNodes                 func() []*corev1.Node
		getPersistentPodState    func() *appsv1beta1.PersistentPodState
		exceptPersistentPodState func() *appsv1beta1.PersistentPodState
	}{
		{
			name: "kruise statefulset, 10 ready pod, and create staticIP",
			getSts: func() (*apps.StatefulSet, *appsv1beta1.StatefulSet) {
				return nil, kruiseStsDemo.DeepCopy()
			},
			getPods: func() []*corev1.Pod {
				pods := make([]*corev1.Pod, 0)
				for i := 0; i < 10; i++ {
					pod := podDemo.DeepCopy()
					pod.Name = fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					pod.OwnerReferences[0].UID = kruiseStsDemo.UID
					pods = append(pods, pod)
				}
				return pods
			},
			getNodes: func() []*corev1.Node {
				nodes := make([]*corev1.Node, 0)
				for i := 0; i < 10; i++ {
					node := nodeDemo.DeepCopy()
					node.Name = fmt.Sprintf("node-%d", i)
					node.Labels[podStateZoneTopologyLabel] = fmt.Sprintf("cn-beijing-%d", i)
					node.Labels[podStateNodeTopologyLabel] = fmt.Sprintf("kube-resource011162007216-%d", i)
					nodes = append(nodes, node)
				}
				return nodes
			},
			getPersistentPodState: func() *appsv1beta1.PersistentPodState {
				staticIP := staticIPDemo.DeepCopy()
				return staticIP
			},
			exceptPersistentPodState: func() *appsv1beta1.PersistentPodState {
				staticIP := staticIPDemo.DeepCopy()
				for i := 0; i < 10; i++ {
					key := fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					staticIP.Status.PodStates[key] = appsv1beta1.PodState{
						NodeName: fmt.Sprintf("node-%d", i),
						NodeTopologyLabels: map[string]string{
							podStateZoneTopologyLabel: fmt.Sprintf("cn-beijing-%d", i),
							podStateNodeTopologyLabel: fmt.Sprintf("kube-resource011162007216-%d", i),
						},
					}
				}
				return staticIP
			},
		},
		{
			name: "kruise statefulset, scale down replicas 10->8, 1 pod deleted, 1 pod running",
			getSts: func() (*apps.StatefulSet, *appsv1beta1.StatefulSet) {
				kruise := kruiseStsDemo.DeepCopy()
				kruise.Spec.Replicas = ptr.To[int32](8)
				return nil, kruise
			},
			getPods: func() []*corev1.Pod {
				pods := make([]*corev1.Pod, 0)
				for i := 0; i < 10; i++ {
					pod := podDemo.DeepCopy()
					pod.Name = fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					pod.OwnerReferences[0].UID = kruiseStsDemo.UID
					pod.Status = corev1.PodStatus{
						Phase: corev1.PodRunning,
						Conditions: []corev1.PodCondition{
							{
								Type:   corev1.PodReady,
								Status: corev1.ConditionTrue,
							},
						},
					}
					// 0, 3 not ready
					if i == 0 || i == 3 {
						pod.Status.Conditions[0].Status = corev1.ConditionFalse
					}
					// 9 is deleted, but 8 is running
					if i == 9 {
						pod.DeletionTimestamp = &metav1.Time{Time: time.Now()}
						pod.Finalizers = []string{"finalizers.sigs.k8s.io/test"}
					}
					pods = append(pods, pod)
				}
				return pods
			},
			getNodes: func() []*corev1.Node {
				nodes := make([]*corev1.Node, 0)
				for i := 0; i < 10; i++ {
					node := nodeDemo.DeepCopy()
					node.Name = fmt.Sprintf("node-%d", i)
					node.Labels[podStateZoneTopologyLabel] = fmt.Sprintf("cn-beijing-%d", i)
					node.Labels[podStateNodeTopologyLabel] = fmt.Sprintf("kube-resource011162007216-%d", i)
					nodes = append(nodes, node)
				}
				return nodes
			},
			getPersistentPodState: func() *appsv1beta1.PersistentPodState {
				staticIP := staticIPDemo.DeepCopy()
				staticIP.OwnerReferences = []metav1.OwnerReference{
					{
						APIVersion: kruiseStsDemo.APIVersion,
						Kind:       kruiseStsDemo.Kind,
						Name:       kruiseStsDemo.Name,
						UID:        kruiseStsDemo.UID,
					},
				}
				for i := 0; i < 10; i++ {
					key := fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					staticIP.Status.PodStates[key] = appsv1beta1.PodState{
						NodeName: fmt.Sprintf("node-%d", i),
						NodeTopologyLabels: map[string]string{
							podStateZoneTopologyLabel: fmt.Sprintf("cn-beijing-%d", i),
							podStateNodeTopologyLabel: fmt.Sprintf("kube-resource011162007216-%d", i),
						},
					}
				}
				return staticIP
			},
			exceptPersistentPodState: func() *appsv1beta1.PersistentPodState {
				staticIP := staticIPDemo.DeepCopy()
				staticIP.OwnerReferences = []metav1.OwnerReference{
					{
						APIVersion: kruiseStsDemo.APIVersion,
						Kind:       kruiseStsDemo.Kind,
						Name:       kruiseStsDemo.Name,
						UID:        kruiseStsDemo.UID,
					},
				}
				for i := 0; i < 10; i++ {
					if i == 9 {
						continue
					}
					key := fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					staticIP.Status.PodStates[key] = appsv1beta1.PodState{
						NodeName: fmt.Sprintf("node-%d", i),
						NodeTopologyLabels: map[string]string{
							podStateZoneTopologyLabel: fmt.Sprintf("cn-beijing-%d", i),
							podStateNodeTopologyLabel: fmt.Sprintf("kube-resource011162007216-%d", i),
						},
					}
				}
				return staticIP
			},
		},
		{
			name: "kruise reserveOrigin statefulset, scale down replicas 10->8, 1 pod deleted, 1 pod running",
			getSts: func() (*apps.StatefulSet, *appsv1beta1.StatefulSet) {
				kruise := kruiseStsDemo.DeepCopy()
				kruise.Spec.Replicas = ptr.To[int32](8)
				kruise.Spec.ReserveOrdinals = []intstr.IntOrString{
					intstr.FromInt32(0),
					intstr.FromInt32(3),
					intstr.FromInt32(7),
				}
				return nil, kruise
			},
			getPods: func() []*corev1.Pod {
				pods := make([]*corev1.Pod, 0)
				for i := 0; i < 13; i++ {
					//reserved
					if i == 0 || i == 3 || i == 7 {
						continue
					}
					pod := podDemo.DeepCopy()
					pod.Name = fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					pod.OwnerReferences[0].UID = kruiseStsDemo.UID
					pod.Spec.NodeName = fmt.Sprintf("node-%d", i)
					pod.Status = corev1.PodStatus{
						Phase: corev1.PodRunning,
						Conditions: []corev1.PodCondition{
							{
								Type:   corev1.PodReady,
								Status: corev1.ConditionTrue,
							},
						},
					}
					// 12 is deleted, but 11 is running
					if i == 12 {
						pod.DeletionTimestamp = &metav1.Time{Time: time.Now()}
						pod.Finalizers = []string{"finalizers.sigs.k8s.io/test"}
					}
					pods = append(pods, pod)
				}
				return pods
			},
			getNodes: func() []*corev1.Node {
				nodes := make([]*corev1.Node, 0)
				for i := 0; i < 13; i++ {
					//reserved
					if i == 0 || i == 3 || i == 7 {
						continue
					}
					node := nodeDemo.DeepCopy()
					node.Name = fmt.Sprintf("node-%d", i)
					node.Labels[podStateZoneTopologyLabel] = fmt.Sprintf("cn-beijing-%d", i)
					node.Labels[podStateNodeTopologyLabel] = fmt.Sprintf("kube-resource011162007216-%d", i)
					nodes = append(nodes, node)
				}
				return nodes
			},
			getPersistentPodState: func() *appsv1beta1.PersistentPodState {
				staticIP := staticIPDemo.DeepCopy()
				staticIP.OwnerReferences = []metav1.OwnerReference{
					{
						APIVersion: kruiseStsDemo.APIVersion,
						Kind:       kruiseStsDemo.Kind,
						Name:       kruiseStsDemo.Name,
						UID:        kruiseStsDemo.UID,
					},
				}
				for i := 0; i < 13; i++ {
					//reserved
					if i == 0 || i == 3 || i == 7 {
						continue
					}
					key := fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					staticIP.Status.PodStates[key] = appsv1beta1.PodState{
						NodeName: fmt.Sprintf("node-%d", i),
						NodeTopologyLabels: map[string]string{
							podStateZoneTopologyLabel: fmt.Sprintf("cn-beijing-%d", i),
							podStateNodeTopologyLabel: fmt.Sprintf("kube-resource011162007216-%d", i),
						},
					}
				}
				return staticIP
			},
			exceptPersistentPodState: func() *appsv1beta1.PersistentPodState {
				staticIP := staticIPDemo.DeepCopy()
				staticIP.OwnerReferences = []metav1.OwnerReference{
					{
						APIVersion: kruiseStsDemo.APIVersion,
						Kind:       kruiseStsDemo.Kind,
						Name:       kruiseStsDemo.Name,
						UID:        kruiseStsDemo.UID,
					},
				}
				for i := 0; i < 13; i++ {
					//reserved
					if i == 0 || i == 3 || i == 7 {
						continue
					}
					//deleted
					if i == 12 {
						continue
					}
					key := fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					staticIP.Status.PodStates[key] = appsv1beta1.PodState{
						NodeName: fmt.Sprintf("node-%d", i),
						NodeTopologyLabels: map[string]string{
							podStateZoneTopologyLabel: fmt.Sprintf("cn-beijing-%d", i),
							podStateNodeTopologyLabel: fmt.Sprintf("kube-resource011162007216-%d", i),
						},
					}
				}
				return staticIP
			},
		},
		{
			name: "kruise statefulset, 8 running pod, 2 from not ready to ready, and add staticIP in staticIP",
			getSts: func() (*apps.StatefulSet, *appsv1beta1.StatefulSet) {
				return nil, kruiseStsDemo.DeepCopy()
			},
			getPods: func() []*corev1.Pod {
				pods := make([]*corev1.Pod, 0)
				for i := 0; i < 10; i++ {
					pod := podDemo.DeepCopy()
					pod.Name = fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					pod.OwnerReferences[0].UID = kruiseStsDemo.UID
					pod.Status = corev1.PodStatus{
						Phase: corev1.PodRunning,
						Conditions: []corev1.PodCondition{
							{
								Type:   corev1.PodReady,
								Status: corev1.ConditionTrue,
							},
						},
					}
					pods = append(pods, pod)
				}
				return pods
			},
			getNodes: func() []*corev1.Node {
				nodes := make([]*corev1.Node, 0)
				for i := 0; i < 10; i++ {
					node := nodeDemo.DeepCopy()
					node.Name = fmt.Sprintf("node-%d", i)
					node.Labels[podStateZoneTopologyLabel] = fmt.Sprintf("cn-beijing-%d", i)
					node.Labels[podStateNodeTopologyLabel] = fmt.Sprintf("kube-resource011162007216-%d", i)
					nodes = append(nodes, node)
				}
				return nodes
			},
			getPersistentPodState: func() *appsv1beta1.PersistentPodState {
				staticIP := staticIPDemo.DeepCopy()
				for i := 0; i < 10; i++ {
					if i == 5 || i == 6 {
						continue
					}
					key := fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					staticIP.Status.PodStates[key] = appsv1beta1.PodState{
						NodeName: fmt.Sprintf("cn-beijing-%d", i),
						NodeTopologyLabels: map[string]string{
							podStateZoneTopologyLabel: fmt.Sprintf("cn-beijing-%d", i),
							podStateNodeTopologyLabel: fmt.Sprintf("kube-resource011162007216-%d", i),
						},
					}
				}
				return staticIP
			},
			exceptPersistentPodState: func() *appsv1beta1.PersistentPodState {
				staticIP := staticIPDemo.DeepCopy()
				for i := 0; i < 10; i++ {
					key := fmt.Sprintf("%s-%d", kruiseStsDemo.Name, i)
					staticIP.Status.PodStates[key] = appsv1beta1.PodState{
						NodeName: fmt.Sprintf("node-%d", i),
						NodeTopologyLabels: map[string]string{
							podStateZoneTopologyLabel: fmt.Sprintf("cn-beijing-%d", i),
							podStateNodeTopologyLabel: fmt.Sprintf("kube-resource011162007216-%d", i),
						},
					}
				}
				return staticIP
			},
		},
	}

	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			nodes := cs.getNodes()
			pods := cs.getPods()
			for i, pod := range pods {
				pod.Spec.NodeName = nodes[i].Name
			}
			sts, kruiseSts := cs.getSts()
			staticIP := cs.getPersistentPodState()

			request := reconcile.Request{
				NamespacedName: types.NamespacedName{
					Namespace: "ns-test",
					Name:      "test-sts",
				},
			}

			clientBuilder := fake.NewClientBuilder().WithScheme(scheme)
			if staticIP != nil {
				clientBuilder.WithObjects(staticIP)
			}
			if sts != nil {
				clientBuilder.WithObjects(sts)
			} else {
				clientBuilder.WithObjects(kruiseSts)
			}
			for _, node := range nodes {
				clientBuilder.WithObjects(node)
			}
			for _, pod := range pods {
				clientBuilder.WithObjects(pod)
			}
			clientBuilder.WithStatusSubresource(&appsv1beta1.PersistentPodState{})
			fakeClient := clientBuilder.WithIndex(&corev1.Pod{}, fieldindex.IndexNameForOwnerRefUID, func(obj client.Object) []string {
				var owners []string
				for _, ref := range obj.GetOwnerReferences() {
					owners = append(owners, string(ref.UID))
				}
				return owners
			}).Build()
			reconciler := ReconcilePersistentPodState{
				Client: fakeClient,
				finder: &controllerfinder.ControllerFinder{Client: fakeClient},
			}
			if _, err := reconciler.Reconcile(context.TODO(), request); err != nil {
				t.Fatalf("reconcile failed, err: %v", err)
			}

			latestPersistentPodState, err := getLatestPersistentPodState(fakeClient, staticIPDemo.DeepCopy())
			if err != nil {
				t.Fatalf("get latest pod failed, err: %v", err)
			}
			if !reflect.DeepEqual(latestPersistentPodState.Status, cs.exceptPersistentPodState().Status) {
				t.Fatalf("staticIP deepequal failed")
			}
		})
	}
}

func getLatestPersistentPodState(client client.Client, staticIP *appsv1beta1.PersistentPodState) (*appsv1beta1.PersistentPodState, error) {
	newPersistentPodState := &appsv1beta1.PersistentPodState{}
	Key := types.NamespacedName{
		Namespace: staticIP.Namespace,
		Name:      staticIP.Name,
	}
	err := client.Get(context.TODO(), Key, newPersistentPodState)
	return newPersistentPodState, err
}

func TestAutoGeneratePersistentPodState(t *testing.T) {
	nativeStsUID := types.UID("5f0ce1a5-7a43-4b0a-9d3c-1b8c3f5e6a01")
	newNativeSts := func(annotations map[string]string) *appsv1.StatefulSet {
		return &appsv1.StatefulSet{
			ObjectMeta: metav1.ObjectMeta{
				Namespace:   "ns-test",
				Name:        "test-sts",
				UID:         nativeStsUID,
				Annotations: annotations,
			},
			Spec: appsv1.StatefulSetSpec{
				Replicas: ptr.To[int32](0),
			},
		}
	}
	newPps := func(owner *metav1.OwnerReference, targetRef appsv1beta1.TargetReference, keys ...string) *appsv1beta1.PersistentPodState {
		pps := &appsv1beta1.PersistentPodState{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: "ns-test",
				Name:      "test-sts",
			},
			Spec: appsv1beta1.PersistentPodStateSpec{
				TargetReference: targetRef,
				RequiredPersistentTopology: &appsv1beta1.NodeTopologyTerm{
					Keys: keys,
				},
			},
		}
		if owner != nil {
			pps.OwnerReferences = []metav1.OwnerReference{*owner}
		}
		return pps
	}
	kruiseStsOwner := &metav1.OwnerReference{
		APIVersion: KruiseKindSts.GroupVersion().String(),
		Kind:       KruiseKindSts.Kind,
		Name:       kruiseStsDemo.Name,
		UID:        kruiseStsDemo.UID,
		Controller: ptr.To(true),
	}
	kruiseStsRef := appsv1beta1.TargetReference{
		APIVersion: KruiseKindSts.GroupVersion().String(),
		Kind:       KruiseKindSts.Kind,
		Name:       kruiseStsDemo.Name,
	}
	nativeStsOwner := &metav1.OwnerReference{
		APIVersion: KindSts.GroupVersion().String(),
		Kind:       KindSts.Kind,
		Name:       "test-sts",
		UID:        nativeStsUID,
		Controller: ptr.To(true),
	}
	nativeStsRef := appsv1beta1.TargetReference{
		APIVersion: KindSts.GroupVersion().String(),
		Kind:       KindSts.Kind,
		Name:       "test-sts",
	}

	cases := []struct {
		name        string
		getSts      func() *appsv1.StatefulSet
		getPps      func() *appsv1beta1.PersistentPodState
		expectExist bool
		expectKeys  []string
	}{
		{
			name: "auto generate disabled, pps generated by the same-name kruise statefulset, and keep it",
			getSts: func() *appsv1.StatefulSet {
				return newNativeSts(map[string]string{appsv1alpha1.AnnotationAutoGeneratePersistentPodState: "false"})
			},
			getPps: func() *appsv1beta1.PersistentPodState {
				return newPps(kruiseStsOwner, kruiseStsRef, podStateNodeTopologyLabel)
			},
			expectExist: true,
			expectKeys:  []string{podStateNodeTopologyLabel},
		},
		{
			name: "auto generate disabled, pps created manually, and keep it",
			getSts: func() *appsv1.StatefulSet {
				return newNativeSts(map[string]string{appsv1alpha1.AnnotationAutoGeneratePersistentPodState: "false"})
			},
			getPps: func() *appsv1beta1.PersistentPodState {
				return newPps(nil, nativeStsRef, podStateNodeTopologyLabel)
			},
			expectExist: true,
			expectKeys:  []string{podStateNodeTopologyLabel},
		},
		{
			name: "auto generate disabled, pps generated by the statefulset, and delete it",
			getSts: func() *appsv1.StatefulSet {
				return newNativeSts(map[string]string{appsv1alpha1.AnnotationAutoGeneratePersistentPodState: "false"})
			},
			getPps: func() *appsv1beta1.PersistentPodState {
				return newPps(nativeStsOwner, nativeStsRef, podStateNodeTopologyLabel)
			},
			expectExist: false,
		},
		{
			name: "auto generate enabled, pps generated by the same-name kruise statefulset, and keep it unchanged",
			getSts: func() *appsv1.StatefulSet {
				return newNativeSts(map[string]string{
					appsv1alpha1.AnnotationAutoGeneratePersistentPodState: "true",
					appsv1alpha1.AnnotationRequiredPersistentTopology:     podStateZoneTopologyLabel,
				})
			},
			getPps: func() *appsv1beta1.PersistentPodState {
				return newPps(kruiseStsOwner, kruiseStsRef, podStateNodeTopologyLabel)
			},
			expectExist: true,
			expectKeys:  []string{podStateNodeTopologyLabel},
		},
		{
			name: "auto generate enabled, pps generated by the statefulset, and update it",
			getSts: func() *appsv1.StatefulSet {
				return newNativeSts(map[string]string{
					appsv1alpha1.AnnotationAutoGeneratePersistentPodState: "true",
					appsv1alpha1.AnnotationRequiredPersistentTopology:     podStateZoneTopologyLabel,
				})
			},
			getPps: func() *appsv1beta1.PersistentPodState {
				return newPps(nativeStsOwner, nativeStsRef, podStateNodeTopologyLabel)
			},
			expectExist: true,
			expectKeys:  []string{podStateZoneTopologyLabel},
		},
		{
			name: "auto generate enabled, pps not found, and create it",
			getSts: func() *appsv1.StatefulSet {
				return newNativeSts(map[string]string{
					appsv1alpha1.AnnotationAutoGeneratePersistentPodState: "true",
					appsv1alpha1.AnnotationRequiredPersistentTopology:     podStateZoneTopologyLabel,
				})
			},
			getPps: func() *appsv1beta1.PersistentPodState {
				return nil
			},
			expectExist: true,
			expectKeys:  []string{podStateZoneTopologyLabel},
		},
	}

	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			sts := cs.getSts()
			clientBuilder := fake.NewClientBuilder().WithScheme(scheme).WithObjects(sts, kruiseStsDemo.DeepCopy())
			if pps := cs.getPps(); pps != nil {
				clientBuilder.WithObjects(pps)
			}
			fakeClient := clientBuilder.Build()
			reconciler := ReconcilePersistentPodState{
				Client: fakeClient,
				finder: &controllerfinder.ControllerFinder{Client: fakeClient},
			}
			request := reconcile.Request{
				NamespacedName: types.NamespacedName{
					Namespace: sts.Namespace,
					Name:      fmt.Sprintf("%s%s#%s#%s", AutoGeneratePersistentPodStatePrefix, KindSts.GroupVersion().String(), KindSts.Kind, sts.Name),
				},
			}
			if _, err := reconciler.Reconcile(context.TODO(), request); err != nil {
				t.Fatalf("reconcile failed, err: %v", err)
			}

			latest := &appsv1beta1.PersistentPodState{}
			err := fakeClient.Get(context.TODO(), types.NamespacedName{Namespace: sts.Namespace, Name: sts.Name}, latest)
			if !cs.expectExist {
				if !errors.IsNotFound(err) {
					t.Fatalf("expect PersistentPodState deleted, but got err: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("get PersistentPodState failed, err: %v", err)
			}
			if latest.Spec.RequiredPersistentTopology == nil ||
				!reflect.DeepEqual(latest.Spec.RequiredPersistentTopology.Keys, cs.expectKeys) {
				t.Fatalf("expect required topology keys %v, but got %s", cs.expectKeys, util.DumpJSON(latest.Spec))
			}
		})
	}
}

func TestAutoGeneratePersistentPodStateOwnershipRaces(t *testing.T) {
	nativeStsUID := types.UID("5f0ce1a5-7a43-4b0a-9d3c-1b8c3f5e6a01")
	nativeSts := func(annotations map[string]string) *appsv1.StatefulSet {
		return &appsv1.StatefulSet{
			ObjectMeta: metav1.ObjectMeta{
				Namespace:   "ns-test",
				Name:        "test-sts",
				UID:         nativeStsUID,
				Annotations: annotations,
			},
			Spec: appsv1.StatefulSetSpec{
				Replicas: ptr.To[int32](0),
			},
		}
	}
	nativeStsOwner := metav1.OwnerReference{
		APIVersion: KindSts.GroupVersion().String(),
		Kind:       KindSts.Kind,
		Name:       "test-sts",
		UID:        nativeStsUID,
		Controller: ptr.To(true),
	}
	kruiseStsOwner := metav1.OwnerReference{
		APIVersion: KruiseKindSts.GroupVersion().String(),
		Kind:       KruiseKindSts.Kind,
		Name:       kruiseStsDemo.Name,
		UID:        kruiseStsDemo.UID,
		Controller: ptr.To(true),
	}
	nativeStsRef := appsv1beta1.TargetReference{
		APIVersion: KindSts.GroupVersion().String(),
		Kind:       KindSts.Kind,
		Name:       "test-sts",
	}
	kruiseStsRef := appsv1beta1.TargetReference{
		APIVersion: KruiseKindSts.GroupVersion().String(),
		Kind:       KruiseKindSts.Kind,
		Name:       kruiseStsDemo.Name,
	}
	newPps := func(uid types.UID, owner metav1.OwnerReference, targetRef appsv1beta1.TargetReference, keys ...string) *appsv1beta1.PersistentPodState {
		return &appsv1beta1.PersistentPodState{
			ObjectMeta: metav1.ObjectMeta{
				Namespace:       "ns-test",
				Name:            "test-sts",
				UID:             uid,
				OwnerReferences: []metav1.OwnerReference{owner},
			},
			Spec: appsv1beta1.PersistentPodStateSpec{
				TargetReference: targetRef,
				RequiredPersistentTopology: &appsv1beta1.NodeTopologyTerm{
					Keys: keys,
				},
			},
		}
	}
	ppsGR := schema.GroupResource{Group: appsv1beta1.GroupVersion.Group, Resource: "persistentpodstates"}
	req := reconcile.Request{
		NamespacedName: types.NamespacedName{
			Namespace: "ns-test",
			Name:      fmt.Sprintf("%s%s#%s#%s", AutoGeneratePersistentPodStatePrefix, KindSts.GroupVersion().String(), KindSts.Kind, "test-sts"),
		},
	}

	t.Run("update replaced between initial get and retry get", func(t *testing.T) {
		sts := nativeSts(map[string]string{
			appsv1alpha1.AnnotationAutoGeneratePersistentPodState: "true",
			appsv1alpha1.AnnotationRequiredPersistentTopology:     podStateZoneTopologyLabel,
		})
		original := newPps("pps-uid-old", nativeStsOwner, nativeStsRef, podStateNodeTopologyLabel)
		replacement := newPps("pps-uid-new", kruiseStsOwner, kruiseStsRef, podStateNodeTopologyLabel)

		var ppsGetCount int
		var updateCalled bool
		fakeClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(sts, kruiseStsDemo.DeepCopy(), original).
			WithInterceptorFuncs(interceptor.Funcs{
				Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
					if _, ok := obj.(*appsv1beta1.PersistentPodState); ok {
						ppsGetCount++
						if ppsGetCount == 2 {
							if err := c.Delete(ctx, original); err != nil {
								return err
							}
							if err := c.Create(ctx, replacement.DeepCopy()); err != nil {
								return err
							}
						}
					}
					return c.Get(ctx, key, obj, opts...)
				},
				Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
					if _, ok := obj.(*appsv1beta1.PersistentPodState); ok {
						updateCalled = true
					}
					return c.Update(ctx, obj, opts...)
				},
			}).
			Build()

		reconciler := ReconcilePersistentPodState{
			Client: fakeClient,
			finder: &controllerfinder.ControllerFinder{Client: fakeClient},
		}
		if _, err := reconciler.Reconcile(context.TODO(), req); err != nil {
			t.Fatalf("reconcile failed, err: %v", err)
		}
		if updateCalled {
			t.Fatalf("expected Update not to be called after ownership changed")
		}

		latest := &appsv1beta1.PersistentPodState{}
		if err := fakeClient.Get(context.TODO(), types.NamespacedName{Namespace: "ns-test", Name: "test-sts"}, latest); err != nil {
			t.Fatalf("get PersistentPodState failed, err: %v", err)
		}
		if latest.UID != replacement.UID {
			t.Fatalf("expected UID %q, got %q", replacement.UID, latest.UID)
		}
		if !reflect.DeepEqual(latest.OwnerReferences, replacement.OwnerReferences) {
			t.Fatalf("expected ownerReferences %s, got %s", util.DumpJSON(replacement.OwnerReferences), util.DumpJSON(latest.OwnerReferences))
		}
		if !reflect.DeepEqual(latest.Spec, replacement.Spec) {
			t.Fatalf("expected spec %s, got %s", util.DumpJSON(replacement.Spec), util.DumpJSON(latest.Spec))
		}
	})

	t.Run("update replaced after conflict retry", func(t *testing.T) {
		sts := nativeSts(map[string]string{
			appsv1alpha1.AnnotationAutoGeneratePersistentPodState: "true",
			appsv1alpha1.AnnotationRequiredPersistentTopology:     podStateZoneTopologyLabel,
		})
		original := newPps("pps-uid-old", nativeStsOwner, nativeStsRef, podStateNodeTopologyLabel)
		replacement := newPps("pps-uid-new", kruiseStsOwner, kruiseStsRef, podStateNodeTopologyLabel)

		var updateCount int
		fakeClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(sts, kruiseStsDemo.DeepCopy(), original).
			WithInterceptorFuncs(interceptor.Funcs{
				Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
					if _, ok := obj.(*appsv1beta1.PersistentPodState); ok {
						updateCount++
						if updateCount == 1 {
							if err := c.Delete(ctx, original); err != nil {
								return err
							}
							if err := c.Create(ctx, replacement.DeepCopy()); err != nil {
								return err
							}
							return errors.NewConflict(ppsGR, obj.GetName(), fmt.Errorf("object has been modified"))
						}
					}
					return c.Update(ctx, obj, opts...)
				},
			}).
			Build()

		reconciler := ReconcilePersistentPodState{
			Client: fakeClient,
			finder: &controllerfinder.ControllerFinder{Client: fakeClient},
		}
		if _, err := reconciler.Reconcile(context.TODO(), req); err != nil {
			t.Fatalf("reconcile failed, err: %v", err)
		}
		if updateCount != 1 {
			t.Fatalf("expected exactly 1 Update attempt before stopping on ownership change, got %d", updateCount)
		}

		latest := &appsv1beta1.PersistentPodState{}
		if err := fakeClient.Get(context.TODO(), types.NamespacedName{Namespace: "ns-test", Name: "test-sts"}, latest); err != nil {
			t.Fatalf("get PersistentPodState failed, err: %v", err)
		}
		if latest.UID != replacement.UID {
			t.Fatalf("expected UID %q, got %q", replacement.UID, latest.UID)
		}
		if !reflect.DeepEqual(latest.OwnerReferences, replacement.OwnerReferences) {
			t.Fatalf("expected ownerReferences %s, got %s", util.DumpJSON(replacement.OwnerReferences), util.DumpJSON(latest.OwnerReferences))
		}
		if !reflect.DeepEqual(latest.Spec, replacement.Spec) {
			t.Fatalf("expected spec %s, got %s", util.DumpJSON(replacement.Spec), util.DumpJSON(latest.Spec))
		}
	})

	t.Run("delete passes UID precondition and preserves replacement on conflict", func(t *testing.T) {
		sts := nativeSts(map[string]string{
			appsv1alpha1.AnnotationAutoGeneratePersistentPodState: "false",
		})
		original := newPps("pps-uid-old", nativeStsOwner, nativeStsRef, podStateNodeTopologyLabel)
		replacement := newPps("pps-uid-new", kruiseStsOwner, kruiseStsRef, podStateNodeTopologyLabel)

		var gotDeleteUID *types.UID
		fakeClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(sts, kruiseStsDemo.DeepCopy(), original).
			WithInterceptorFuncs(interceptor.Funcs{
				Delete: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
					if _, ok := obj.(*appsv1beta1.PersistentPodState); ok {
						var delOpts client.DeleteOptions
						delOpts.ApplyOptions(opts)
						if delOpts.Preconditions != nil && delOpts.Preconditions.UID != nil {
							uid := *delOpts.Preconditions.UID
							gotDeleteUID = &uid
						}
						// Simulate replacement occurring before the API server processes Delete.
						if err := c.Delete(ctx, original); err != nil {
							return err
						}
						if err := c.Create(ctx, replacement.DeepCopy()); err != nil {
							return err
						}
						// Simulate API-server UID precondition rejection (fake client v0.20.2 does not enforce UID preconditions).
						if gotDeleteUID == nil || *gotDeleteUID != replacement.UID {
							return errors.NewConflict(ppsGR, obj.GetName(), fmt.Errorf("UID precondition mismatch"))
						}
					}
					return c.Delete(ctx, obj, opts...)
				},
			}).
			Build()

		reconciler := ReconcilePersistentPodState{
			Client: fakeClient,
			finder: &controllerfinder.ControllerFinder{Client: fakeClient},
		}
		_, err := reconciler.Reconcile(context.TODO(), req)
		if !errors.IsConflict(err) {
			t.Fatalf("expected conflict error to be returned for retry, got: %v", err)
		}
		if gotDeleteUID == nil || *gotDeleteUID != original.UID {
			t.Fatalf("expected delete UID precondition %q, got %v", original.UID, gotDeleteUID)
		}

		latest := &appsv1beta1.PersistentPodState{}
		if err := fakeClient.Get(context.TODO(), types.NamespacedName{Namespace: "ns-test", Name: "test-sts"}, latest); err != nil {
			t.Fatalf("expected replacement PersistentPodState to survive, got err: %v", err)
		}
		if latest.UID != replacement.UID {
			t.Fatalf("expected UID %q, got %q", replacement.UID, latest.UID)
		}
		if !reflect.DeepEqual(latest.OwnerReferences, replacement.OwnerReferences) {
			t.Fatalf("expected ownerReferences %s, got %s", util.DumpJSON(replacement.OwnerReferences), util.DumpJSON(latest.OwnerReferences))
		}
		if !reflect.DeepEqual(latest.Spec, replacement.Spec) {
			t.Fatalf("expected spec %s, got %s", util.DumpJSON(replacement.Spec), util.DumpJSON(latest.Spec))
		}
	})
}
