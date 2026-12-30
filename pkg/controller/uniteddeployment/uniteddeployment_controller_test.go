/*
Copyright 2019 The Kruise Authors.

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

package uniteddeployment

import (
	"context"
	"testing"
	"time"

	"github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	appsv1beta1 "github.com/openkruise/kruise/apis/apps/v1beta1"
	utilclient "github.com/openkruise/kruise/pkg/util/client"
)

var expectedRequest = reconcile.Request{NamespacedName: types.NamespacedName{Name: "foo", Namespace: "default"}}

func TestReconcile(t *testing.T) {
	g := gomega.NewGomegaWithT(t)

	instance := &appsv1beta1.UnitedDeployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "foo",
			Namespace: "default",
		},
		Spec: appsv1beta1.UnitedDeploymentSpec{
			Replicas: &one,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"name": "foo",
				},
			},
			Template: appsv1beta1.SubsetTemplate{
				StatefulSetTemplate: &appsv1beta1.StatefulSetTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Labels: map[string]string{
							"name": "foo",
						},
					},
					Spec: appsv1.StatefulSetSpec{
						Template: corev1.PodTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Labels: map[string]string{
									"name": "foo",
								},
							},
							Spec: corev1.PodSpec{
								Containers: []corev1.Container{
									{
										Name:  "container-a",
										Image: "nginx:1.0",
									},
								},
							},
						},
					},
				},
			},
			Topology: appsv1beta1.Topology{
				Subsets: []appsv1beta1.Subset{
					{
						Name: "subset-a",
						NodeSelectorTerm: corev1.NodeSelectorTerm{
							MatchExpressions: []corev1.NodeSelectorRequirement{
								{
									Key:      "node-name",
									Operator: corev1.NodeSelectorOpIn,
									Values:   []string{"nodeA"},
								},
							},
						},
					},
				},
			},
			RevisionHistoryLimit: &one,
		},
	}

	// Set up the Manager and Controller.  Wrap the Controller Reconcile function so it writes each request to a
	// channel when it is finished.
	mgr, err := manager.New(cfg, manager.Options{
		Controller: config.Controller{
			SkipNameValidation: &[]bool{true}[0],
		},
	})
	g.Expect(err).NotTo(gomega.HaveOccurred())
	c = utilclient.NewClientFromManager(mgr, "test-uniteddeployment-controller")

	recFn, requests := SetupTestReconcile(newReconciler(mgr))
	g.Expect(add(mgr, recFn)).NotTo(gomega.HaveOccurred())

	ctx, cancel := context.WithCancel(context.Background())
	mgrStopped := StartTestManager(ctx, mgr, g)

	defer func() {
		cancel()
		mgrStopped.Wait()
	}()

	// Create the UnitedDeployment object and expect the Reconcile and Deployment to be created
	err = c.Create(context.TODO(), instance)
	// The instance object may not be a valid object because it might be missing some required fields.
	// Please modify the instance object by adding required fields and then remove the following if statement.
	if apierrors.IsInvalid(err) {
		t.Logf("failed to create object, got an invalid object error: %v", err)
		return
	}
	g.Expect(err).NotTo(gomega.HaveOccurred())
	defer c.Delete(context.TODO(), instance)
	g.Eventually(requests, timeout).Should(gomega.Receive(gomega.Equal(expectedRequest)))
}

func TestDefaultAdaptiveStrategy(t *testing.T) {
	subsetName := "subset-1"
	baseEnvFactory := func() (*corev1.Pod, *Subset, *appsv1beta1.UnitedDeployment) {
		pod := &corev1.Pod{
			Status: corev1.PodStatus{
				Phase: corev1.PodPending,
				Conditions: []corev1.PodCondition{
					{
						Type:   corev1.PodScheduled,
						Status: corev1.ConditionFalse,
						Reason: corev1.PodReasonUnschedulable,
					},
				},
			},
			ObjectMeta: metav1.ObjectMeta{
				CreationTimestamp: metav1.NewTime(time.Now().Add(-15 * time.Second)),
			},
		}
		subset := &Subset{
			ObjectMeta: metav1.ObjectMeta{
				Name: subsetName,
			},
			Status: SubsetStatus{
				ReadyReplicas: 0,
				Replicas:      1,
			},
			Spec: SubsetSpec{
				SubsetPods: []*corev1.Pod{pod},
			},
		}
		return pod, subset, &appsv1beta1.UnitedDeployment{
			Status: appsv1beta1.UnitedDeploymentStatus{
				SubsetStatuses: []appsv1beta1.UnitedDeploymentSubsetStatus{
					{
						Name: subsetName,
						Conditions: []appsv1beta1.UnitedDeploymentSubsetCondition{
							{
								Type:   appsv1beta1.UnitedDeploymentSubsetSchedulable,
								Status: corev1.ConditionTrue,
							},
						},
					},
				},
			},
			Spec: appsv1beta1.UnitedDeploymentSpec{
				Topology: appsv1beta1.Topology{
					ScheduleStrategy: appsv1beta1.UnitedDeploymentScheduleStrategy{
						Type: appsv1beta1.AdaptiveUnitedDeploymentScheduleStrategyType,
					},
				},
			},
		}
	}

	cases := []struct {
		name              string
		envFactory        func() (*Subset, *appsv1beta1.UnitedDeployment)
		expectPendingPods int32
		requeueUpperLimit time.Duration
		requeueLowerLimit time.Duration
		unschedulable     bool
	}{
		{
			name: "Not timeouted yet",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				_, subset, ud := baseEnvFactory()
				return subset, ud
			},
			expectPendingPods: 0,
			requeueUpperLimit: appsv1beta1.DefaultRescheduleCriticalDuration - 15*time.Second + 100*time.Millisecond,
			requeueLowerLimit: appsv1beta1.DefaultRescheduleCriticalDuration - 15*time.Second - 100*time.Millisecond,
			unschedulable:     false,
		},
		{
			name: "Timeouted",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				pod, subset, ud := baseEnvFactory()
				pod.CreationTimestamp = metav1.NewTime(time.Now().Add(-31 * time.Second))
				return subset, ud
			},
			expectPendingPods: 1,
			requeueUpperLimit: appsv1beta1.DefaultUnschedulableStatusLastDuration,
			requeueLowerLimit: appsv1beta1.DefaultUnschedulableStatusLastDuration,
			unschedulable:     true,
		},
		{
			name: "During unschedulable status",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				_, subset, ud := baseEnvFactory()
				ud.Status.SubsetStatuses = []appsv1beta1.UnitedDeploymentSubsetStatus{
					{
						Name: subset.Name,
						Conditions: []appsv1beta1.UnitedDeploymentSubsetCondition{
							{
								Type:               appsv1beta1.UnitedDeploymentSubsetSchedulable,
								Status:             corev1.ConditionFalse,
								LastTransitionTime: metav1.Time{Time: time.Now().Add(-time.Minute)},
							},
						},
					},
				}
				subset.Status.ReadyReplicas = 1
				subset.Status.UnschedulableStatus.PendingPods = 0
				return subset, ud
			},
			expectPendingPods: 0,
			requeueUpperLimit: appsv1beta1.DefaultUnschedulableStatusLastDuration - time.Minute + time.Second,
			requeueLowerLimit: appsv1beta1.DefaultUnschedulableStatusLastDuration - time.Minute - time.Second,
			unschedulable:     true,
		},
		{
			name: "After status reset",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				pod, subset, ud := baseEnvFactory()
				ud.Status.SubsetStatuses = []appsv1beta1.UnitedDeploymentSubsetStatus{
					{
						Name: subset.Name,
						Conditions: []appsv1beta1.UnitedDeploymentSubsetCondition{
							{
								Type:               appsv1beta1.UnitedDeploymentSubsetSchedulable,
								Status:             corev1.ConditionFalse,
								LastTransitionTime: metav1.Time{Time: time.Now().Add(-time.Minute - appsv1beta1.DefaultUnschedulableStatusLastDuration)},
							},
						},
					},
				}
				pod.Status.Conditions = []corev1.PodCondition{
					{
						Type:   corev1.PodScheduled,
						Status: corev1.ConditionTrue,
					},
				}
				return subset, ud
			},
			expectPendingPods: 0,
			requeueUpperLimit: 0,
			requeueLowerLimit: 0,
			unschedulable:     false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			subset, ud := c.envFactory()
			start := time.Now()
			calculateSubsetsStatusForDefaultAdaptiveStrategy(subset.Name, subset, ud)
			cost := time.Now().Sub(start)
			if subset.Status.UnschedulableStatus.PendingPods != c.expectPendingPods {
				t.Logf("case %s failed: expect pending pods %d, but got %d", c.name, c.expectPendingPods, subset.Status.UnschedulableStatus.PendingPods)
				t.Fail()
			}
			requeueAfter := durationStore.Pop(getUnitedDeploymentKey(ud))
			if c.requeueUpperLimit != c.requeueLowerLimit {
				// result is not a const, which means this case will be affected by low execution speed.
				requeueAfter += cost
			} else {
				cost = 0
			}
			t.Logf("got requeueAfter %f not in range [%f, %f] (cost fix %f)",
				requeueAfter.Seconds(), c.requeueLowerLimit.Seconds(), c.requeueUpperLimit.Seconds(), cost.Seconds())
			if requeueAfter > c.requeueUpperLimit || requeueAfter < c.requeueLowerLimit {
				t.Fail()
			}
			if subset.Status.UnschedulableStatus.Unschedulable != c.unschedulable {
				t.Logf("case %s failed: expect unschedulable %v, but got %v", c.name, c.unschedulable, subset.Status.UnschedulableStatus.Unschedulable)
				t.Fail()
			}
		})
	}
}

func TestCalculateSubsetsStatusForReservedAdaptiveStrategy(t *testing.T) {
	now := time.Now()
	subsetName := "subset-1"
	modifyPod := func(pod *corev1.Pod, readyTime time.Time, creationTime time.Time, pending bool, patch string) {
		pod.Status.Conditions = []corev1.PodCondition{}
		if pending {
			pod.Status.Phase = corev1.PodPending
			pod.Status.Conditions = append(pod.Status.Conditions, corev1.PodCondition{
				Type:   corev1.PodScheduled,
				Status: corev1.ConditionFalse,
				Reason: corev1.PodReasonUnschedulable,
			}, corev1.PodCondition{
				Type:               corev1.PodReady,
				Status:             corev1.ConditionFalse,
				LastTransitionTime: metav1.NewTime(readyTime),
			})
		} else {
			pod.Status.Phase = corev1.PodRunning
			pod.Status.Conditions = append(pod.Status.Conditions, corev1.PodCondition{
				Type:   corev1.PodScheduled,
				Status: corev1.ConditionTrue,
			}, corev1.PodCondition{
				Type:               corev1.PodReady,
				Status:             corev1.ConditionTrue,
				LastTransitionTime: metav1.NewTime(readyTime),
			})
		}
		pod.CreationTimestamp = metav1.NewTime(creationTime)
		if patch != "" {
			pod.Labels[appsv1beta1.ReservedPodLabelKey] = patch
		}
	}
	baseEnvFactory := func(subsetUnschedulableStatus corev1.ConditionStatus) (*Subset, *appsv1beta1.UnitedDeployment, *corev1.Pod) {
		pod := &corev1.Pod{}
		pod.Labels = make(map[string]string)
		subset := &Subset{
			ObjectMeta: metav1.ObjectMeta{
				Name: subsetName,
			},
			Spec: SubsetSpec{
				SubsetPods: []*corev1.Pod{pod},
			},
		}
		return subset, &appsv1beta1.UnitedDeployment{
			Status: appsv1beta1.UnitedDeploymentStatus{
				SubsetStatuses: []appsv1beta1.UnitedDeploymentSubsetStatus{
					{
						Name: subsetName,
						Conditions: []appsv1beta1.UnitedDeploymentSubsetCondition{
							{
								Type:   appsv1beta1.UnitedDeploymentSubsetSchedulable,
								Status: subsetUnschedulableStatus,
							},
						},
					},
				},
			},
			Spec: appsv1beta1.UnitedDeploymentSpec{
				Topology: appsv1beta1.Topology{
					ScheduleStrategy: appsv1beta1.UnitedDeploymentScheduleStrategy{
						Type: appsv1beta1.AdaptiveUnitedDeploymentScheduleStrategyType,
						Adaptive: &appsv1beta1.AdaptiveUnitedDeploymentStrategy{
							ReserveUnschedulablePods:  true,
							RescheduleCriticalSeconds: ptr.To[int32](10),
							UnschedulableDuration:     ptr.To[int32](30),
						},
					},
				},
			},
		}, pod
	}

	cases := []struct {
		name               string
		envFactory         func() (*Subset, *appsv1beta1.UnitedDeployment)
		requeueAfter       time.Duration
		expectReservedPods int32
		unschedulable      bool
		podsToPatch        int
	}{
		// RescheduleCriticalSeconds = 10s
		// UnschedulableDuration = 30s
		{
			name: "Pod just created, pending",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				subset, ud, pod := baseEnvFactory(corev1.ConditionTrue)
				// create -> 1s check
				modifyPod(pod, now, now.Add(-1*time.Second), true, "")
				return subset, ud
			},
			expectReservedPods: 0,
			unschedulable:      false,
			requeueAfter:       9 * time.Second,
			podsToPatch:        1, // should patch to add the reserved
		},
		{
			name: "Pod created, running within RescheduleCriticalSeconds",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				subset, ud, pod := baseEnvFactory(corev1.ConditionTrue)
				// create -> 5s ready -> 3s check
				modifyPod(pod, now.Add(-5*time.Second), now.Add(-8*time.Second), false, "false")
				return subset, ud
			},
			expectReservedPods: 0,
			unschedulable:      false,
			requeueAfter:       0,
			podsToPatch:        0,
		},
		{
			name: "Pod created, pending until timeout",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				subset, ud, pod := baseEnvFactory(corev1.ConditionTrue)
				// create -> 13s check
				modifyPod(pod, now.Add(-13*time.Second), now.Add(-13*time.Second), true, "false")
				return subset, ud
			},
			expectReservedPods: 1,
			unschedulable:      true,
			requeueAfter:       30 * time.Second,
			podsToPatch:        1,
		},
		{
			name: "Pod recovered, but not long enough",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				subset, ud, pod := baseEnvFactory(corev1.ConditionTrue)
				// create -> 15s check as reserved -> 10s running, check
				modifyPod(pod, now.Add(-10*time.Second), now.Add(-25*time.Second), false, "true")
				return subset, ud
			},
			expectReservedPods: 1,
			unschedulable:      true,
			requeueAfter:       20 * time.Second,
			podsToPatch:        0,
		},
		{
			name: "Pod recovered, long enough",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				subset, ud, pod := baseEnvFactory(corev1.ConditionTrue)
				// create -> 15s check as reserved -> 35s running
				modifyPod(pod, now.Add(-35*time.Second), now.Add(-50*time.Second), false, "true")
				return subset, ud
			},
			expectReservedPods: 0,
			unschedulable:      false,
			requeueAfter:       0,
			podsToPatch:        1,
		},
		{
			name: "Pod created in a previously unschedulable subset",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				subset, ud, pod := baseEnvFactory(corev1.ConditionFalse)
				// create -> 1s check
				modifyPod(pod, now, now.Add(-1*time.Second), true, "")
				return subset, ud
			},
			expectReservedPods: 1,
			unschedulable:      true,
			requeueAfter:       0,
			podsToPatch:        1,
		},
		{
			name: "reserved pods transiently absent in an unschedulable subset during recreation",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				subset, ud, _ := baseEnvFactory(corev1.ConditionFalse)
				subset.Spec.SubsetPods = nil
				subset.Spec.Replicas = 2
				return subset, ud
			},
			expectReservedPods: 2,
			unschedulable:      true,
			requeueAfter:       0,
			podsToPatch:        0,
		},
		{
			name: "empty subset previously unschedulable but scaled to zero",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				subset, ud, _ := baseEnvFactory(corev1.ConditionFalse)
				subset.Spec.SubsetPods = nil
				subset.Spec.Replicas = 0
				return subset, ud
			},
			expectReservedPods: 0,
			unschedulable:      false,
			requeueAfter:       0,
			podsToPatch:        0,
		},
		{
			name: "empty schedulable subset scaling up stays schedulable",
			envFactory: func() (*Subset, *appsv1beta1.UnitedDeployment) {
				subset, ud, _ := baseEnvFactory(corev1.ConditionTrue)
				subset.Spec.SubsetPods = nil
				subset.Spec.Replicas = 2
				return subset, ud
			},
			expectReservedPods: 0,
			unschedulable:      false,
			requeueAfter:       0,
			podsToPatch:        0,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			subset, ud := c.envFactory()
			podsToPatch := calculateSubsetsStatusForReservedAdaptiveStrategy(subset.Name, subset, ud, now)
			if len(podsToPatch) != c.podsToPatch {
				t.Logf("case %s failed: expect pods to patch %d, but got %d", c.name, c.podsToPatch, len(podsToPatch))
				t.Fail()
			}
			if subset.Status.UnschedulableStatus.ReservedPods != c.expectReservedPods {
				t.Logf("case %s failed: expect reserved pods %d, but got %d", c.name, c.expectReservedPods, subset.Status.UnschedulableStatus.ReservedPods)
				t.Fail()
			}
			status := ud.Status.GetSubsetStatus(subsetName)
			if status == nil {
				t.Logf("case %s failed: SubsetStatus not found", c.name)
				t.Fail()
			}
			condition := status.GetCondition(appsv1beta1.UnitedDeploymentSubsetSchedulable)
			if condition == nil {
				t.Logf("case %s failed: Condition not found", c.name)
				t.Fail()
			}
			if condition.Status != corev1.ConditionTrue && !c.unschedulable {
				t.Logf("case %s failed: expect unschedulable false, but got true", c.name)
				t.Fail()
			}
			if condition.Status != corev1.ConditionFalse && c.unschedulable {
				t.Logf("case %s failed: expect unschedulable true, but got false", c.name)
				t.Fail()
			}
			if after := durationStore.Pop(getUnitedDeploymentKey(ud)); after != c.requeueAfter {
				t.Logf("case %s failed: expect requeueAfter %v, but got %v", c.name, c.requeueAfter, after)
				t.Fail()
			}
		})
	}
}

// TestReservedAdaptiveAllocationDuringRecreation reproduces the race where a ReCreate update
// transiently empties an unschedulable subset of its reserved Pods. The subset must keep its
// reservation so the allocator does not place working replicas there (which would become
// permanently reserved), and the working replicas must stay in the schedulable subset.
func TestReservedAdaptiveAllocationDuringRecreation(t *testing.T) {
	now := time.Now()
	reservedPendingPod := func(name string) *corev1.Pod {
		return &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:   name,
				Labels: map[string]string{appsv1beta1.ReservedPodLabelKey: "true"},
			},
			Status: corev1.PodStatus{Phase: corev1.PodPending},
		}
	}
	runningPod := func(name string) *corev1.Pod {
		return &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: name},
			Status:     corev1.PodStatus{Phase: corev1.PodRunning},
		}
	}

	ud := &appsv1beta1.UnitedDeployment{
		ObjectMeta: metav1.ObjectMeta{Name: "ud", Namespace: "default"},
		Spec: appsv1beta1.UnitedDeploymentSpec{
			Replicas: ptr.To[int32](4),
			Topology: appsv1beta1.Topology{
				Subsets: []appsv1beta1.Subset{{Name: "subset-0"}, {Name: "subset-1"}, {Name: "subset-2"}},
				ScheduleStrategy: appsv1beta1.UnitedDeploymentScheduleStrategy{
					Type: appsv1beta1.AdaptiveUnitedDeploymentScheduleStrategyType,
					Adaptive: &appsv1beta1.AdaptiveUnitedDeploymentStrategy{
						ReserveUnschedulablePods:  true,
						RescheduleCriticalSeconds: ptr.To[int32](20),
						UnschedulableDuration:     ptr.To[int32](1),
					},
				},
			},
		},
		Status: appsv1beta1.UnitedDeploymentStatus{
			SubsetStatuses: []appsv1beta1.UnitedDeploymentSubsetStatus{
				{Name: "subset-0", Conditions: []appsv1beta1.UnitedDeploymentSubsetCondition{
					{Type: appsv1beta1.UnitedDeploymentSubsetSchedulable, Status: corev1.ConditionFalse}}},
				{Name: "subset-1", Conditions: []appsv1beta1.UnitedDeploymentSubsetCondition{
					{Type: appsv1beta1.UnitedDeploymentSubsetSchedulable, Status: corev1.ConditionFalse}}},
				{Name: "subset-2", Conditions: []appsv1beta1.UnitedDeploymentSubsetCondition{
					{Type: appsv1beta1.UnitedDeploymentSubsetSchedulable, Status: corev1.ConditionTrue}}},
			},
		},
	}

	existingSubsets := map[string]*Subset{
		"subset-0": {
			Spec:   SubsetSpec{Replicas: 2, SubsetPods: []*corev1.Pod{reservedPendingPod("s0-0"), reservedPendingPod("s0-1")}},
			Status: SubsetStatus{Replicas: 2},
		},
		// subset-1 was unschedulable with 2 reserved Pods, but a ReCreate update deleted them and
		// the replacements are not created yet: transiently empty while still expecting 2 replicas.
		"subset-1": {
			Spec:   SubsetSpec{Replicas: 2, SubsetPods: nil},
			Status: SubsetStatus{Replicas: 0},
		},
		"subset-2": {
			Spec: SubsetSpec{Replicas: 4, SubsetPods: []*corev1.Pod{
				runningPod("s2-0"), runningPod("s2-1"), runningPod("s2-2"), runningPod("s2-3")}},
			Status: SubsetStatus{Replicas: 4, ReadyReplicas: 4},
		},
	}

	for name, subset := range existingSubsets {
		calculateSubsetsStatusForReservedAdaptiveStrategy(name, subset, ud, now)
	}

	s1 := existingSubsets["subset-1"].Status.UnschedulableStatus
	if !s1.Unschedulable || s1.ReservedPods != 2 {
		t.Fatalf("subset-1 should keep its reservation during recreation, got unschedulable=%v reservedPods=%d", s1.Unschedulable, s1.ReservedPods)
	}
	if cond := ud.Status.GetSubsetStatus("subset-1").GetCondition(appsv1beta1.UnitedDeploymentSubsetSchedulable); cond == nil || cond.Status != corev1.ConditionFalse {
		t.Fatalf("subset-1 should stay unschedulable during recreation, got condition %+v", cond)
	}

	nextReplicas, err := NewReplicaAllocator(ud).Alloc(existingSubsets)
	if err != nil {
		t.Fatalf("unexpected Alloc error: %v", err)
	}
	expect := map[string]int32{"subset-0": 2, "subset-1": 2, "subset-2": 4}
	for name, want := range expect {
		if got := nextReplicas[name]; got != want {
			t.Errorf("subset %s: expect replicas %d, got %d (full result %v)", name, want, got, nextReplicas)
		}
	}
}

func TestPostProcessSubsetStatusForReservedAdaptiveStrategy(t *testing.T) {
	tests := []struct {
		name          string
		replicas      int32
		next          int32
		unschedulable bool
	}{
		{
			name:          "normal",
			replicas:      10,
			next:          10,
			unschedulable: false,
		},
		{
			name:          "scale up",
			replicas:      10,
			next:          15,
			unschedulable: true,
		},
		{
			name:          "scale down",
			replicas:      15,
			next:          10,
			unschedulable: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ud := &appsv1beta1.UnitedDeployment{
				Status: appsv1beta1.UnitedDeploymentStatus{
					SubsetStatuses: []appsv1beta1.UnitedDeploymentSubsetStatus{
						{
							Name: "subset-1",
							Conditions: []appsv1beta1.UnitedDeploymentSubsetCondition{
								{
									Type:   appsv1beta1.UnitedDeploymentSubsetSchedulable,
									Status: corev1.ConditionTrue,
								},
							},
						},
					},
				},
			}
			subset := &Subset{
				Spec: SubsetSpec{
					Replicas: tt.replicas,
				},
				Status: SubsetStatus{
					UnschedulableStatus: SubsetUnschedulableStatus{
						MarkedAsUnschedulable: true,
					},
				},
			}
			postProcessSubsetStatusForReservedAdaptiveStrategy("subset-1", subset, ud, tt.next)
			cond := ud.Status.GetSubsetStatus("subset-1").GetCondition(appsv1beta1.UnitedDeploymentSubsetSchedulable)
			if (cond.Status == corev1.ConditionFalse) != tt.unschedulable {
				t.Errorf("expected unschedulable true, but got false")
			}
		})
	}

}

func TestPatchStagingChangedPods(t *testing.T) {
	basicPod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pod",
			Namespace: "default",
			Labels:    make(map[string]string),
		},
	}
	tests := []struct {
		name          string
		reserved      bool
		expectedLabel string
	}{
		{
			name:          "reserved true",
			reserved:      true,
			expectedLabel: "true",
		},
		{
			name:          "reserved false",
			reserved:      false,
			expectedLabel: "false",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pod := basicPod.DeepCopy()
			cli := fake.NewClientBuilder().WithObjects(pod).Build()
			r := ReconcileUnitedDeployment{
				Client: cli,
			}
			_ = r.patchReservedStatusChangedPods([]podToPatchReservedLabel{
				{pod, tt.reserved},
			})
			_ = cli.Get(context.Background(), client.ObjectKeyFromObject(pod), pod)
			if pod.Labels[appsv1beta1.ReservedPodLabelKey] != tt.expectedLabel {
				t.Errorf("expected reserved %s, but got %s", tt.expectedLabel, pod.Labels[appsv1beta1.ReservedPodLabelKey])
			}
		})
	}
}

func subsetStatusReplicas(statuses []appsv1beta1.UnitedDeploymentSubsetStatus) map[string]int32 {
	replicas := make(map[string]int32, len(statuses))
	for _, status := range statuses {
		if status.Name == "" {
			continue
		}
		replicas[status.Name] = status.Replicas
	}
	return replicas
}
