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

package workloadspread

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	appsv1beta1 "github.com/openkruise/kruise/apis/apps/v1beta1"
	"github.com/openkruise/kruise/pkg/features"
	"github.com/openkruise/kruise/pkg/util/controllerfinder"
	utilfeature "github.com/openkruise/kruise/pkg/util/feature"
	"github.com/openkruise/kruise/pkg/util/fieldindex"
	wsutil "github.com/openkruise/kruise/pkg/util/workloadspread"
)

func newTerminatingPod(deletionTime time.Time) *corev1.Pod {
	pod := podDemo.DeepCopy()
	pod.Name = "terminating"
	pod.DeletionTimestamp = &metav1.Time{Time: deletionTime}
	// the fake client refuses terminating objects without finalizers
	pod.Finalizers = []string{"kruise.io/test"}
	pod.Status.Phase = corev1.PodRunning
	return pod
}

func TestReleaseTimeStore(t *testing.T) {
	now := time.Now()
	at := func(seconds int) time.Time { return now.Add(time.Duration(seconds) * time.Second) }
	podsOf := func(pods ...*corev1.Pod) map[string][]*corev1.Pod {
		return map[string][]*corev1.Pod{"subset-a": pods, "subset-b": {podDemo}}
	}

	store := &releaseTimeStore{}
	assert.Empty(t, store.update("ws", podsOf(), now))

	// Pods that hold no resources are ignored
	unscheduled := newTerminatingPod(at(60))
	unscheduled.Spec.NodeName = ""
	finished := newTerminatingPod(at(60))
	finished.Status.Phase = corev1.PodFailed
	assert.Empty(t, store.update("ws", podsOf(unscheduled, finished), now))

	// the latest one wins, and other subsets are not affected
	assert.Equal(t, map[string]time.Time{"subset-a": at(60)},
		store.update("ws", podsOf(newTerminatingPod(at(60)), newTerminatingPod(at(30))), now))
	assert.Empty(t, store.update("other", podsOf(), now))

	// gone before the end of the grace period, the actual release time is kept from then on
	assert.Equal(t, map[string]time.Time{"subset-a": at(10)}, store.update("ws", podsOf(), at(10)))
	assert.Equal(t, map[string]time.Time{"subset-a": at(10)}, store.update("ws", podsOf(), at(20)))

	store.delete("ws")
	assert.Empty(t, store.update("ws", podsOf(), at(20)))
}

func TestRescheduleSubsetWithTerminatingPods(t *testing.T) {
	const oldVersion, newVersion = "v1", "v2"
	// Deployments have versioned statuses by default, enable them for the CloneSet used here as well
	if !wsutil.EnabledWorkloadSetForVersionedStatus.Has("cloneset") {
		wsutil.EnabledWorkloadSetForVersionedStatus.Insert("cloneset")
		defer wsutil.EnabledWorkloadSetForVersionedStatus.Delete("cloneset")
	}

	tests := []struct {
		name         string
		gateDisabled bool
		// end of the grace period of the terminating Pod, relative to now
		deletion time.Duration
		// whether to sync again after the terminating Pod is gone
		podGone          bool
		expectReschedule bool
	}{
		{name: "wait for the terminating pod", deletion: 30 * time.Second},
		{name: "wait for the scheduler after the terminating pod is gone", deletion: 30 * time.Second, podGone: true},
		{name: "reschedule if the pod is stuck in terminating", deletion: -time.Minute, expectReschedule: true},
		{name: "feature gate disabled", gateDisabled: true, deletion: 30 * time.Second, expectReschedule: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer utilfeature.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.WorkloadSpreadWaitTerminatingPods, !tt.gateDisabled)()

			ws := workloadSpreadDemo.DeepCopy()
			ws.Spec.ScheduleStrategy = appsv1beta1.WorkloadSpreadScheduleStrategy{
				Type:     appsv1beta1.AdaptiveWorkloadSpreadScheduleStrategyType,
				Adaptive: &appsv1beta1.AdaptiveWorkloadSpreadStrategy{RescheduleCriticalSeconds: ptr.To[int32](5)},
			}
			ws.Spec.Subsets = []appsv1beta1.WorkloadSpreadSubset{
				{Name: "subset-a", MaxReplicas: ptr.To(intstr.FromInt32(5))},
				{Name: "subset-b"},
			}
			inject := map[string]string{wsutil.MatchedWorkloadSpreadSubsetAnnotations: `{"Name":"test-workloadSpread","Subset":"subset-a"}`}

			terminating := newTerminatingPod(time.Now().Add(tt.deletion))
			terminating.Annotations = inject
			terminating.Labels[appsv1.DefaultDeploymentUniqueLabelKey] = oldVersion

			// created one minute ago, which is far more than rescheduleCriticalSeconds
			pending := podDemo.DeepCopy()
			pending.Name = "pending"
			pending.Annotations = inject
			pending.Labels[appsv1.DefaultDeploymentUniqueLabelKey] = newVersion
			pending.CreationTimestamp = metav1.Time{Time: time.Now().Add(-time.Minute)}
			pending.Spec.NodeName = ""
			pending.Status = corev1.PodStatus{
				Phase: corev1.PodPending,
				Conditions: []corev1.PodCondition{
					{Type: corev1.PodScheduled, Status: corev1.ConditionFalse, Reason: corev1.PodReasonUnschedulable},
				},
			}

			fakeClient := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(cloneSetDemo.DeepCopy(), ws, terminating, pending).
				WithIndex(&corev1.Pod{}, fieldindex.IndexNameForOwnerRefUID, func(obj client.Object) []string {
					var owners []string
					for _, ref := range obj.GetOwnerReferences() {
						owners = append(owners, string(ref.UID))
					}
					return owners
				}).WithStatusSubresource(&appsv1beta1.WorkloadSpread{}).Build()
			reconciler := ReconcileWorkloadSpread{
				Client:           fakeClient,
				recorder:         record.NewFakeRecorder(10),
				controllerFinder: &controllerfinder.ControllerFinder{Client: fakeClient},
			}
			defer durationStore.Pop(getWorkloadSpreadKey(ws))

			require.NoError(t, reconciler.syncWorkloadSpread(ws))
			if tt.podGone {
				latest := &corev1.Pod{}
				require.NoError(t, fakeClient.Get(context.TODO(), client.ObjectKeyFromObject(terminating), latest))
				latest.Finalizers = nil
				require.NoError(t, fakeClient.Update(context.TODO(), latest))
				ws, err := getLatestWorkloadSpread(fakeClient, ws)
				require.NoError(t, err)
				require.NoError(t, reconciler.syncWorkloadSpread(ws))
			}

			err := fakeClient.Get(context.TODO(), client.ObjectKeyFromObject(pending), &corev1.Pod{})
			assert.Equal(t, tt.expectReschedule, err != nil, "unexpected result of getting the pending pod: %v", err)

			latest, err := getLatestWorkloadSpread(fakeClient, ws)
			require.NoError(t, err)
			expected := metav1.ConditionTrue
			if tt.expectReschedule {
				expected = metav1.ConditionFalse
			}
			// the webhook selects the subset by the status of the new version
			require.Contains(t, latest.Status.VersionedSubsetStatuses, newVersion)
			for _, statuses := range [][]appsv1beta1.WorkloadSpreadSubsetStatus{
				latest.Status.SubsetStatuses, latest.Status.VersionedSubsetStatuses[newVersion],
			} {
				condition := GetWorkloadSpreadSubsetCondition(&statuses[0], appsv1beta1.SubsetSchedulable)
				require.NotNil(t, condition)
				assert.Equal(t, expected, condition.Status)
			}
			if !tt.expectReschedule {
				assert.Positive(t, durationStore.Pop(getWorkloadSpreadKey(ws)), "should requeue to check the timeout")
			}
		})
	}
}

func TestReconcileDeletedWorkloadSpreadClearsReleaseTimes(t *testing.T) {
	ws := workloadSpreadDemo.DeepCopy()
	reconciler := ReconcileWorkloadSpread{
		Client:   fake.NewClientBuilder().WithScheme(scheme).Build(),
		recorder: record.NewFakeRecorder(10),
	}
	key := getWorkloadSpreadKey(ws)
	terminating := newTerminatingPod(time.Now().Add(time.Minute))
	require.NotEmpty(t, reconciler.releaseTimes.update(key, map[string][]*corev1.Pod{"subset-a": {terminating}}, time.Now()))

	_, err := reconciler.Reconcile(context.TODO(), reconcile.Request{NamespacedName: client.ObjectKeyFromObject(ws)})
	require.NoError(t, err)

	_, ok := reconciler.releaseTimes.store.Load(key)
	assert.False(t, ok, "release times should be removed with the WorkloadSpread")
}
