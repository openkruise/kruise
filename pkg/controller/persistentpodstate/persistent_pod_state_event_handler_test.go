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

package persistentpodstate

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/workqueue"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	appsv1beta1 "github.com/openkruise/kruise/apis/apps/v1beta1"
)

func TestEnqueueRequestForStatefulSetDelete(t *testing.T) {
	const (
		ns      = "default"
		stsName = "demo"
	)

	cases := []struct {
		name     string
		pps      *appsv1beta1.PersistentPodState
		expected []reconcile.Request
	}{
		{
			name: "native apps/v1 StatefulSet delete enqueues matching PersistentPodState",
			pps: &appsv1beta1.PersistentPodState{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pps-native",
					Namespace: ns,
				},
				Spec: appsv1beta1.PersistentPodStateSpec{
					TargetReference: appsv1beta1.TargetReference{
						APIVersion: KindSts.GroupVersion().String(),
						Kind:       KindSts.Kind,
						Name:       stsName,
					},
				},
			},
			expected: []reconcile.Request{
				{
					NamespacedName: types.NamespacedName{
						Namespace: ns,
						Name:      "pps-native",
					},
				},
			},
		},
		{
			name: "native apps/v1 StatefulSet delete does not enqueue Kruise StatefulSet PersistentPodState",
			pps: &appsv1beta1.PersistentPodState{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pps-kruise",
					Namespace: ns,
				},
				Spec: appsv1beta1.PersistentPodStateSpec{
					TargetReference: appsv1beta1.TargetReference{
						APIVersion: KruiseKindSts.GroupVersion().String(),
						Kind:       KruiseKindSts.Kind,
						Name:       stsName,
					},
				},
			},
			expected: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tc.pps).Build()
			p := &enqueueRequestForStatefulSet{reader: fakeClient}
			q := workqueue.NewTypedRateLimitingQueue(workqueue.DefaultTypedControllerRateLimiter[reconcile.Request]())
			defer q.ShutDown()

			sts := &appsv1.StatefulSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      stsName,
					Namespace: ns,
				},
			}
			p.Delete(context.Background(), event.TypedDeleteEvent[*appsv1.StatefulSet]{Object: sts}, q)

			if q.Len() != len(tc.expected) {
				t.Fatalf("expected %d enqueued requests, got %d", len(tc.expected), q.Len())
			}
			for _, exp := range tc.expected {
				got, shutdown := q.Get()
				if shutdown {
					t.Fatalf("queue unexpectedly shut down")
				}
				if got != exp {
					t.Fatalf("expected request %v, got %v", exp, got)
				}
				q.Done(got)
			}
		})
	}
}
