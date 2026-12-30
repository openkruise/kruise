/*
Copyright 2023 The Kruise Authors.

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

package imagelistpulljob

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8sruntime "k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/clock"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	appsv1beta1 "github.com/openkruise/kruise/apis/apps/v1beta1"
	"github.com/openkruise/kruise/pkg/util/fieldindex"
)

var testscheme *k8sruntime.Scheme

var (
	images = []string{"nginx:1.9.1", "busybox:1.35", "httpd:2.4.38"}
	jobUID = "123"
)

func init() {
	testscheme = k8sruntime.NewScheme()
	utilruntime.Must(corev1.AddToScheme(testscheme))
	utilruntime.Must(appsv1beta1.AddToScheme(testscheme))
}

func TestCalculateStatusIgnoresRemovedImage(t *testing.T) {
	now := metav1.Now()
	job := &appsv1beta1.ImageListPullJob{}
	job.Spec.Images = []string{"busybox:1.35"}
	job.Spec.CompletionPolicy.Type = appsv1beta1.Always
	children := map[string]*appsv1beta1.ImagePullJob{
		"nginx:1.9.1": {
			Spec:   appsv1beta1.ImagePullJobSpec{Image: "nginx:1.9.1"},
			Status: appsv1beta1.ImagePullJobStatus{StartTime: &now, CompletionTime: &now, Desired: 1, Succeeded: 1},
		},
		"busybox:1.35": {
			Spec:   appsv1beta1.ImagePullJobSpec{Image: "busybox:1.35"},
			Status: appsv1beta1.ImagePullJobStatus{StartTime: &now, Desired: 1, Active: 1},
		},
	}

	r := ReconcileImageListPullJob{clock: clock.RealClock{}}
	status := r.calculateStatus(job, children)
	assert.Equal(t, int32(1), status.Active)
	assert.Zero(t, status.Completed)
	assert.Zero(t, status.Succeeded)
	assert.Nil(t, status.CompletionTime)
}

func TestCalculateStatusSortsFailedImages(t *testing.T) {
	now := metav1.Now()
	job := &appsv1beta1.ImageListPullJob{}
	job.Spec.Images = []string{
		"nginx",
		"quay.io/prometheus/node-exporter:v1.8.0",
		"httpd",
		"alpine:3.20",
		"busybox",
		"registry.k8s.io/pause:3.9",
		"redis:7.2",
		"docker.io/library/mysql:8.0",
	}
	job.Spec.CompletionPolicy.Type = appsv1beta1.Never
	children := make(map[string]*appsv1beta1.ImagePullJob)
	for _, image := range job.Spec.Images {
		children[image] = &appsv1beta1.ImagePullJob{
			Spec:   appsv1beta1.ImagePullJobSpec{Image: image},
			Status: appsv1beta1.ImagePullJobStatus{StartTime: &now, Desired: 1, Failed: 1},
		}
	}

	r := ReconcileImageListPullJob{clock: clock.RealClock{}}
	status := r.calculateStatus(job, children)
	var failed []string
	for _, f := range status.FailedImageStatuses {
		failed = append(failed, f.Name)
	}
	assert.Equal(t, []string{
		"alpine:3.20",
		"busybox",
		"docker.io/library/mysql:8.0",
		"httpd",
		"nginx",
		"quay.io/prometheus/node-exporter:v1.8.0",
		"redis:7.2",
		"registry.k8s.io/pause:3.9",
	}, failed)
}

func TestReconcileIgnoresReplacedImagePullJob(t *testing.T) {
	ctx := context.Background()
	now := metav1.Now()
	job := &appsv1beta1.ImageListPullJob{
		ObjectMeta: metav1.ObjectMeta{Name: "prewarm", Namespace: "default", UID: "list-1"},
	}
	job.Spec.Images = []string{"busybox:1.35"}
	job.Spec.Selector = &appsv1beta1.ImagePullJobNodeSelector{Names: []string{"node-b"}}
	job.Spec.CompletionPolicy.Type = appsv1beta1.Always

	r := createReconcileJob(testscheme, job)
	old := r.newImagePullJobs(job, job.Spec.Images, "old-hash")[0]
	old.Name = "prewarm-old"
	old.Spec.Selector = &appsv1beta1.ImagePullJobNodeSelector{Names: []string{"node-a"}}
	old.Spec.CompletionPolicy.Type = appsv1beta1.Never
	old.Status = appsv1beta1.ImagePullJobStatus{StartTime: &now, Desired: 1, Succeeded: 1}
	require.NoError(t, r.Create(ctx, old))

	req := reconcile.Request{NamespacedName: client.ObjectKeyFromObject(job)}
	defer scaleExpectations.DeleteExpectations(req.String())
	_, err := r.Reconcile(ctx, req)
	require.NoError(t, err)

	children := &appsv1beta1.ImagePullJobList{}
	require.NoError(t, r.List(ctx, children))
	require.Len(t, children.Items, 1)
	assert.Equal(t, job.Spec.Images[0], children.Items[0].Spec.Image)
	assert.Equal(t, job.Spec.Selector, children.Items[0].Spec.Selector)
	assert.Nil(t, children.Items[0].Status.StartTime)

	require.NoError(t, r.Get(ctx, req.NamespacedName, job))
	assert.Equal(t, int32(1), job.Status.Desired)
	assert.Zero(t, job.Status.Completed)
	assert.Zero(t, job.Status.Succeeded)
	assert.Nil(t, job.Status.CompletionTime)
}

func TestReconcile(t *testing.T) {
	now := metav1.Now()
	instance := &appsv1beta1.ImageListPullJob{
		ObjectMeta: metav1.ObjectMeta{Name: "foo", Namespace: "default", UID: types.UID(jobUID)},
		Spec: appsv1beta1.ImageListPullJobSpec{
			Images: images,
			ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
				CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
			},
		},
	}
	cases := []struct {
		name               string
		expectImagePullJob []*appsv1beta1.ImagePullJob
	}{
		{
			name: "test-imagelistpulljob-controller",
			expectImagePullJob: []*appsv1beta1.ImagePullJob{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j01",
						Namespace: instance.Namespace,
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: instance.Name},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: images[0],
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					},
					Status: appsv1beta1.ImagePullJobStatus{
						Active:         0,
						StartTime:      &now,
						CompletionTime: &now,
						Succeeded:      1,
						Failed:         0,
						Desired:        1,
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j02",
						Namespace: instance.Namespace,
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: instance.Name},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: images[1],
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					},
					Status: appsv1beta1.ImagePullJobStatus{
						Desired:   1,
						Active:    1,
						StartTime: &now,
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j03",
						Namespace: instance.Namespace,
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: instance.Name},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: images[2],
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					},
					Status: appsv1beta1.ImagePullJobStatus{
						Desired:        1,
						Active:         0,
						StartTime:      &now,
						CompletionTime: &now,
						Failed:         1,
						Succeeded:      0,
						FailedNodes:    []string{"1.1.1.1"},
					},
				},
			},
		},
	}
	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			reconcileJob := createReconcileJob(testscheme, instance, cs.expectImagePullJob[0], cs.expectImagePullJob[1], cs.expectImagePullJob[2])

			request := reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      instance.Name,
					Namespace: instance.Namespace,
				},
			}

			_, err := reconcileJob.Reconcile(context.TODO(), request)
			assert.NoError(t, err)
			retrievedJob := &appsv1beta1.ImageListPullJob{}
			err = reconcileJob.Get(context.TODO(), request.NamespacedName, retrievedJob)
			assert.NoError(t, err)

			imagePullJobList := &appsv1beta1.ImagePullJobList{}
			listOptions := client.InNamespace(request.Namespace)
			err = reconcileJob.List(context.TODO(), imagePullJobList, listOptions)
			assert.NoError(t, err)
			assert.Equal(t, int32(len(images)), retrievedJob.Status.Desired)
			assert.Equal(t, int32(1), retrievedJob.Status.Active)
			assert.Equal(t, int32(1), retrievedJob.Status.Succeeded)
			assert.Equal(t, int32(2), retrievedJob.Status.Completed)
			assert.Equal(t, 1, len(retrievedJob.Status.FailedImageStatuses))
			for _, job := range imagePullJobList.Items {
				assert.Contains(t, instance.Spec.Images, job.Spec.Image)
			}
		})
	}
}

func TestComputeImagePullJobActions(t *testing.T) {
	baseImageListPullJob := &appsv1beta1.ImageListPullJob{
		ObjectMeta: metav1.ObjectMeta{Name: "foo", Namespace: "default", UID: types.UID(jobUID)},
	}
	cases := []struct {
		name                      string
		ImageListPullJob          *appsv1beta1.ImageListPullJob
		ImagePullJobs             map[string]*appsv1beta1.ImagePullJob
		needToCreateImagePullJobs []*appsv1beta1.ImagePullJob
		needToDeleteImagePullJobs []*appsv1beta1.ImagePullJob
	}{
		{
			name: "test_add_image",
			ImageListPullJob: &appsv1beta1.ImageListPullJob{
				ObjectMeta: baseImageListPullJob.ObjectMeta,
				Spec: appsv1beta1.ImageListPullJobSpec{
					Images: []string{"nginx:1.9.1", "busybox:1.35", "httpd:2.4.38"},
					ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
						CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
					},
				},
			},
			ImagePullJobs: map[string]*appsv1beta1.ImagePullJob{
				"nginx:1.9.1": {
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j01",
						Namespace: "default",
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: "foo"},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "nginx:1.9.1",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					}},
				"busybox:1.35": {
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j02",
						Namespace: "default",
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: "foo"},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "busybox:1.35",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					}},
			},
			needToCreateImagePullJobs: []*appsv1beta1.ImagePullJob{
				{
					ObjectMeta: metav1.ObjectMeta{
						Namespace:    "default",
						GenerateName: "foo-",
						Labels:       make(map[string]string),
						Annotations:  make(map[string]string),
						OwnerReferences: []metav1.OwnerReference{
							*metav1.NewControllerRef(baseImageListPullJob, controllerKind),
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "httpd:2.4.38",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					},
				},
			},
			needToDeleteImagePullJobs: nil,
		},
		{
			name: "test_delete_image",
			ImageListPullJob: &appsv1beta1.ImageListPullJob{
				ObjectMeta: baseImageListPullJob.ObjectMeta,
				Spec: appsv1beta1.ImageListPullJobSpec{
					Images: []string{"nginx:1.9.1"},
					ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
						CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
					},
				},
			},
			ImagePullJobs: map[string]*appsv1beta1.ImagePullJob{
				"nginx:1.9.1": {
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j01",
						Namespace: "default",
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: "foo"},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "nginx:1.9.1",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					}},
				"busybox:1.35": {
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j02",
						Namespace: "default",
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: "foo"},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "busybox:1.35",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					}},
			},
			needToCreateImagePullJobs: nil,
			needToDeleteImagePullJobs: []*appsv1beta1.ImagePullJob{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j02",
						Namespace: "default",
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: "foo"},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "busybox:1.35",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					}},
			},
		},
		{
			name: "test_change_imagepulljobtemplate",
			ImageListPullJob: &appsv1beta1.ImageListPullJob{
				ObjectMeta: baseImageListPullJob.ObjectMeta,
				Spec: appsv1beta1.ImageListPullJobSpec{
					Images: []string{"nginx:1.9.1", "busybox:1.35"},
					ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
						CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Never},
					},
				},
			},
			ImagePullJobs: map[string]*appsv1beta1.ImagePullJob{
				"nginx:1.9.1": {
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j01",
						Namespace: "default",
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: "foo"},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "nginx:1.9.1",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					}},
				"busybox:1.35": {
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j02",
						Namespace: "default",
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: "foo"},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "busybox:1.35",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					}},
			},
			needToCreateImagePullJobs: []*appsv1beta1.ImagePullJob{
				{
					ObjectMeta: metav1.ObjectMeta{
						Namespace:    "default",
						GenerateName: "foo-",
						Labels:       make(map[string]string),
						Annotations:  make(map[string]string),
						OwnerReferences: []metav1.OwnerReference{
							*metav1.NewControllerRef(baseImageListPullJob, controllerKind),
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "nginx:1.9.1",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Never},
						},
					},
				},

				{
					ObjectMeta: metav1.ObjectMeta{
						Namespace:    "default",
						GenerateName: "foo-",
						Labels:       make(map[string]string),
						Annotations:  make(map[string]string),
						OwnerReferences: []metav1.OwnerReference{
							*metav1.NewControllerRef(baseImageListPullJob, controllerKind),
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "busybox:1.35",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Never},
						},
					},
				},
			},
			needToDeleteImagePullJobs: []*appsv1beta1.ImagePullJob{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j01",
						Namespace: "default",
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: "foo"},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "nginx:1.9.1",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					}},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "j02",
						Namespace: "default",
						OwnerReferences: []metav1.OwnerReference{
							{UID: types.UID(jobUID), Name: "foo"},
						},
					},
					Spec: appsv1beta1.ImagePullJobSpec{
						Image: "busybox:1.35",
						ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
							CompletionPolicy: appsv1beta1.CompletionPolicy{Type: appsv1beta1.Always},
						},
					}},
			},
		},
	}
	reconcileJob := ReconcileImageListPullJob{}
	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			needToCreateImagePullJobs, needToDeleteImagePullJobs := reconcileJob.computeImagePullJobActions(cs.ImageListPullJob, cs.ImagePullJobs, "v1")
			for _, job := range cs.needToCreateImagePullJobs {
				job.Labels[appsv1.ControllerRevisionHashLabelKey] = "v1"
			}
			assert.Equal(t, cs.needToCreateImagePullJobs, needToCreateImagePullJobs)
			assert.Equal(t, cs.needToDeleteImagePullJobs, needToDeleteImagePullJobs)
		})
	}
}

func createReconcileJob(scheme *k8sruntime.Scheme, initObjs ...client.Object) ReconcileImageListPullJob {
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(initObjs...).
		WithIndex(&appsv1beta1.ImagePullJob{}, fieldindex.IndexNameForOwnerRefUID, func(obj client.Object) []string {
			var owners []string
			for _, ref := range obj.GetOwnerReferences() {
				owners = append(owners, string(ref.UID))
			}
			return owners
		}).WithStatusSubresource(&appsv1beta1.ImageListPullJob{}).Build()
	eventBroadcaster := record.NewBroadcaster()
	recorder := eventBroadcaster.NewRecorder(scheme, corev1.EventSource{Component: "imagelistpulljob-controller"})
	reconcileJob := ReconcileImageListPullJob{
		Client:   fakeClient,
		scheme:   scheme,
		recorder: recorder,
		clock:    clock.RealClock{},
	}
	return reconcileJob
}
