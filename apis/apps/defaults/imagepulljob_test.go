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

package defaults

import (
	"testing"

	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/openkruise/kruise/apis/apps/v1beta1"
)

func TestSetDefaultsImagePullJobV1beta1(t *testing.T) {
	t.Run("adds protection finalizer when addProtection is true", func(t *testing.T) {
		job := &v1beta1.ImagePullJob{}
		SetDefaultsImagePullJobV1beta1(job, true)

		if !controllerutil.ContainsFinalizer(job, ProtectionFinalizer) {
			t.Fatalf("expected finalizer %q to be added, got %v", ProtectionFinalizer, job.Finalizers)
		}
		if job.Spec.CompletionPolicy.Type != v1beta1.Always {
			t.Fatalf("expected completionPolicy.type %q, got %q", v1beta1.Always, job.Spec.CompletionPolicy.Type)
		}
		if job.Spec.PullPolicy == nil || *job.Spec.PullPolicy.TimeoutSeconds != 600 || *job.Spec.PullPolicy.BackoffLimit != 3 {
			t.Fatalf("unexpected default pullPolicy: %+v", job.Spec.PullPolicy)
		}
		if job.Spec.ImagePullPolicy != v1beta1.PullIfNotPresent {
			t.Fatalf("expected imagePullPolicy %q, got %q", v1beta1.PullIfNotPresent, job.Spec.ImagePullPolicy)
		}
	})

	t.Run("omits protection finalizer when addProtection is false", func(t *testing.T) {
		job := &v1beta1.ImagePullJob{}
		SetDefaultsImagePullJobV1beta1(job, false)

		if controllerutil.ContainsFinalizer(job, ProtectionFinalizer) {
			t.Fatalf("expected finalizer %q not to be added, got %v", ProtectionFinalizer, job.Finalizers)
		}
	})
}
