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

package ephemeraljob

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/util/workqueue"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	appsv1alpha1 "github.com/openkruise/kruise/apis/apps/v1alpha1"
)

func newTestJob() *appsv1alpha1.EphemeralJob {
	return &appsv1alpha1.EphemeralJob{
		ObjectMeta: metav1.ObjectMeta{Name: "job", Namespace: "default", UID: "job-id"},
		Spec: appsv1alpha1.EphemeralJobSpec{
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "test"}},
			Template: appsv1alpha1.EphemeralContainerTemplateSpec{
				EphemeralContainers: []v1.EphemeralContainer{{
					EphemeralContainerCommon: v1.EphemeralContainerCommon{Name: "checker", Image: "busybox"},
				}},
			},
		},
	}
}

func newTestReconciler(t *testing.T, objects ...client.Object) *ReconcileEphemeralJob {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))
	require.NoError(t, appsv1alpha1.AddToScheme(scheme))
	return &ReconcileEphemeralJob{Client: fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&appsv1alpha1.EphemeralJob{}).WithObjects(objects...).Build()}
}

func TestGetPodsToCreate(t *testing.T) {
	job := newTestJob()
	injected := job.Spec.Template.EphemeralContainers[0]
	injected.Env = []v1.EnvVar{{Name: appsv1alpha1.EphemeralContainerEnvKey, Value: string(job.UID)}}
	first := &v1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "first"}, Spec: v1.PodSpec{EphemeralContainers: []v1.EphemeralContainer{injected}}}
	second := first.DeepCopy()
	second.Name = "second"
	third := &v1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "third"}}
	fourth := &v1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "fourth"}}
	job.Status.Running = 2
	job.Spec.Parallelism = ptr.To[int32](3)
	require.Equal(t, []*v1.Pod{third}, getPodsToCreate(job, []*v1.Pod{first, second, third}))
	require.Equal(t, []*v1.Pod{third}, getPodsToCreate(job, []*v1.Pod{first, second, third, fourth}))
	job.Spec.Parallelism = ptr.To[int32](5)
	require.Equal(t, []*v1.Pod{third}, getPodsToCreate(job, []*v1.Pod{first, second, third}))
	job.Spec.Parallelism = ptr.To[int32](2)
	require.Empty(t, getPodsToCreate(job, []*v1.Pod{first, second, third}))
	job.Spec.Parallelism = nil
	require.Empty(t, getPodsToCreate(job, []*v1.Pod{first, second, third}))
	job.Status.Running = 0
	require.Equal(t, []*v1.Pod{third}, getPodsToCreate(job, []*v1.Pod{third, fourth}))
}

func TestCalculateStatus(t *testing.T) {
	succeeded := v1.ContainerState{Terminated: &v1.ContainerStateTerminated{FinishedAt: metav1.Now()}}
	failed := v1.ContainerState{Terminated: &v1.ContainerStateTerminated{ExitCode: 1, FinishedAt: metav1.Now()}}
	running := v1.ContainerState{Running: &v1.ContainerStateRunning{}}
	waiting := v1.ContainerState{Waiting: &v1.ContainerStateWaiting{}}
	for _, tc := range []struct {
		name     string
		replicas *int32
		states   []v1.ContainerState
		phase    appsv1alpha1.EphemeralJobPhase
	}{
		{"mixed outcomes", ptr.To[int32](2), []v1.ContainerState{succeeded, failed}, appsv1alpha1.EphemeralJobFailed},
		{"fewer matches", ptr.To[int32](5), []v1.ContainerState{succeeded, succeeded}, appsv1alpha1.EphemeralJobSucceeded},
		{"all failed", ptr.To[int32](5), []v1.ContainerState{failed, failed}, appsv1alpha1.EphemeralJobFailed},
		{"replicas unset", nil, []v1.ContainerState{succeeded}, appsv1alpha1.EphemeralJobSucceeded},
		{"still running", nil, []v1.ContainerState{failed, running}, appsv1alpha1.EphemeralJobRunning},
		{"waiting", ptr.To[int32](5), []v1.ContainerState{waiting}, appsv1alpha1.EphemeralJobWaiting},
		{"missing status", nil, []v1.ContainerState{succeeded, {}}, appsv1alpha1.EphemeralJobUnknown},
		{"no matches", ptr.To[int32](2), nil, appsv1alpha1.EphemeralJobWaiting},
	} {
		t.Run(tc.name, func(t *testing.T) {
			job := newTestJob()
			job.Spec.Replicas = tc.replicas
			var pods []*v1.Pod
			for _, state := range tc.states {
				pods = append(pods, &v1.Pod{Status: v1.PodStatus{
					EphemeralContainerStatuses: []v1.ContainerStatus{{Name: "checker", State: state}},
				}})
			}
			r := &ReconcileEphemeralJob{}
			require.NoError(t, r.calculateStatus(job, pods))
			require.Equal(t, tc.phase, job.Status.Phase)
			require.Equal(t, int32(len(pods)), job.Status.Matches)
			terminal := tc.phase == appsv1alpha1.EphemeralJobSucceeded || tc.phase == appsv1alpha1.EphemeralJobFailed
			require.Equal(t, terminal, job.Status.CompletionTime != nil)
			if tc.phase == appsv1alpha1.EphemeralJobFailed {
				require.Equal(t, "JobFailed", job.Status.Conditions[len(job.Status.Conditions)-1].Reason)
			}
		})
	}
}

func TestJobUpdates(t *testing.T) {
	old := newTestJob()
	old.ResourceVersion = "1"
	old.Spec.Parallelism = ptr.To[int32](3)
	old.Spec.Replicas = ptr.To[int32](5)
	old.Spec.TTLSecondsAfterFinished = ptr.To[int32](10)
	for _, tc := range []struct {
		name    string
		change  func(*appsv1alpha1.EphemeralJob)
		enqueue bool
	}{
		{"status only", func(j *appsv1alpha1.EphemeralJob) { j.Status.Running++ }, false},
		{"parallelism", func(j *appsv1alpha1.EphemeralJob) { j.Spec.Parallelism = nil }, true},
		{"deadline", func(j *appsv1alpha1.EphemeralJob) { j.Spec.ActiveDeadlineSeconds = ptr.To[int64](30) }, true},
		{"template", func(j *appsv1alpha1.EphemeralJob) { j.Spec.Template.EphemeralContainers[0].Image = "new" }, true},
		{"completion", func(j *appsv1alpha1.EphemeralJob) { j.Status.CompletionTime = timeNow() }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := workqueue.NewTypedRateLimitingQueue(workqueue.DefaultTypedControllerRateLimiter[reconcile.Request]())
			defer q.ShutDown()
			cur := old.DeepCopy()
			cur.ResourceVersion = "2"
			tc.change(cur)
			(&ejobHandler{}).Update(context.Background(), event.TypedUpdateEvent[*appsv1alpha1.EphemeralJob]{ObjectOld: old, ObjectNew: cur}, q)
			require.Equal(t, tc.enqueue, q.Len() > 0)
		})
	}
}

func TestPodUpdates(t *testing.T) {
	job := newTestJob()
	handler := &podHandler{newTestReconciler(t, job)}
	old := &v1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: job.Namespace, Labels: job.Spec.Selector.MatchLabels, ResourceVersion: "1"}}
	for _, tc := range []struct {
		name    string
		change  func(*v1.Pod)
		enqueue bool
	}{
		{"still active", func(p *v1.Pod) { p.Status.Phase = v1.PodRunning }, false},
		{"succeeded", func(p *v1.Pod) { p.Status.Phase = v1.PodSucceeded }, true},
		{"failed", func(p *v1.Pod) { p.Status.Phase = v1.PodFailed }, true},
		{"terminating", func(p *v1.Pod) { p.DeletionTimestamp = timeNow() }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := workqueue.NewTypedRateLimitingQueue(workqueue.DefaultTypedControllerRateLimiter[reconcile.Request]())
			defer q.ShutDown()
			cur := old.DeepCopy()
			cur.ResourceVersion = "2"
			tc.change(cur)
			handler.Update(context.Background(), event.TypedUpdateEvent[*v1.Pod]{ObjectOld: old, ObjectNew: cur}, q)
			require.Equal(t, tc.enqueue, q.Len() > 0)
		})
	}
}

func TestUpdateJobStatusConflict(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name       string
		changeSpec bool
	}{
		{"retry after metadata change", false},
		{"skip stale status after spec change", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			job := newTestJob()
			r := newTestReconciler(t, job)
			key := client.ObjectKeyFromObject(job)
			require.NoError(t, r.Get(ctx, key, job))
			updated := job.DeepCopy()
			updated.Labels = map[string]string{"key": "value"}
			if tc.changeSpec {
				updated.Generation++
				updated.Spec.Paused = true
			}
			require.NoError(t, r.Update(ctx, updated))
			job.Status.Phase = appsv1alpha1.EphemeralJobRunning
			require.NoError(t, r.updateJobStatus(ctx, job))
			got := &appsv1alpha1.EphemeralJob{}
			require.NoError(t, r.Get(ctx, key, got))
			require.Equal(t, updated.Labels, got.Labels)
			if tc.changeSpec {
				require.Empty(t, got.Status.Phase)
			} else {
				require.Equal(t, job.Status.Phase, got.Status.Phase)
			}
		})
	}
}

func TestFinishedJobCleanup(t *testing.T) {
	ctx := context.Background()
	job := newTestJob()
	job.Finalizers = []string{"other", EphemeralContainerFinalizer, EphemeralContainerFinalizer}
	job.Spec.Replicas = ptr.To[int32](5)
	pod := func(name string, exitCode int32) *v1.Pod {
		container := job.Spec.Template.EphemeralContainers[0]
		container.Env = []v1.EnvVar{{Name: appsv1alpha1.EphemeralContainerEnvKey, Value: string(job.UID)}}
		return &v1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: job.Namespace, Labels: job.Spec.Selector.MatchLabels},
			Spec:       v1.PodSpec{EphemeralContainers: []v1.EphemeralContainer{container}},
			Status: v1.PodStatus{Phase: v1.PodRunning, EphemeralContainerStatuses: []v1.ContainerStatus{{
				Name:  container.Name,
				State: v1.ContainerState{Terminated: &v1.ContainerStateTerminated{ExitCode: exitCode, FinishedAt: metav1.Now()}},
			}}},
		}
	}
	r := newTestReconciler(t, job, pod("first", 0), pod("second", 1))
	req := reconcile.Request{NamespacedName: client.ObjectKeyFromObject(job)}
	_, err := r.Reconcile(ctx, req)
	require.NoError(t, err)
	require.NoError(t, r.Get(ctx, req.NamespacedName, job))
	require.Equal(t, appsv1alpha1.EphemeralJobFailed, job.Status.Phase)
	require.NotNil(t, job.Status.CompletionTime)
	require.Equal(t, int32(1), job.Status.Succeeded)
	require.Equal(t, int32(1), job.Status.Failed)

	result, err := r.Reconcile(ctx, req)
	require.NoError(t, err)
	require.InDelta(t, 1800, result.RequeueAfter.Seconds(), 5)

	require.NoError(t, r.Get(ctx, req.NamespacedName, job))
	job.Spec.TTLSecondsAfterFinished = ptr.To[int32](0)
	require.NoError(t, r.Update(ctx, job))
	_, err = r.Reconcile(ctx, req)
	require.NoError(t, err)
	require.NoError(t, r.Get(ctx, req.NamespacedName, job))
	require.NotNil(t, job.DeletionTimestamp)
	_, err = r.Reconcile(ctx, req)
	require.NoError(t, err)
	require.NoError(t, r.Get(ctx, req.NamespacedName, job))
	require.Equal(t, []string{"other"}, job.Finalizers)
}
