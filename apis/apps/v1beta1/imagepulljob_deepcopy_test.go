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

package v1beta1_test

import (
	"context"
	"encoding/json"
	"testing"

	jsonpatch "github.com/evanphx/json-patch"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	appsv1beta1 "github.com/openkruise/kruise/apis/apps/v1beta1"
	"github.com/openkruise/kruise/pkg/webhook/imagepulljob/mutating"
)

func TestImagePullJobListDeepCopy(t *testing.T) {
	original := &appsv1beta1.ImagePullJobList{Items: []appsv1beta1.ImagePullJob{{
		ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "original"}},
		Spec: appsv1beta1.ImagePullJobSpec{ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
			PullPolicy: &appsv1beta1.PullPolicy{TimeoutSeconds: ptr.To(int32(60))},
		}},
		Status: appsv1beta1.ImagePullJobStatus{FailedNodes: []string{"node-a"}},
	}}}
	copy := original.DeepCopy()
	assert.Equal(t, original, copy)
	copy.Items[0].Labels["app"] = "modified"
	*copy.Items[0].Spec.PullPolicy.TimeoutSeconds = 120
	copy.Items[0].Status.FailedNodes[0] = "node-b"

	assert.Equal(t, "original", original.Items[0].Labels["app"])
	assert.Equal(t, int32(60), *original.Items[0].Spec.PullPolicy.TimeoutSeconds)
	assert.Equal(t, []string{"node-a"}, original.Items[0].Status.FailedNodes)
}

func TestImageListPullJobListDeepCopy(t *testing.T) {
	original := &appsv1beta1.ImageListPullJobList{Items: []appsv1beta1.ImageListPullJob{{
		ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "original"}},
		Spec: appsv1beta1.ImageListPullJobSpec{
			Images: []string{"nginx:1.25"},
			ImagePullJobTemplate: appsv1beta1.ImagePullJobTemplate{
				PullPolicy: &appsv1beta1.PullPolicy{TimeoutSeconds: ptr.To(int32(60))},
			},
		},
		Status: appsv1beta1.ImageListPullJobStatus{FailedImageStatuses: []*appsv1beta1.FailedImageStatus{{Name: "nginx:1.25"}}},
	}}}
	copy := original.DeepCopy()
	assert.Equal(t, original, copy)
	copy.Items[0].Labels["app"] = "modified"
	copy.Items[0].Spec.Images[0] = "busybox:1.36"
	*copy.Items[0].Spec.PullPolicy.TimeoutSeconds = 120
	copy.Items[0].Status.FailedImageStatuses[0].Name = "busybox:1.36"

	assert.Equal(t, "original", original.Items[0].Labels["app"])
	assert.Equal(t, []string{"nginx:1.25"}, original.Items[0].Spec.Images)
	assert.Equal(t, int32(60), *original.Items[0].Spec.PullPolicy.TimeoutSeconds)
	assert.Equal(t, "nginx:1.25", original.Items[0].Status.FailedImageStatuses[0].Name)
}

func TestImagePullJobDefaultsPartialPullPolicy(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, appsv1beta1.AddToScheme(scheme))
	handler := &mutating.ImagePullJobCreateUpdateHandler{Decoder: admission.NewDecoder(scheme)}
	raw := []byte(`{"apiVersion":"apps.kruise.io/v1beta1","kind":"ImagePullJob","metadata":{"name":"test-job","namespace":"default"},"spec":{"image":"nginx:1.25","imagePullPolicy":"IfNotPresent","completionPolicy":{"type":"Always"},"pullPolicy":{"timeoutSeconds":60}}}`)
	response := handler.Handle(context.Background(), admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{
		Operation: admissionv1.Create,
		Resource:  metav1.GroupVersionResource{Group: "apps.kruise.io", Version: "v1beta1", Resource: "imagepulljobs"},
		Object:    runtime.RawExtension{Raw: raw},
	}})
	require.True(t, response.Allowed, "admission rejected: %v", response.Result)
	require.NotEmpty(t, response.Patches, "expected a patch adding the default backoffLimit")
	patchBytes, err := json.Marshal(response.Patches)
	require.NoError(t, err)
	patch, err := jsonpatch.DecodePatch(patchBytes)
	require.NoError(t, err)
	patched, err := patch.Apply(raw)
	require.NoError(t, err)
	var job appsv1beta1.ImagePullJob
	require.NoError(t, json.Unmarshal(patched, &job))
	require.NotNil(t, job.Spec.PullPolicy)
	require.NotNil(t, job.Spec.PullPolicy.TimeoutSeconds)
	require.NotNil(t, job.Spec.PullPolicy.BackoffLimit)
	assert.Equal(t, int32(60), *job.Spec.PullPolicy.TimeoutSeconds)
	assert.Equal(t, int32(3), *job.Spec.PullPolicy.BackoffLimit)
}
