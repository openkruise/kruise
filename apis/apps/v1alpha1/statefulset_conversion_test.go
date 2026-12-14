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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"

	appspub "github.com/openkruise/kruise/apis/apps/pub"
	"github.com/openkruise/kruise/apis/apps/v1beta1"
)

func TestStatefulSetConversionKeepsV1beta1Fields(t *testing.T) {
	cases := map[string]v1beta1.StatefulSetSpec{
		"no v1beta1 only fields": {Replicas: ptr.To[int32](3)},
		"all v1beta1 only fields": {
			Replicas:        ptr.To[int32](3),
			ReserveOrdinals: []intstr.IntOrString{intstr.FromInt32(1), intstr.FromString("3-5")},
			Lifecycle: &appspub.Lifecycle{
				PreDelete: &appspub.LifecycleHook{FinalizersHandler: []string{"example.io/drain"}},
			},
			ScaleStrategy: &v1beta1.StatefulSetScaleStrategy{MaxUnavailable: ptr.To(intstr.FromInt32(1))},
			PersistentVolumeClaimRetentionPolicy: &v1beta1.StatefulSetPersistentVolumeClaimRetentionPolicy{
				WhenDeleted: v1beta1.DeletePersistentVolumeClaimRetentionPolicyType,
				WhenScaled:  v1beta1.DeletePersistentVolumeClaimRetentionPolicyType,
			},
			Ordinals:                  &v1beta1.StatefulSetOrdinals{Start: 5},
			VolumeClaimUpdateStrategy: v1beta1.VolumeClaimUpdateStrategy{Type: "OnPodRollingUpdate"},
		},
	}

	for name, spec := range cases {
		t.Run(name, func(t *testing.T) {
			stored := &v1beta1.StatefulSet{
				ObjectMeta: metav1.ObjectMeta{Name: "sts", Annotations: map[string]string{"keep": "me"}},
				Spec:       spec,
			}
			original := stored.DeepCopy()

			old := &StatefulSet{}
			require.NoError(t, old.ConvertFrom(stored))
			assert.Equal(t, original, stored, "ConvertFrom must not change its source")

			old.Spec.Replicas = ptr.To[int32](4)
			result := &v1beta1.StatefulSet{}
			require.NoError(t, old.ConvertTo(result))

			expected := original.DeepCopy()
			expected.Spec.Replicas = ptr.To[int32](4)
			assert.Equal(t, expected, result)
		})
	}
}

func TestStatefulSetConversionRejectsInvalidConversionData(t *testing.T) {
	old := &StatefulSet{ObjectMeta: metav1.ObjectMeta{
		Annotations: map[string]string{statefulSetConversionDataAnnotation: "not-json"},
	}}
	assert.Error(t, old.ConvertTo(&v1beta1.StatefulSet{}))
}

func TestStatefulSetConversionDropsStaleConversionData(t *testing.T) {
	stored := &v1beta1.StatefulSet{ObjectMeta: metav1.ObjectMeta{
		Annotations: map[string]string{statefulSetConversionDataAnnotation: `{"ordinals":{"start":5}}`},
	}}

	old := &StatefulSet{}
	require.NoError(t, old.ConvertFrom(stored))
	assert.NotContains(t, old.Annotations, statefulSetConversionDataAnnotation)

	result := &v1beta1.StatefulSet{}
	require.NoError(t, old.ConvertTo(result))
	assert.Nil(t, result.Spec.Ordinals)
}
