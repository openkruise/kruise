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

package v1alpha1

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/openkruise/kruise/apis/apps/v1beta1"
)

func newImageListPullCronJob(annotations map[string]string) *v1beta1.AdvancedCronJob {
	return &v1beta1.AdvancedCronJob{
		ObjectMeta: metav1.ObjectMeta{Name: "image-pull", Annotations: annotations},
		Spec: v1beta1.AdvancedCronJobSpec{
			Schedule: "0 * * * *",
			Template: v1beta1.CronJobTemplate{
				ImageListPullJobTemplate: &v1beta1.ImageListPullJobTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "prefetch"}},
					Spec: v1beta1.ImageListPullJobSpec{
						Images: []string{"nginx:1.25", "redis:7.0"},
						ImagePullJobTemplate: v1beta1.ImagePullJobTemplate{
							CompletionPolicy: v1beta1.CompletionPolicy{Type: v1beta1.Always},
						},
					},
				},
			},
		},
	}
}

// An update made through v1alpha1 must keep the v1beta1-only imageListPullJobTemplate.
func TestAdvancedCronJobKeepsImageListPullJobTemplate(t *testing.T) {
	for name, annotations := range map[string]map[string]string{
		"without annotations":     nil,
		"with another annotation": {"team": "infra"},
	} {
		t.Run(name, func(t *testing.T) {
			src := newImageListPullCronJob(annotations)
			original := src.DeepCopy()

			old := &AdvancedCronJob{}
			require.NoError(t, old.ConvertFrom(src))
			assert.Equal(t, original, src, "ConvertFrom must not modify its source")

			old.Spec.Paused = boolPtr(true)
			updated := old.DeepCopy()

			got := &v1beta1.AdvancedCronJob{}
			require.NoError(t, old.ConvertTo(got))
			assert.Equal(t, updated, old, "ConvertTo must not modify its source")

			assert.True(t, *got.Spec.Paused)
			assert.Equal(t, original.Spec.Template, got.Spec.Template)
			assert.Equal(t, len(original.Annotations), len(got.Annotations), "the annotation must not leak into v1beta1")
			assert.Equal(t, original.Annotations["team"], got.Annotations["team"])
		})
	}
}

// A leftover annotation, e.g. from a copied manifest, must not add a second template.
func TestAdvancedCronJobIgnoresStaleImageListPullJobTemplate(t *testing.T) {
	src := newImageListPullCronJob(map[string]string{imageListPullJobTemplateAnnotation: `{"spec":{"images":["stale"]}}`})
	src.Spec.Template = v1beta1.CronJobTemplate{JobTemplate: &batchv1.JobTemplateSpec{}}

	old := &AdvancedCronJob{}
	require.NoError(t, old.ConvertFrom(src))
	got := &v1beta1.AdvancedCronJob{}
	require.NoError(t, old.ConvertTo(got))

	assert.Equal(t, src.Spec.Template, got.Spec.Template)
}

func TestAdvancedCronJobRejectsInvalidImageListPullJobTemplate(t *testing.T) {
	old := &AdvancedCronJob{ObjectMeta: metav1.ObjectMeta{
		Annotations: map[string]string{imageListPullJobTemplateAnnotation: "not json"},
	}}

	assert.ErrorContains(t, old.ConvertTo(&v1beta1.AdvancedCronJob{}), imageListPullJobTemplateAnnotation)
}
