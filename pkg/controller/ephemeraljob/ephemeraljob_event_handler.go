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
	"reflect"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/workqueue"
	"k8s.io/klog/v2"
	kubecontroller "k8s.io/kubernetes/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	appsv1alpha1 "github.com/openkruise/kruise/apis/apps/v1alpha1"
	"github.com/openkruise/kruise/pkg/util/expectations"
)

type podHandler struct {
	client.Reader
}

func (e *podHandler) Create(ctx context.Context, evt event.TypedCreateEvent[*corev1.Pod], q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
	pod := evt.Object

	e.handle(pod, q)
}

func (e *podHandler) Generic(ctx context.Context, evt event.TypedGenericEvent[*corev1.Pod], q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
}

func (e *podHandler) Update(ctx context.Context, evt event.TypedUpdateEvent[*corev1.Pod], q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
	oldPod := evt.ObjectOld
	curPod := evt.ObjectNew
	if curPod.ResourceVersion == oldPod.ResourceVersion {
		return
	}

	if kubecontroller.IsPodActive(oldPod) == kubecontroller.IsPodActive(curPod) &&
		reflect.DeepEqual(curPod.Status.EphemeralContainerStatuses, oldPod.Status.EphemeralContainerStatuses) {
		return
	}

	e.handle(curPod, q)
}

func (e *podHandler) Delete(ctx context.Context, evt event.TypedDeleteEvent[*corev1.Pod], q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
	pod := evt.Object
	e.handle(pod, q)
}

func (e *podHandler) handle(pod *corev1.Pod, q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
	ephemeralJobs := appsv1alpha1.EphemeralJobList{}
	if err := e.List(context.TODO(), &ephemeralJobs, client.InNamespace(pod.Namespace)); err != nil {
		return
	}

	for _, ejob := range ephemeralJobs.Items {
		matched, _ := podMatchedEphemeralJob(pod, &ejob)
		if matched {
			key := types.NamespacedName{Namespace: ejob.Namespace, Name: ejob.Name}.String()
			for _, podEphemeralContainerName := range getPodEphemeralContainers(pod, &ejob) {
				scaleExpectations.ObserveScale(key, expectations.Create, podEphemeralContainerName)
			}
			q.Add(reconcile.Request{NamespacedName: types.NamespacedName{Namespace: ejob.Namespace, Name: ejob.Name}})
		}
	}
}

type ejobHandler struct {
	client.Reader
}

func (e *ejobHandler) Create(ctx context.Context, evt event.TypedCreateEvent[*appsv1alpha1.EphemeralJob], q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
	ejob := evt.Object
	if ejob.DeletionTimestamp != nil {
		return
	}

	q.Add(reconcile.Request{NamespacedName: types.NamespacedName{Namespace: ejob.Namespace, Name: ejob.Name}})
}

func (e *ejobHandler) Generic(ctx context.Context, evt event.TypedGenericEvent[*appsv1alpha1.EphemeralJob], q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
}

func (e *ejobHandler) Update(ctx context.Context, evt event.TypedUpdateEvent[*appsv1alpha1.EphemeralJob], q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
	oldEJob := evt.ObjectOld
	curEJob := evt.ObjectNew
	if oldEJob.ResourceVersion == curEJob.ResourceVersion {
		return
	}

	if curEJob.DeletionTimestamp != nil {
		klog.V(3).InfoS("Observed deleting EphemeralJob", "ephemeralJob", klog.KObj(curEJob))
		q.Add(reconcile.Request{NamespacedName: types.NamespacedName{Namespace: curEJob.Namespace, Name: curEJob.Name}})
		return
	}

	// Reconcile once on completion to schedule TTL cleanup, even when the spec is unchanged.
	if (oldEJob.Status.CompletionTime == nil && curEJob.Status.CompletionTime != nil) ||
		!reflect.DeepEqual(oldEJob.Spec, curEJob.Spec) {
		klog.V(3).InfoS("Observed updated EphemeralJob", "ephemeralJob", klog.KObj(curEJob))
		q.Add(reconcile.Request{NamespacedName: types.NamespacedName{Namespace: curEJob.Namespace, Name: curEJob.Name}})
	}
}

func (e *ejobHandler) Delete(ctx context.Context, evt event.TypedDeleteEvent[*appsv1alpha1.EphemeralJob], q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
	ejob := evt.Object
	key := types.NamespacedName{Namespace: ejob.Namespace, Name: ejob.Name}
	scaleExpectations.DeleteExpectations(key.String())
}
