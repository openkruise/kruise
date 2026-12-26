/*
Copyright 2025 The Kruise Authors.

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
	"time"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	appspub "github.com/openkruise/kruise/apis/apps/pub"
	"github.com/openkruise/kruise/apis/apps/v1beta1"
)

func TestAdvancedCronJob_ConvertTo(t *testing.T) {
	tests := []struct {
		name     string
		acj      *AdvancedCronJob
		expected *v1beta1.AdvancedCronJob
	}{
		{
			name: "convert with all fields populated",
			acj: &AdvancedCronJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-acj",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: AdvancedCronJobSpec{
					Schedule:                   "0 0 * * *",
					TimeZone:                   stringPtr("UTC"),
					StartingDeadlineSeconds:    int64Ptr(300),
					ConcurrencyPolicy:          AllowConcurrent,
					Paused:                     boolPtr(false),
					SuccessfulJobsHistoryLimit: int32Ptr(3),
					FailedJobsHistoryLimit:     int32Ptr(1),
					Template: CronJobTemplate{
						BroadcastJobTemplate: &BroadcastJobTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Name: "test-broadcast-job",
							},
							Spec: BroadcastJobSpec{
								Parallelism: intstrPtr("50%"),
								Template: corev1.PodTemplateSpec{
									Spec: corev1.PodSpec{
										Containers: []corev1.Container{
											{
												Name:  "test-container",
												Image: "nginx:latest",
											},
										},
									},
								},
								CompletionPolicy: CompletionPolicy{
									Type:                    Always,
									ActiveDeadlineSeconds:   int64Ptr(3600),
									TTLSecondsAfterFinished: int32Ptr(300),
								},
								Paused: false,
								FailurePolicy: FailurePolicy{
									Type:         FailurePolicyTypeFailFast,
									RestartLimit: 3,
								},
							},
						},
					},
				},
				Status: AdvancedCronJobStatus{
					Type: BroadcastJobTemplate,
					Active: []corev1.ObjectReference{
						{
							Name:      "test-job",
							Namespace: "default",
						},
					},
					LastScheduleTime: &metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
				},
			},
			expected: &v1beta1.AdvancedCronJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-acj",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: v1beta1.AdvancedCronJobSpec{
					Schedule:                   "0 0 * * *",
					TimeZone:                   stringPtr("UTC"),
					StartingDeadlineSeconds:    int64Ptr(300),
					ConcurrencyPolicy:          v1beta1.AllowConcurrent,
					Paused:                     boolPtr(false),
					SuccessfulJobsHistoryLimit: int32Ptr(3),
					FailedJobsHistoryLimit:     int32Ptr(1),
					Template: v1beta1.CronJobTemplate{
						BroadcastJobTemplate: &v1beta1.BroadcastJobTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Name: "test-broadcast-job",
							},
							Spec: v1beta1.BroadcastJobSpec{
								Parallelism: intstrPtr("50%"),
								Template: corev1.PodTemplateSpec{
									Spec: corev1.PodSpec{
										Containers: []corev1.Container{
											{
												Name:  "test-container",
												Image: "nginx:latest",
											},
										},
									},
								},
								CompletionPolicy: v1beta1.CompletionPolicy{
									Type:                    v1beta1.Always,
									ActiveDeadlineSeconds:   int64Ptr(3600),
									TTLSecondsAfterFinished: int32Ptr(300),
								},
								Paused: false,
								FailurePolicy: v1beta1.FailurePolicy{
									Type:         v1beta1.FailurePolicyTypeFailFast,
									RestartLimit: 3,
								},
							},
						},
					},
				},
				Status: v1beta1.AdvancedCronJobStatus{
					Type: v1beta1.BroadcastJobTemplate,
					Active: []corev1.ObjectReference{
						{
							Name:      "test-job",
							Namespace: "default",
						},
					},
					LastScheduleTime: &metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
				},
			},
		},
		{
			name: "convert with minimal fields",
			acj: &AdvancedCronJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-acj",
					Namespace: "default",
				},
				Spec: AdvancedCronJobSpec{
					Schedule: "0 0 * * *",
					Template: CronJobTemplate{},
				},
				Status: AdvancedCronJobStatus{
					Type: JobTemplate,
				},
			},
			expected: &v1beta1.AdvancedCronJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-acj",
					Namespace: "default",
				},
				Spec: v1beta1.AdvancedCronJobSpec{
					Schedule: "0 0 * * *",
					Template: v1beta1.CronJobTemplate{},
				},
				Status: v1beta1.AdvancedCronJobStatus{
					Type: v1beta1.JobTemplate,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := &v1beta1.AdvancedCronJob{}
			err := tt.acj.ConvertTo(dst)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, dst)
		})
	}
}

func TestAdvancedCronJob_ConvertFrom(t *testing.T) {
	tests := []struct {
		name     string
		src      *v1beta1.AdvancedCronJob
		expected *AdvancedCronJob
	}{
		{
			name: "convert from v1beta1 with all fields populated",
			src: &v1beta1.AdvancedCronJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-acj",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: v1beta1.AdvancedCronJobSpec{
					Schedule:                   "0 0 * * *",
					TimeZone:                   stringPtr("UTC"),
					StartingDeadlineSeconds:    int64Ptr(300),
					ConcurrencyPolicy:          v1beta1.AllowConcurrent,
					Paused:                     boolPtr(false),
					SuccessfulJobsHistoryLimit: int32Ptr(3),
					FailedJobsHistoryLimit:     int32Ptr(1),
					Template: v1beta1.CronJobTemplate{
						BroadcastJobTemplate: &v1beta1.BroadcastJobTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Name: "test-broadcast-job",
							},
							Spec: v1beta1.BroadcastJobSpec{
								Parallelism: intstrPtr("50%"),
								Template: corev1.PodTemplateSpec{
									Spec: corev1.PodSpec{
										Containers: []corev1.Container{
											{
												Name:  "test-container",
												Image: "nginx:latest",
											},
										},
									},
								},
								CompletionPolicy: v1beta1.CompletionPolicy{
									Type:                    v1beta1.Always,
									ActiveDeadlineSeconds:   int64Ptr(3600),
									TTLSecondsAfterFinished: int32Ptr(300),
								},
								Paused: false,
								FailurePolicy: v1beta1.FailurePolicy{
									Type:         v1beta1.FailurePolicyTypeFailFast,
									RestartLimit: 3,
								},
							},
						},
					},
				},
				Status: v1beta1.AdvancedCronJobStatus{
					Type: v1beta1.BroadcastJobTemplate,
					Active: []corev1.ObjectReference{
						{
							Name:      "test-job",
							Namespace: "default",
						},
					},
					LastScheduleTime: &metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
				},
			},
			expected: &AdvancedCronJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-acj",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: AdvancedCronJobSpec{
					Schedule:                   "0 0 * * *",
					TimeZone:                   stringPtr("UTC"),
					StartingDeadlineSeconds:    int64Ptr(300),
					ConcurrencyPolicy:          AllowConcurrent,
					Paused:                     boolPtr(false),
					SuccessfulJobsHistoryLimit: int32Ptr(3),
					FailedJobsHistoryLimit:     int32Ptr(1),
					Template: CronJobTemplate{
						BroadcastJobTemplate: &BroadcastJobTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Name: "test-broadcast-job",
							},
							Spec: BroadcastJobSpec{
								Parallelism: intstrPtr("50%"),
								Template: corev1.PodTemplateSpec{
									Spec: corev1.PodSpec{
										Containers: []corev1.Container{
											{
												Name:  "test-container",
												Image: "nginx:latest",
											},
										},
									},
								},
								CompletionPolicy: CompletionPolicy{
									Type:                    Always,
									ActiveDeadlineSeconds:   int64Ptr(3600),
									TTLSecondsAfterFinished: int32Ptr(300),
								},
								Paused: false,
								FailurePolicy: FailurePolicy{
									Type:         FailurePolicyTypeFailFast,
									RestartLimit: 3,
								},
							},
						},
					},
				},
				Status: AdvancedCronJobStatus{
					Type: BroadcastJobTemplate,
					Active: []corev1.ObjectReference{
						{
							Name:      "test-job",
							Namespace: "default",
						},
					},
					LastScheduleTime: &metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
				},
			},
		},
		{
			name: "convert from v1beta1 with minimal fields",
			src: &v1beta1.AdvancedCronJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-acj",
					Namespace: "default",
				},
				Spec: v1beta1.AdvancedCronJobSpec{
					Schedule: "0 0 * * *",
					Template: v1beta1.CronJobTemplate{},
				},
				Status: v1beta1.AdvancedCronJobStatus{
					Type: v1beta1.JobTemplate,
				},
			},
			expected: &AdvancedCronJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-acj",
					Namespace: "default",
				},
				Spec: AdvancedCronJobSpec{
					Schedule: "0 0 * * *",
					Template: CronJobTemplate{},
				},
				Status: AdvancedCronJobStatus{
					Type: JobTemplate,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acj := &AdvancedCronJob{}
			err := acj.ConvertFrom(tt.src)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, acj)
		})
	}
}

func TestBroadcastJob_ConvertTo(t *testing.T) {
	tests := []struct {
		name     string
		bj       *BroadcastJob
		expected *v1beta1.BroadcastJob
	}{
		{
			name: "convert with all fields populated",
			bj: &BroadcastJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-bj",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: BroadcastJobSpec{
					Parallelism: intstrPtr("50%"),
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "test-container",
									Image: "nginx:latest",
								},
							},
						},
					},
					CompletionPolicy: CompletionPolicy{
						Type:                    Always,
						ActiveDeadlineSeconds:   int64Ptr(3600),
						TTLSecondsAfterFinished: int32Ptr(300),
					},
					Paused: false,
					FailurePolicy: FailurePolicy{
						Type:         FailurePolicyTypeFailFast,
						RestartLimit: 3,
					},
				},
				Status: BroadcastJobStatus{
					Conditions: []JobCondition{
						{
							Type:               JobComplete,
							Status:             corev1.ConditionTrue,
							LastProbeTime:      metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
							LastTransitionTime: metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
							Reason:             "JobCompleted",
							Message:            "Job completed successfully",
						},
					},
					StartTime:      &metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
					CompletionTime: &metav1.Time{Time: time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)},
					Active:         0,
					Succeeded:      5,
					Failed:         0,
					Desired:        5,
					Phase:          PhaseCompleted,
				},
			},
			expected: &v1beta1.BroadcastJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-bj",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: v1beta1.BroadcastJobSpec{
					Parallelism: intstrPtr("50%"),
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "test-container",
									Image: "nginx:latest",
								},
							},
						},
					},
					CompletionPolicy: v1beta1.CompletionPolicy{
						Type:                    v1beta1.Always,
						ActiveDeadlineSeconds:   int64Ptr(3600),
						TTLSecondsAfterFinished: int32Ptr(300),
					},
					Paused: false,
					FailurePolicy: v1beta1.FailurePolicy{
						Type:         v1beta1.FailurePolicyTypeFailFast,
						RestartLimit: 3,
					},
				},
				Status: v1beta1.BroadcastJobStatus{
					Conditions: []v1beta1.JobCondition{
						{
							Type:               v1beta1.JobComplete,
							Status:             corev1.ConditionTrue,
							LastProbeTime:      metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
							LastTransitionTime: metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
							Reason:             "JobCompleted",
							Message:            "Job completed successfully",
						},
					},
					StartTime:      &metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
					CompletionTime: &metav1.Time{Time: time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)},
					Active:         0,
					Succeeded:      5,
					Failed:         0,
					Desired:        5,
					Phase:          v1beta1.PhaseCompleted,
				},
			},
		},
		{
			name: "convert with minimal fields",
			bj: &BroadcastJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-bj",
					Namespace: "default",
				},
				Spec: BroadcastJobSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "test-container",
									Image: "nginx:latest",
								},
							},
						},
					},
					CompletionPolicy: CompletionPolicy{
						Type: Always,
					},
					FailurePolicy: FailurePolicy{
						Type: FailurePolicyTypeFailFast,
					},
				},
				Status: BroadcastJobStatus{
					Phase: PhaseRunning,
				},
			},
			expected: &v1beta1.BroadcastJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-bj",
					Namespace: "default",
				},
				Spec: v1beta1.BroadcastJobSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "test-container",
									Image: "nginx:latest",
								},
							},
						},
					},
					CompletionPolicy: v1beta1.CompletionPolicy{
						Type: v1beta1.Always,
					},
					FailurePolicy: v1beta1.FailurePolicy{
						Type: v1beta1.FailurePolicyTypeFailFast,
					},
				},
				Status: v1beta1.BroadcastJobStatus{
					Phase: v1beta1.PhaseRunning,
				},
			},
		},
		{
			name: "convert with nil conditions",
			bj: &BroadcastJob{
				ObjectMeta: metav1.ObjectMeta{
					Name: "nil-conditions",
				},
				Spec: BroadcastJobSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "test-container",
									Image: "nginx:latest",
								},
							},
						},
					},
					CompletionPolicy: CompletionPolicy{
						Type: Always,
					},
					FailurePolicy: FailurePolicy{
						Type: FailurePolicyTypeFailFast,
					},
				},
				Status: BroadcastJobStatus{
					Conditions: nil,
					Phase:      PhaseFailed,
				},
			},
			expected: &v1beta1.BroadcastJob{
				ObjectMeta: metav1.ObjectMeta{
					Name: "nil-conditions",
				},
				Spec: v1beta1.BroadcastJobSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "test-container",
									Image: "nginx:latest",
								},
							},
						},
					},
					CompletionPolicy: v1beta1.CompletionPolicy{
						Type: v1beta1.Always,
					},
					FailurePolicy: v1beta1.FailurePolicy{
						Type: v1beta1.FailurePolicyTypeFailFast,
					},
				},
				Status: v1beta1.BroadcastJobStatus{
					Conditions: nil,
					Phase:      v1beta1.PhaseFailed,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := &v1beta1.BroadcastJob{}
			err := tt.bj.ConvertTo(dst)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, dst)
		})
	}
}

func TestBroadcastJob_ConvertFrom(t *testing.T) {
	tests := []struct {
		name     string
		src      *v1beta1.BroadcastJob
		expected *BroadcastJob
	}{
		{
			name: "convert from v1beta1 with all fields populated",
			src: &v1beta1.BroadcastJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-bj",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: v1beta1.BroadcastJobSpec{
					Parallelism: intstrPtr("50%"),
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "test-container",
									Image: "nginx:latest",
								},
							},
						},
					},
					CompletionPolicy: v1beta1.CompletionPolicy{
						Type:                    v1beta1.Always,
						ActiveDeadlineSeconds:   int64Ptr(3600),
						TTLSecondsAfterFinished: int32Ptr(300),
					},
					Paused: false,
					FailurePolicy: v1beta1.FailurePolicy{
						Type:         v1beta1.FailurePolicyTypeFailFast,
						RestartLimit: 3,
					},
				},
				Status: v1beta1.BroadcastJobStatus{
					Conditions: []v1beta1.JobCondition{
						{
							Type:               v1beta1.JobComplete,
							Status:             corev1.ConditionTrue,
							LastProbeTime:      metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
							LastTransitionTime: metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
							Reason:             "JobCompleted",
							Message:            "Job completed successfully",
						},
					},
					StartTime:      &metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
					CompletionTime: &metav1.Time{Time: time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)},
					Active:         0,
					Succeeded:      5,
					Failed:         0,
					Desired:        5,
					Phase:          v1beta1.PhaseCompleted,
				},
			},
			expected: &BroadcastJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-bj",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: BroadcastJobSpec{
					Parallelism: intstrPtr("50%"),
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "test-container",
									Image: "nginx:latest",
								},
							},
						},
					},
					CompletionPolicy: CompletionPolicy{
						Type:                    Always,
						ActiveDeadlineSeconds:   int64Ptr(3600),
						TTLSecondsAfterFinished: int32Ptr(300),
					},
					Paused: false,
					FailurePolicy: FailurePolicy{
						Type:         FailurePolicyTypeFailFast,
						RestartLimit: 3,
					},
				},
				Status: BroadcastJobStatus{
					Conditions: []JobCondition{
						{
							Type:               JobComplete,
							Status:             corev1.ConditionTrue,
							LastProbeTime:      metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
							LastTransitionTime: metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
							Reason:             "JobCompleted",
							Message:            "Job completed successfully",
						},
					},
					StartTime:      &metav1.Time{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
					CompletionTime: &metav1.Time{Time: time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)},
					Active:         0,
					Succeeded:      5,
					Failed:         0,
					Desired:        5,
					Phase:          PhaseCompleted,
				},
			},
		},
		{
			name: "convert from v1beta1 with minimal fields",
			src: &v1beta1.BroadcastJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-bj",
					Namespace: "default",
				},
				Spec: v1beta1.BroadcastJobSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "test-container",
									Image: "nginx:latest",
								},
							},
						},
					},
					CompletionPolicy: v1beta1.CompletionPolicy{
						Type: v1beta1.Always,
					},
					FailurePolicy: v1beta1.FailurePolicy{
						Type: v1beta1.FailurePolicyTypeFailFast,
					},
				},
				Status: v1beta1.BroadcastJobStatus{
					Phase: v1beta1.PhaseRunning,
				},
			},
			expected: &BroadcastJob{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-bj",
					Namespace: "default",
				},
				Spec: BroadcastJobSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "test-container",
									Image: "nginx:latest",
								},
							},
						},
					},
					CompletionPolicy: CompletionPolicy{
						Type: Always,
					},
					FailurePolicy: FailurePolicy{
						Type: FailurePolicyTypeFailFast,
					},
				},
				Status: BroadcastJobStatus{
					Phase: PhaseRunning,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bj := &BroadcastJob{}
			err := bj.ConvertFrom(tt.src)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, bj)
		})
	}
}

// Helper functions for creating pointers
func stringPtr(s string) *string {
	return &s
}

func int64Ptr(i int64) *int64 {
	return &i
}

func int32Ptr(i int32) *int32 {
	return &i
}

func boolPtr(b bool) *bool {
	return &b
}

func intstrPtr(s string) *intstr.IntOrString {
	return &intstr.IntOrString{Type: intstr.String, StrVal: s}
}

func intstrIntPtr(i int32) *intstr.IntOrString {
	return &intstr.IntOrString{Type: intstr.Int, IntVal: i}
}

func TestDaemonSet_ConvertTo(t *testing.T) {
	tests := []struct {
		name     string
		ds       *DaemonSet
		expected *v1beta1.DaemonSet
	}{
		{
			name: "convert with all fields populated including Standard rolling update",
			ds: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{"app": "test"},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:1.14.2",
								},
							},
						},
					},
					UpdateStrategy: DaemonSetUpdateStrategy{
						Type: RollingUpdateDaemonSetStrategyType,
						RollingUpdate: &RollingUpdateDaemonSet{
							Type:           StandardRollingUpdateType,
							MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: 1},
							MaxSurge:       &intstr.IntOrString{Type: intstr.String, StrVal: "10%"},
							Selector: &metav1.LabelSelector{
								MatchLabels: map[string]string{"region": "us-west"},
							},
							Partition: intstrIntPtr(5),
							Paused:    boolPtr(false),
						},
					},
					MinReadySeconds:      30,
					BurstReplicas:        intstrPtr("50%"),
					RevisionHistoryLimit: int32Ptr(10),
				},
				Status: DaemonSetStatus{
					CurrentNumberScheduled: 5,
					NumberMisscheduled:     0,
					DesiredNumberScheduled: 5,
					NumberReady:            5,
					ObservedGeneration:     1,
					UpdatedNumberScheduled: 5,
					NumberAvailable:        5,
					NumberUnavailable:      0,
					CollisionCount:         int32Ptr(0),
					DaemonSetHash:          "abc123",
				},
			},
			expected: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{"app": "test"},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:1.14.2",
								},
							},
						},
					},
					UpdateStrategy: v1beta1.DaemonSetUpdateStrategy{
						Type: v1beta1.RollingUpdateDaemonSetStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateDaemonSet{
							Type:           v1beta1.StandardRollingUpdateType,
							MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: 1},
							MaxSurge:       &intstr.IntOrString{Type: intstr.String, StrVal: "10%"},
							Selector: &metav1.LabelSelector{
								MatchLabels: map[string]string{"region": "us-west"},
							},
							Partition: intstrIntPtr(5),
							Paused:    boolPtr(false),
						},
					},
					MinReadySeconds:      30,
					BurstReplicas:        intstrPtr("50%"),
					RevisionHistoryLimit: int32Ptr(10),
				},
				Status: v1beta1.DaemonSetStatus{
					CurrentNumberScheduled: 5,
					NumberMisscheduled:     0,
					DesiredNumberScheduled: 5,
					NumberReady:            5,
					ObservedGeneration:     1,
					UpdatedNumberScheduled: 5,
					NumberAvailable:        5,
					NumberUnavailable:      0,
					CollisionCount:         int32Ptr(0),
					UpdateRevision:         "abc123",
				},
			},
		},
		{
			name: "convert with deprecated Surging rolling update type",
			ds: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-surging",
					Namespace: "default",
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: DaemonSetUpdateStrategy{
						Type: RollingUpdateDaemonSetStrategyType,
						RollingUpdate: &RollingUpdateDaemonSet{
							Type:           DeprecatedSurgingRollingUpdateType, // Should be mapped to Standard
							MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: 1},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
			expected: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-surging",
					Namespace: "default",
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: v1beta1.DaemonSetUpdateStrategy{
						Type: v1beta1.RollingUpdateDaemonSetStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateDaemonSet{
							Type:           v1beta1.StandardRollingUpdateType, // Mapped from Surging
							MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: 1},
						},
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
		},
		{
			name: "convert with InPlaceIfPossible rolling update type",
			ds: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-inplace",
					Namespace: "default",
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: DaemonSetUpdateStrategy{
						Type: RollingUpdateDaemonSetStrategyType,
						RollingUpdate: &RollingUpdateDaemonSet{
							Type:           InplaceRollingUpdateType,
							MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: 1},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
			expected: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-inplace",
					Namespace: "default",
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: v1beta1.DaemonSetUpdateStrategy{
						Type: v1beta1.RollingUpdateDaemonSetStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateDaemonSet{
							Type:           v1beta1.InplaceRollingUpdateType,
							MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: 1},
						},
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
		},
		{
			name: "convert with progressive-create-pod annotation",
			ds: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-progressive",
					Namespace: "default",
					Annotations: map[string]string{
						ProgressiveCreatePodAnnotation: "true",
						"other-annotation":             "keep-this",
					},
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
			expected: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-progressive",
					Namespace: "default",
					Annotations: map[string]string{
						ProgressiveCreatePodAnnotation: "true",
						"other-annotation":             "keep-this",
					},
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: &v1beta1.DaemonSetScaleStrategy{
						PartitionedScaling: true,
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
		},
		{
			name: "convert without progressive-create-pod annotation",
			ds: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-no-progressive",
					Namespace: "default",
					Annotations: map[string]string{
						"other-annotation": "keep-this",
					},
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
			expected: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-no-progressive",
					Namespace: "default",
					Annotations: map[string]string{
						"other-annotation": "keep-this",
					},
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
		},
		{
			name: "convert with OnDelete update strategy",
			ds: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-ondelete",
					Namespace: "default",
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: DaemonSetUpdateStrategy{
						Type: OnDeleteDaemonSetStrategyType,
					},
				},
				Status: DaemonSetStatus{},
			},
			expected: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-ondelete",
					Namespace: "default",
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: v1beta1.DaemonSetUpdateStrategy{
						Type: v1beta1.OnDeleteDaemonSetStrategyType,
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
		},
		{
			name: "convert minimal fields",
			ds: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-ds",
					Namespace: "default",
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
			expected: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-ds",
					Namespace: "default",
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
		},
		{
			name: "convert with nil annotations and progressive annotation true",
			ds: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-nil-annotations",
					Namespace: "default",
					Annotations: map[string]string{
						ProgressiveCreatePodAnnotation: "true",
					},
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
			expected: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-nil-annotations",
					Namespace: "default",
					Annotations: map[string]string{
						ProgressiveCreatePodAnnotation: "true",
					},
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: &v1beta1.DaemonSetScaleStrategy{
						PartitionedScaling: true,
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := &v1beta1.DaemonSet{}
			err := tt.ds.ConvertTo(dst)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, dst)
		})
	}
}

func TestDaemonSet_ConvertFrom(t *testing.T) {
	tests := []struct {
		name     string
		src      *v1beta1.DaemonSet
		expected *DaemonSet
	}{
		{
			name: "convert from v1beta1 with all fields populated",
			src: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{"app": "test"},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:1.14.2",
								},
							},
						},
					},
					UpdateStrategy: v1beta1.DaemonSetUpdateStrategy{
						Type: v1beta1.RollingUpdateDaemonSetStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateDaemonSet{
							Type:           v1beta1.StandardRollingUpdateType,
							MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: 1},
							MaxSurge:       &intstr.IntOrString{Type: intstr.String, StrVal: "10%"},
							Selector: &metav1.LabelSelector{
								MatchLabels: map[string]string{"region": "us-west"},
							},
							Partition: intstrIntPtr(5),
							Paused:    boolPtr(false),
						},
					},
					MinReadySeconds:      30,
					BurstReplicas:        intstrPtr("50%"),
					RevisionHistoryLimit: int32Ptr(10),
				},
				Status: v1beta1.DaemonSetStatus{
					CurrentNumberScheduled: 5,
					NumberMisscheduled:     0,
					DesiredNumberScheduled: 5,
					NumberReady:            5,
					ObservedGeneration:     1,
					UpdatedNumberScheduled: 5,
					NumberAvailable:        5,
					NumberUnavailable:      0,
					CollisionCount:         int32Ptr(0),
					UpdateRevision:         "abc123",
				},
			},
			expected: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{"app": "test"},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:1.14.2",
								},
							},
						},
					},
					UpdateStrategy: DaemonSetUpdateStrategy{
						Type: RollingUpdateDaemonSetStrategyType,
						RollingUpdate: &RollingUpdateDaemonSet{
							Type:           StandardRollingUpdateType,
							MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: 1},
							MaxSurge:       &intstr.IntOrString{Type: intstr.String, StrVal: "10%"},
							Selector: &metav1.LabelSelector{
								MatchLabels: map[string]string{"region": "us-west"},
							},
							Partition: intstrIntPtr(5),
							Paused:    boolPtr(false),
						},
					},
					MinReadySeconds:      30,
					BurstReplicas:        intstrPtr("50%"),
					RevisionHistoryLimit: int32Ptr(10),
				},
				Status: DaemonSetStatus{
					CurrentNumberScheduled: 5,
					NumberMisscheduled:     0,
					DesiredNumberScheduled: 5,
					NumberReady:            5,
					ObservedGeneration:     1,
					UpdatedNumberScheduled: 5,
					NumberAvailable:        5,
					NumberUnavailable:      0,
					CollisionCount:         int32Ptr(0),
					DaemonSetHash:          "abc123",
				},
			},
		},
		{
			name: "convert from v1beta1 with ScaleStrategy progressive true",
			src: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-progressive",
					Namespace: "default",
					Annotations: map[string]string{
						"other-annotation": "keep-this",
					},
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: &v1beta1.DaemonSetScaleStrategy{
						PartitionedScaling: true,
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
			expected: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-progressive",
					Namespace: "default",
					Annotations: map[string]string{
						ProgressiveCreatePodAnnotation: "true",
						"other-annotation":             "keep-this",
					},
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 with ScaleStrategy progressive false",
			src: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-no-progressive",
					Namespace: "default",
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: &v1beta1.DaemonSetScaleStrategy{
						PartitionedScaling: false,
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
			expected: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-no-progressive",
					Namespace: "default",
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 without ScaleStrategy",
			src: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-nil-scale-strategy",
					Namespace: "default",
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
			expected: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-nil-scale-strategy",
					Namespace: "default",
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 with InPlaceIfPossible rolling update",
			src: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-inplace",
					Namespace: "default",
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: v1beta1.DaemonSetUpdateStrategy{
						Type: v1beta1.RollingUpdateDaemonSetStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateDaemonSet{
							Type:           v1beta1.InplaceRollingUpdateType,
							MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: 1},
						},
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
			expected: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-inplace",
					Namespace: "default",
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: DaemonSetUpdateStrategy{
						Type: RollingUpdateDaemonSetStrategyType,
						RollingUpdate: &RollingUpdateDaemonSet{
							Type:           InplaceRollingUpdateType,
							MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: 1},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 with OnDelete update strategy",
			src: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-ondelete",
					Namespace: "default",
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: v1beta1.DaemonSetUpdateStrategy{
						Type: v1beta1.OnDeleteDaemonSetStrategyType,
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
			expected: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-ondelete",
					Namespace: "default",
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: DaemonSetUpdateStrategy{
						Type: OnDeleteDaemonSetStrategyType,
					},
				},
				Status: DaemonSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 minimal fields",
			src: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-ds",
					Namespace: "default",
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
			expected: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-ds",
					Namespace: "default",
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 with nil annotations and progressive true",
			src: &v1beta1.DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-nil-annotations",
					Namespace: "default",
				},
				Spec: v1beta1.DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: &v1beta1.DaemonSetScaleStrategy{
						PartitionedScaling: true,
					},
				},
				Status: v1beta1.DaemonSetStatus{},
			},
			expected: &DaemonSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-ds-nil-annotations",
					Namespace: "default",
					Annotations: map[string]string{
						ProgressiveCreatePodAnnotation: "true",
					},
				},
				Spec: DaemonSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: DaemonSetStatus{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &DaemonSet{}
			err := ds.ConvertFrom(tt.src)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, ds)
		})
	}
}

func TestSidecarSet_ConvertTo(t *testing.T) {
	tests := []struct {
		name     string
		scs      *SidecarSet
		expected *v1beta1.SidecarSet
	}{
		{
			name: "convert with all fields populated - Namespace takes priority",
			scs: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-sidecarset",
					Labels: map[string]string{
						"app":                        "test",
						SidecarSetCustomVersionLabel: "v1.0",
					},
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "nginx"},
					},
					Namespace: "test-namespace",
					NamespaceSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"env": "prod"},
					},
					InitContainers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "init-sidecar",
								Image: "init:latest",
							},
							PodInjectPolicy: BeforeAppContainerType,
							UpgradeStrategy: SidecarContainerUpgradeStrategy{
								UpgradeType:          SidecarContainerColdUpgrade,
								HotUpgradeEmptyImage: "",
							},
							ShareVolumePolicy: ShareVolumePolicy{
								Type: ShareVolumePolicyEnabled,
							},
							TransferEnv: []TransferEnvVar{
								{
									SourceContainerName: "app",
									EnvName:             "APP_ENV",
								},
							},
						},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							PodInjectPolicy: AfterAppContainerType,
							UpgradeStrategy: SidecarContainerUpgradeStrategy{
								UpgradeType:          SidecarContainerHotUpgrade,
								HotUpgradeEmptyImage: "empty:latest",
							},
							ShareVolumePolicy: ShareVolumePolicy{
								Type: ShareVolumePolicyDisabled,
							},
							ShareVolumeDevicePolicy: &ShareVolumePolicy{
								Type: ShareVolumePolicyEnabled,
							},
							TransferEnv: []TransferEnvVar{
								{
									SourceContainerName: "main",
									EnvNames:            []string{"ENV1", "ENV2"},
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "config-volume",
							VolumeSource: corev1.VolumeSource{
								EmptyDir: &corev1.EmptyDirVolumeSource{},
							},
						},
					},
					UpdateStrategy: SidecarSetUpdateStrategy{
						Type:   RollingUpdateSidecarSetStrategyType,
						Paused: false,
						Selector: &metav1.LabelSelector{
							MatchLabels: map[string]string{"update": "true"},
						},
						Partition:      intstrPtr("30%"),
						MaxUnavailable: intstrPtr("20%"),
						ScatterStrategy: UpdateScatterStrategy{
							{Key: "zone", Value: "us-west"},
						},
					},
					InjectionStrategy: SidecarSetInjectionStrategy{
						Paused: false,
						Revision: &SidecarSetInjectRevision{
							CustomVersion: stringPtr("v1.0"),
							RevisionName:  stringPtr("test-revision"),
							Policy:        AlwaysSidecarSetInjectRevisionPolicy,
						},
					},
					ImagePullSecrets: []corev1.LocalObjectReference{
						{Name: "my-secret"},
					},
					RevisionHistoryLimit: int32Ptr(5),
					PatchPodMetadata: []SidecarSetPatchPodMetadata{
						{
							Annotations: map[string]string{"key": "value"},
							PatchPolicy: SidecarSetOverwritePatchPolicy,
						},
					},
				},
				Status: SidecarSetStatus{
					ObservedGeneration: 1,
					MatchedPods:        10,
					UpdatedPods:        8,
					ReadyPods:          9,
					UpdatedReadyPods:   7,
					LatestRevision:     "test-revision-1",
					CollisionCount:     int32Ptr(0),
				},
			},
			expected: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-sidecarset",
					Labels: map[string]string{
						"app": "test",
						// SidecarSetCustomVersionLabel should be removed
					},
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "nginx"},
					},
					// Namespace takes priority over NamespaceSelector
					NamespaceSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{
							LabelMetadataName: "test-namespace",
						},
					},
					InitContainers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "init-sidecar",
								Image: "init:latest",
							},
							PodInjectPolicy: v1beta1.BeforeAppContainerType,
							UpgradeStrategy: v1beta1.SidecarContainerUpgradeStrategy{
								UpgradeType:          v1beta1.SidecarContainerColdUpgrade,
								HotUpgradeEmptyImage: "",
							},
							ShareVolumePolicy: v1beta1.ShareVolumePolicy{
								Type: v1beta1.ShareVolumePolicyEnabled,
							},
							TransferEnv: []v1beta1.TransferEnvVar{
								{
									SourceContainerName: "app",
									EnvName:             "APP_ENV",
								},
							},
						},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							PodInjectPolicy: v1beta1.AfterAppContainerType,
							UpgradeStrategy: v1beta1.SidecarContainerUpgradeStrategy{
								UpgradeType:          v1beta1.SidecarContainerHotUpgrade,
								HotUpgradeEmptyImage: "empty:latest",
							},
							ShareVolumePolicy: v1beta1.ShareVolumePolicy{
								Type: v1beta1.ShareVolumePolicyDisabled,
							},
							ShareVolumeDevicePolicy: &v1beta1.ShareVolumePolicy{
								Type: v1beta1.ShareVolumePolicyEnabled,
							},
							TransferEnv: []v1beta1.TransferEnvVar{
								{
									SourceContainerName: "main",
									EnvNames:            []string{"ENV1", "ENV2"},
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "config-volume",
							VolumeSource: corev1.VolumeSource{
								EmptyDir: &corev1.EmptyDirVolumeSource{},
							},
						},
					},
					UpdateStrategy: v1beta1.SidecarSetUpdateStrategy{
						Type:   v1beta1.RollingUpdateSidecarSetStrategyType,
						Paused: false,
						Selector: &metav1.LabelSelector{
							MatchLabels: map[string]string{"update": "true"},
						},
						Partition:      intstrPtr("30%"),
						MaxUnavailable: intstrPtr("20%"),
						ScatterStrategy: v1beta1.UpdateScatterStrategy{
							{Key: "zone", Value: "us-west"},
						},
					},
					InjectionStrategy: v1beta1.SidecarSetInjectionStrategy{
						Paused: false,
						Revision: &v1beta1.SidecarSetInjectRevision{
							CustomVersion: stringPtr("v1.0"),
							RevisionName:  stringPtr("test-revision"),
							Policy:        v1beta1.AlwaysSidecarSetInjectRevisionPolicy,
						},
					},
					ImagePullSecrets: []corev1.LocalObjectReference{
						{Name: "my-secret"},
					},
					RevisionHistoryLimit: int32Ptr(5),
					PatchPodMetadata: []v1beta1.SidecarSetPatchPodMetadata{
						{
							Annotations: map[string]string{"key": "value"},
							PatchPolicy: v1beta1.SidecarSetOverwritePatchPolicy,
						},
					},
					CustomVersion: "v1.0",
				},
				Status: v1beta1.SidecarSetStatus{
					ObservedGeneration: 1,
					MatchedPods:        10,
					UpdatedPods:        8,
					ReadyPods:          9,
					UpdatedReadyPods:   7,
					LatestRevision:     "test-revision-1",
					CollisionCount:     int32Ptr(0),
				},
			},
		},
		{
			name: "convert with minimal fields",
			scs: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "minimal-sidecarset",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
				Status: SidecarSetStatus{
					MatchedPods: 5,
				},
			},
			expected: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "minimal-sidecarset",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
				Status: v1beta1.SidecarSetStatus{
					MatchedPods: 5,
				},
			},
		},
		{
			name: "convert with namespace only",
			scs: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "namespace-only",
				},
				Spec: SidecarSetSpec{
					Namespace: "test-ns",
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
			},
			expected: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "namespace-only",
				},
				Spec: v1beta1.SidecarSetSpec{
					NamespaceSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{
							LabelMetadataName: "test-ns",
						},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
			},
		},
		{
			name: "convert with namespaceSelector only",
			scs: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "namespace-selector-only",
				},
				Spec: SidecarSetSpec{
					NamespaceSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"env": "dev"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
			},
			expected: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "namespace-selector-only",
				},
				Spec: v1beta1.SidecarSetSpec{
					NamespaceSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"env": "dev"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
			},
		},
		{
			name: "convert with ResourcesPolicy using sum mode and full expressions",
			scs: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-sum",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &ResourcesPolicy{
								TargetContainersMode:      TargetContainersModeSum,
								TargetContainersNameRegex: "^large-engine-v.*$",
								ResourcesExpr: ResourcesExpr{
									Limits: &ResourceExprLimits{
										CPU:    "max(cpu*50%, 50m)",
										Memory: "200Mi",
									},
									Requests: &ResourceExprRequests{
										CPU:    "max(cpu*50%, 50m)",
										Memory: "100Mi",
									},
								},
							},
						},
					},
				},
			},
			expected: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-sum",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &v1beta1.ResourcesPolicy{
								TargetContainersMode:      v1beta1.TargetContainersModeSum,
								TargetContainersNameRegex: "^large-engine-v.*$",
								ResourcesExpr: v1beta1.ResourcesExpr{
									Limits: &v1beta1.ResourceExprLimits{
										CPU:    "max(cpu*50%, 50m)",
										Memory: "200Mi",
									},
									Requests: &v1beta1.ResourceExprRequests{
										CPU:    "max(cpu*50%, 50m)",
										Memory: "100Mi",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "convert with ResourcesPolicy using max mode",
			scs: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-max",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &ResourcesPolicy{
								TargetContainersMode:      TargetContainersModeMax,
								TargetContainersNameRegex: ".*",
								ResourcesExpr: ResourcesExpr{
									Limits: &ResourceExprLimits{
										CPU:    "cpu*30%",
										Memory: "memory*25%",
									},
									Requests: &ResourceExprRequests{
										CPU:    "cpu*20%",
										Memory: "memory*15%",
									},
								},
							},
						},
					},
				},
			},
			expected: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-max",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &v1beta1.ResourcesPolicy{
								TargetContainersMode:      v1beta1.TargetContainersModeMax,
								TargetContainersNameRegex: ".*",
								ResourcesExpr: v1beta1.ResourcesExpr{
									Limits: &v1beta1.ResourceExprLimits{
										CPU:    "cpu*30%",
										Memory: "memory*25%",
									},
									Requests: &v1beta1.ResourceExprRequests{
										CPU:    "cpu*20%",
										Memory: "memory*15%",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "convert with ResourcesPolicy only Limits",
			scs: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-limits-only",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &ResourcesPolicy{
								TargetContainersMode:      TargetContainersModeSum,
								TargetContainersNameRegex: "^app.*$",
								ResourcesExpr: ResourcesExpr{
									Limits: &ResourceExprLimits{
										CPU:    "cpu*50% + 100m",
										Memory: "max(memory*20% + 100Mi, 200Mi)",
									},
								},
							},
						},
					},
				},
			},
			expected: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-limits-only",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &v1beta1.ResourcesPolicy{
								TargetContainersMode:      v1beta1.TargetContainersModeSum,
								TargetContainersNameRegex: "^app.*$",
								ResourcesExpr: v1beta1.ResourcesExpr{
									Limits: &v1beta1.ResourceExprLimits{
										CPU:    "cpu*50% + 100m",
										Memory: "max(memory*20% + 100Mi, 200Mi)",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "convert with ResourcesPolicy only Requests",
			scs: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-requests-only",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &ResourcesPolicy{
								TargetContainersMode:      TargetContainersModeMax,
								TargetContainersNameRegex: ".*",
								ResourcesExpr: ResourcesExpr{
									Requests: &ResourceExprRequests{
										CPU:    "cpu*30% + 50m",
										Memory: "memory*15% + 50Mi",
									},
								},
							},
						},
					},
				},
			},
			expected: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-requests-only",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &v1beta1.ResourcesPolicy{
								TargetContainersMode:      v1beta1.TargetContainersModeMax,
								TargetContainersNameRegex: ".*",
								ResourcesExpr: v1beta1.ResourcesExpr{
									Requests: &v1beta1.ResourceExprRequests{
										CPU:    "cpu*30% + 50m",
										Memory: "memory*15% + 50Mi",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "convert with ResourcesPolicy in InitContainer",
			scs: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-init",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					InitContainers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "init-sidecar",
								Image: "init:latest",
							},
							ResourcesPolicy: &ResourcesPolicy{
								TargetContainersMode:      TargetContainersModeSum,
								TargetContainersNameRegex: "^app.*$",
								ResourcesExpr: ResourcesExpr{
									Limits: &ResourceExprLimits{
										CPU:    "max(cpu*30%, 50m)",
										Memory: "max(memory*25%, 100Mi)",
									},
									Requests: &ResourceExprRequests{
										CPU:    "cpu*20%",
										Memory: "memory*15%",
									},
								},
							},
						},
					},
				},
			},
			expected: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-init",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					InitContainers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "init-sidecar",
								Image: "init:latest",
							},
							ResourcesPolicy: &v1beta1.ResourcesPolicy{
								TargetContainersMode:      v1beta1.TargetContainersModeSum,
								TargetContainersNameRegex: "^app.*$",
								ResourcesExpr: v1beta1.ResourcesExpr{
									Limits: &v1beta1.ResourceExprLimits{
										CPU:    "max(cpu*30%, 50m)",
										Memory: "max(memory*25%, 100Mi)",
									},
									Requests: &v1beta1.ResourceExprRequests{
										CPU:    "cpu*20%",
										Memory: "memory*15%",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "convert with nil ResourcesPolicy",
			scs: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-nil",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: nil,
						},
					},
				},
			},
			expected: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-nil",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: nil,
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := &v1beta1.SidecarSet{}
			err := tt.scs.ConvertTo(dst)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, dst)
		})
	}
}

func TestSidecarSet_ConvertFrom(t *testing.T) {
	tests := []struct {
		name     string
		src      *v1beta1.SidecarSet
		expected *SidecarSet
	}{
		{
			name: "convert from v1beta1 with all fields populated",
			src: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-sidecarset",
					Labels: map[string]string{
						"app": "test",
					},
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "nginx"},
					},
					NamespaceSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"env": "prod"},
					},
					InitContainers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "init-sidecar",
								Image: "init:latest",
							},
							PodInjectPolicy: v1beta1.BeforeAppContainerType,
							UpgradeStrategy: v1beta1.SidecarContainerUpgradeStrategy{
								UpgradeType:          v1beta1.SidecarContainerColdUpgrade,
								HotUpgradeEmptyImage: "",
							},
							ShareVolumePolicy: v1beta1.ShareVolumePolicy{
								Type: v1beta1.ShareVolumePolicyEnabled,
							},
							TransferEnv: []v1beta1.TransferEnvVar{
								{
									SourceContainerName: "app",
									EnvName:             "APP_ENV",
								},
							},
						},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							PodInjectPolicy: v1beta1.AfterAppContainerType,
							UpgradeStrategy: v1beta1.SidecarContainerUpgradeStrategy{
								UpgradeType:          v1beta1.SidecarContainerHotUpgrade,
								HotUpgradeEmptyImage: "empty:latest",
							},
							ShareVolumePolicy: v1beta1.ShareVolumePolicy{
								Type: v1beta1.ShareVolumePolicyDisabled,
							},
							ShareVolumeDevicePolicy: &v1beta1.ShareVolumePolicy{
								Type: v1beta1.ShareVolumePolicyEnabled,
							},
							TransferEnv: []v1beta1.TransferEnvVar{
								{
									SourceContainerName: "main",
									EnvNames:            []string{"ENV1", "ENV2"},
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "config-volume",
							VolumeSource: corev1.VolumeSource{
								EmptyDir: &corev1.EmptyDirVolumeSource{},
							},
						},
					},
					UpdateStrategy: v1beta1.SidecarSetUpdateStrategy{
						Type:   v1beta1.RollingUpdateSidecarSetStrategyType,
						Paused: false,
						Selector: &metav1.LabelSelector{
							MatchLabels: map[string]string{"update": "true"},
						},
						Partition:      intstrPtr("30%"),
						MaxUnavailable: intstrPtr("20%"),
						ScatterStrategy: v1beta1.UpdateScatterStrategy{
							{Key: "zone", Value: "us-west"},
						},
					},
					InjectionStrategy: v1beta1.SidecarSetInjectionStrategy{
						Paused: false,
						Revision: &v1beta1.SidecarSetInjectRevision{
							CustomVersion: stringPtr("v1.0"),
							RevisionName:  stringPtr("test-revision"),
							Policy:        v1beta1.AlwaysSidecarSetInjectRevisionPolicy,
						},
					},
					ImagePullSecrets: []corev1.LocalObjectReference{
						{Name: "my-secret"},
					},
					RevisionHistoryLimit: int32Ptr(5),
					PatchPodMetadata: []v1beta1.SidecarSetPatchPodMetadata{
						{
							Annotations: map[string]string{"key": "value"},
							PatchPolicy: v1beta1.SidecarSetOverwritePatchPolicy,
						},
					},
					CustomVersion: "v1.0",
				},
				Status: v1beta1.SidecarSetStatus{
					ObservedGeneration: 1,
					MatchedPods:        10,
					UpdatedPods:        8,
					ReadyPods:          9,
					UpdatedReadyPods:   7,
					LatestRevision:     "test-revision-1",
					CollisionCount:     int32Ptr(0),
				},
			},
			expected: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-sidecarset",
					Labels: map[string]string{
						"app":                        "test",
						SidecarSetCustomVersionLabel: "v1.0",
					},
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "nginx"},
					},
					NamespaceSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"env": "prod"},
					},
					InitContainers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "init-sidecar",
								Image: "init:latest",
							},
							PodInjectPolicy: BeforeAppContainerType,
							UpgradeStrategy: SidecarContainerUpgradeStrategy{
								UpgradeType:          SidecarContainerColdUpgrade,
								HotUpgradeEmptyImage: "",
							},
							ShareVolumePolicy: ShareVolumePolicy{
								Type: ShareVolumePolicyEnabled,
							},
							TransferEnv: []TransferEnvVar{
								{
									SourceContainerName: "app",
									EnvName:             "APP_ENV",
								},
							},
						},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							PodInjectPolicy: AfterAppContainerType,
							UpgradeStrategy: SidecarContainerUpgradeStrategy{
								UpgradeType:          SidecarContainerHotUpgrade,
								HotUpgradeEmptyImage: "empty:latest",
							},
							ShareVolumePolicy: ShareVolumePolicy{
								Type: ShareVolumePolicyDisabled,
							},
							ShareVolumeDevicePolicy: &ShareVolumePolicy{
								Type: ShareVolumePolicyEnabled,
							},
							TransferEnv: []TransferEnvVar{
								{
									SourceContainerName: "main",
									EnvNames:            []string{"ENV1", "ENV2"},
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "config-volume",
							VolumeSource: corev1.VolumeSource{
								EmptyDir: &corev1.EmptyDirVolumeSource{},
							},
						},
					},
					UpdateStrategy: SidecarSetUpdateStrategy{
						Type:   RollingUpdateSidecarSetStrategyType,
						Paused: false,
						Selector: &metav1.LabelSelector{
							MatchLabels: map[string]string{"update": "true"},
						},
						Partition:      intstrPtr("30%"),
						MaxUnavailable: intstrPtr("20%"),
						ScatterStrategy: UpdateScatterStrategy{
							{Key: "zone", Value: "us-west"},
						},
					},
					InjectionStrategy: SidecarSetInjectionStrategy{
						Paused: false,
						Revision: &SidecarSetInjectRevision{
							CustomVersion: stringPtr("v1.0"),
							RevisionName:  stringPtr("test-revision"),
							Policy:        AlwaysSidecarSetInjectRevisionPolicy,
						},
					},
					ImagePullSecrets: []corev1.LocalObjectReference{
						{Name: "my-secret"},
					},
					RevisionHistoryLimit: int32Ptr(5),
					PatchPodMetadata: []SidecarSetPatchPodMetadata{
						{
							Annotations: map[string]string{"key": "value"},
							PatchPolicy: SidecarSetOverwritePatchPolicy,
						},
					},
				},
				Status: SidecarSetStatus{
					ObservedGeneration: 1,
					MatchedPods:        10,
					UpdatedPods:        8,
					ReadyPods:          9,
					UpdatedReadyPods:   7,
					LatestRevision:     "test-revision-1",
					CollisionCount:     int32Ptr(0),
				},
			},
		},
		{
			name: "convert from v1beta1 with minimal fields",
			src: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "minimal-sidecarset",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
				Status: v1beta1.SidecarSetStatus{
					MatchedPods: 5,
				},
			},
			expected: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "minimal-sidecarset",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
				Status: SidecarSetStatus{
					MatchedPods: 5,
				},
			},
		},
		{
			name: "convert from v1beta1 with NamespaceSelector",
			src: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "specific-namespace",
				},
				Spec: v1beta1.SidecarSetSpec{
					NamespaceSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"env": "staging"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
			},
			expected: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "specific-namespace",
				},
				Spec: SidecarSetSpec{
					NamespaceSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"env": "staging"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
			},
		},
		{
			name: "convert from v1beta1 with nil NamespaceSelector",
			src: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "nil-specific-namespace",
				},
				Spec: v1beta1.SidecarSetSpec{
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
			},
			expected: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "nil-specific-namespace",
				},
				Spec: SidecarSetSpec{
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
						},
					},
				},
			},
		},
		{
			name: "convert from v1beta1 with ResourcesPolicy using sum mode and full expressions",
			src: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-sum",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &v1beta1.ResourcesPolicy{
								TargetContainersMode:      v1beta1.TargetContainersModeSum,
								TargetContainersNameRegex: "^large-engine-v.*$",
								ResourcesExpr: v1beta1.ResourcesExpr{
									Limits: &v1beta1.ResourceExprLimits{
										CPU:    "max(cpu*50%, 50m)",
										Memory: "200Mi",
									},
									Requests: &v1beta1.ResourceExprRequests{
										CPU:    "max(cpu*50%, 50m)",
										Memory: "100Mi",
									},
								},
							},
						},
					},
				},
			},
			expected: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-sum",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &ResourcesPolicy{
								TargetContainersMode:      TargetContainersModeSum,
								TargetContainersNameRegex: "^large-engine-v.*$",
								ResourcesExpr: ResourcesExpr{
									Limits: &ResourceExprLimits{
										CPU:    "max(cpu*50%, 50m)",
										Memory: "200Mi",
									},
									Requests: &ResourceExprRequests{
										CPU:    "max(cpu*50%, 50m)",
										Memory: "100Mi",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "convert from v1beta1 with ResourcesPolicy using max mode",
			src: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-max",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &v1beta1.ResourcesPolicy{
								TargetContainersMode:      v1beta1.TargetContainersModeMax,
								TargetContainersNameRegex: ".*",
								ResourcesExpr: v1beta1.ResourcesExpr{
									Limits: &v1beta1.ResourceExprLimits{
										CPU:    "cpu*30%",
										Memory: "memory*25%",
									},
									Requests: &v1beta1.ResourceExprRequests{
										CPU:    "cpu*20%",
										Memory: "memory*15%",
									},
								},
							},
						},
					},
				},
			},
			expected: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-max",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &ResourcesPolicy{
								TargetContainersMode:      TargetContainersModeMax,
								TargetContainersNameRegex: ".*",
								ResourcesExpr: ResourcesExpr{
									Limits: &ResourceExprLimits{
										CPU:    "cpu*30%",
										Memory: "memory*25%",
									},
									Requests: &ResourceExprRequests{
										CPU:    "cpu*20%",
										Memory: "memory*15%",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "convert from v1beta1 with ResourcesPolicy only Limits",
			src: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-limits-only",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &v1beta1.ResourcesPolicy{
								TargetContainersMode:      v1beta1.TargetContainersModeSum,
								TargetContainersNameRegex: "^app.*$",
								ResourcesExpr: v1beta1.ResourcesExpr{
									Limits: &v1beta1.ResourceExprLimits{
										CPU:    "cpu*50% + 100m",
										Memory: "max(memory*20% + 100Mi, 200Mi)",
									},
								},
							},
						},
					},
				},
			},
			expected: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-limits-only",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &ResourcesPolicy{
								TargetContainersMode:      TargetContainersModeSum,
								TargetContainersNameRegex: "^app.*$",
								ResourcesExpr: ResourcesExpr{
									Limits: &ResourceExprLimits{
										CPU:    "cpu*50% + 100m",
										Memory: "max(memory*20% + 100Mi, 200Mi)",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "convert from v1beta1 with ResourcesPolicy only Requests",
			src: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-requests-only",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &v1beta1.ResourcesPolicy{
								TargetContainersMode:      v1beta1.TargetContainersModeMax,
								TargetContainersNameRegex: ".*",
								ResourcesExpr: v1beta1.ResourcesExpr{
									Requests: &v1beta1.ResourceExprRequests{
										CPU:    "cpu*30% + 50m",
										Memory: "memory*15% + 50Mi",
									},
								},
							},
						},
					},
				},
			},
			expected: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-requests-only",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: &ResourcesPolicy{
								TargetContainersMode:      TargetContainersModeMax,
								TargetContainersNameRegex: ".*",
								ResourcesExpr: ResourcesExpr{
									Requests: &ResourceExprRequests{
										CPU:    "cpu*30% + 50m",
										Memory: "memory*15% + 50Mi",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "convert from v1beta1 with ResourcesPolicy in InitContainer",
			src: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-init",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					InitContainers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "init-sidecar",
								Image: "init:latest",
							},
							ResourcesPolicy: &v1beta1.ResourcesPolicy{
								TargetContainersMode:      v1beta1.TargetContainersModeSum,
								TargetContainersNameRegex: "^app.*$",
								ResourcesExpr: v1beta1.ResourcesExpr{
									Limits: &v1beta1.ResourceExprLimits{
										CPU:    "max(cpu*30%, 50m)",
										Memory: "max(memory*25%, 100Mi)",
									},
									Requests: &v1beta1.ResourceExprRequests{
										CPU:    "cpu*20%",
										Memory: "memory*15%",
									},
								},
							},
						},
					},
				},
			},
			expected: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-init",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					InitContainers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "init-sidecar",
								Image: "init:latest",
							},
							ResourcesPolicy: &ResourcesPolicy{
								TargetContainersMode:      TargetContainersModeSum,
								TargetContainersNameRegex: "^app.*$",
								ResourcesExpr: ResourcesExpr{
									Limits: &ResourceExprLimits{
										CPU:    "max(cpu*30%, 50m)",
										Memory: "max(memory*25%, 100Mi)",
									},
									Requests: &ResourceExprRequests{
										CPU:    "cpu*20%",
										Memory: "memory*15%",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "convert from v1beta1 with nil ResourcesPolicy",
			src: &v1beta1.SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-nil",
				},
				Spec: v1beta1.SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []v1beta1.SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: nil,
						},
					},
				},
			},
			expected: &SidecarSet{
				ObjectMeta: metav1.ObjectMeta{
					Name: "resources-policy-nil",
				},
				Spec: SidecarSetSpec{
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Containers: []SidecarContainer{
						{
							Container: corev1.Container{
								Name:  "sidecar",
								Image: "sidecar:latest",
							},
							ResourcesPolicy: nil,
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scs := &SidecarSet{}
			err := scs.ConvertFrom(tt.src)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, scs)
		})
	}
}

func TestCloneSet_ConvertTo(t *testing.T) {
	tests := []struct {
		name     string
		cs       *CloneSet
		expected *v1beta1.CloneSet
	}{
		{
			name: "convert with all fields populated",
			cs: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(5),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{"app": "test"},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:1.14.2",
								},
							},
						},
					},
					VolumeClaimTemplates: []corev1.PersistentVolumeClaim{
						{
							ObjectMeta: metav1.ObjectMeta{
								Name: "data",
							},
							Spec: corev1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
							},
						},
					},
					ScaleStrategy: CloneSetScaleStrategy{
						PodsToDelete:    []string{"pod-1"},
						MaxUnavailable:  intstrIntPtr(1),
						DisablePVCReuse: false,
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type:           InPlaceIfPossibleCloneSetUpdateStrategyType,
						Partition:      intstrIntPtr(2),
						MaxUnavailable: intstrPtr("20%"),
						MaxSurge:       intstrIntPtr(1),
						Paused:         false,
					},
					RevisionHistoryLimit: int32Ptr(10),
					MinReadySeconds:      30,
				},
				Status: CloneSetStatus{
					ObservedGeneration:       1,
					Replicas:                 5,
					ReadyReplicas:            5,
					AvailableReplicas:        5,
					UpdatedReplicas:          3,
					UpdatedReadyReplicas:     3,
					UpdatedAvailableReplicas: 3,
					ExpectedUpdatedReplicas:  3,
					UpdateRevision:           "rev-123",
					CurrentRevision:          "rev-122",
					CollisionCount:           int32Ptr(0),
					LabelSelector:            "app=test",
				},
			},
			expected: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(5),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{"app": "test"},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:1.14.2",
								},
							},
						},
					},
					VolumeClaimTemplates: []corev1.PersistentVolumeClaim{
						{
							ObjectMeta: metav1.ObjectMeta{
								Name: "data",
							},
							Spec: corev1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
							},
						},
					},
					ScaleStrategy: v1beta1.CloneSetScaleStrategy{
						PodsToDelete:   []string{"pod-1"},
						MaxUnavailable: intstrIntPtr(1),
						EnablePVCReuse: true,
					},
					UpdateStrategy: v1beta1.CloneSetUpdateStrategy{
						Type: v1beta1.RollingUpdateCloneSetUpdateStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateCloneSetStrategy{
							PodUpdatePolicy: v1beta1.InPlaceIfPossibleCloneSetPodUpdateStrategyType,
							Partition:       intstrIntPtr(2),
							MaxUnavailable:  intstrPtr("20%"),
							MaxSurge:        intstrIntPtr(1),
							Paused:          false,
						},
					},
					RevisionHistoryLimit: int32Ptr(10),
					MinReadySeconds:      30,
				},
				Status: v1beta1.CloneSetStatus{
					ObservedGeneration:       1,
					Replicas:                 5,
					ReadyReplicas:            5,
					AvailableReplicas:        5,
					UpdatedReplicas:          3,
					UpdatedReadyReplicas:     3,
					UpdatedAvailableReplicas: 3,
					ExpectedUpdatedReplicas:  3,
					UpdateRevision:           "rev-123",
					CurrentRevision:          "rev-122",
					CollisionCount:           int32Ptr(0),
					LabelSelector:            "app=test",
				},
			},
		},
		{
			name: "convert with label-based excludePreparingDelete to spec field",
			cs: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-label",
					Namespace: "default",
					Labels: map[string]string{
						"app":                                    "test",
						CloneSetScalingExcludePreparingDeleteKey: "true",
					},
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: CloneSetScaleStrategy{
						DisablePVCReuse: true,
					},
				},
				Status: CloneSetStatus{},
			},
			expected: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-label",
					Namespace: "default",
					Labels: map[string]string{
						"app":                                    "test",
						CloneSetScalingExcludePreparingDeleteKey: "true",
					},
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: v1beta1.CloneSetScaleStrategy{
						EnablePVCReuse:         false,
						ExcludePreparingDelete: true, // Converted from label
					},
					UpdateStrategy: v1beta1.CloneSetUpdateStrategy{
						Type: v1beta1.RollingUpdateCloneSetUpdateStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateCloneSetStrategy{
							PodUpdatePolicy: v1beta1.RecreateCloneSetPodUpdateStrategyType,
						},
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
		},
		{
			name: "convert with minimal fields",
			cs: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-cs",
					Namespace: "default",
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(1),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: CloneSetStatus{},
			},
			expected: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-cs",
					Namespace: "default",
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(1),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: v1beta1.CloneSetScaleStrategy{
						EnablePVCReuse: true, // v1alpha1 DisablePVCReuse defaults to false, so EnablePVCReuse should be true
					},
					UpdateStrategy: v1beta1.CloneSetUpdateStrategy{
						Type: v1beta1.RollingUpdateCloneSetUpdateStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateCloneSetStrategy{
							PodUpdatePolicy: v1beta1.RecreateCloneSetPodUpdateStrategyType,
						},
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
		},
		{
			name: "convert with ReCreate update strategy",
			cs: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-recreate",
					Namespace: "default",
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type: RecreateCloneSetUpdateStrategyType,
					},
				},
				Status: CloneSetStatus{},
			},
			expected: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-recreate",
					Namespace: "default",
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: v1beta1.CloneSetScaleStrategy{
						EnablePVCReuse: true, // v1alpha1 DisablePVCReuse defaults to false, so EnablePVCReuse should be true
					},
					UpdateStrategy: v1beta1.CloneSetUpdateStrategy{
						Type: v1beta1.RollingUpdateCloneSetUpdateStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateCloneSetStrategy{
							PodUpdatePolicy: v1beta1.RecreateCloneSetPodUpdateStrategyType,
						},
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
		},
		{
			name: "convert with InPlaceOnly update strategy",
			cs: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-inplaceonly",
					Namespace: "default",
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type: InPlaceOnlyCloneSetUpdateStrategyType,
					},
				},
				Status: CloneSetStatus{},
			},
			expected: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-inplaceonly",
					Namespace: "default",
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: v1beta1.CloneSetScaleStrategy{
						EnablePVCReuse: true, // v1alpha1 DisablePVCReuse defaults to false, so EnablePVCReuse should be true
					},
					UpdateStrategy: v1beta1.CloneSetUpdateStrategy{
						Type: v1beta1.RollingUpdateCloneSetUpdateStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateCloneSetStrategy{
							PodUpdatePolicy: v1beta1.InPlaceOnlyCloneSetPodUpdateStrategyType,
						},
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
		},
		{
			name: "convert with image pre-download annotations to spec fields",
			cs: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-with-annotations",
					Namespace: "default",
					Annotations: map[string]string{
						"apps.kruise.io/image-predownload-parallelism":            "2",
						"apps.kruise.io/image-predownload-timeout-seconds":        "300",
						"apps.kruise.io/image-predownload-min-updated-ready-pods": "5",
					},
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type: InPlaceIfPossibleCloneSetUpdateStrategyType,
					},
				},
				Status: CloneSetStatus{},
			},
			expected: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-with-annotations",
					Namespace: "default",
					Annotations: map[string]string{
						"apps.kruise.io/image-predownload-parallelism":            "2",
						"apps.kruise.io/image-predownload-timeout-seconds":        "300",
						"apps.kruise.io/image-predownload-min-updated-ready-pods": "5",
					},
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: v1beta1.CloneSetScaleStrategy{
						EnablePVCReuse: true, // v1alpha1 DisablePVCReuse defaults to false, so EnablePVCReuse should be true
					},
					UpdateStrategy: v1beta1.CloneSetUpdateStrategy{
						Type: v1beta1.RollingUpdateCloneSetUpdateStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateCloneSetStrategy{
							PodUpdatePolicy: v1beta1.InPlaceIfPossibleCloneSetPodUpdateStrategyType,
							InPlaceUpdateStrategy: &appspub.InPlaceUpdateStrategy{
								ImagePreDownloadParallelism:         intstrIntPtr(2),
								ImagePreDownloadTimeoutSeconds:      int32Ptr(300),
								ImagePreDownloadMinUpdatedReadyPods: int32Ptr(5),
							},
						},
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := &v1beta1.CloneSet{}
			err := tt.cs.ConvertTo(dst)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, dst)
		})
	}
}

// A v1alpha1 client that reads a CloneSet and writes it back must not change excludePreparingDelete.
func TestCloneSet_ExcludePreparingDeleteRoundTrip(t *testing.T) {
	tests := []struct {
		name    string
		labels  map[string]string
		exclude bool
	}{
		{
			name:    "enabled by the v1beta1 field",
			labels:  map[string]string{"app": "test"},
			exclude: true,
		},
		{
			name:    "enabled by the v1beta1 field without labels",
			exclude: true,
		},
		{
			name:    "enabled by the v1alpha1 label",
			labels:  map[string]string{CloneSetScalingExcludePreparingDeleteKey: "true"},
			exclude: true,
		},
		{
			name:    "enabled by the v1beta1 field while the v1alpha1 label is false",
			labels:  map[string]string{CloneSetScalingExcludePreparingDeleteKey: "false"},
			exclude: true,
		},
		{
			name:    "disabled in v1beta1 while the v1alpha1 label is still present",
			labels:  map[string]string{"app": "test", CloneSetScalingExcludePreparingDeleteKey: "true"},
			exclude: false,
		},
		{
			name:    "disabled",
			labels:  map[string]string{"app": "test"},
			exclude: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stored := &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{Name: "test-cs", Labels: tt.labels},
				Spec: v1beta1.CloneSetSpec{
					ScaleStrategy: v1beta1.CloneSetScaleStrategy{ExcludePreparingDelete: tt.exclude},
				},
			}
			original := stored.DeepCopy()

			served := &CloneSet{}
			assert.NoError(t, served.ConvertFrom(stored))
			assert.Equal(t, original, stored, "ConvertFrom must not modify the source object")
			assert.Equal(t, tt.exclude, served.Labels[CloneSetScalingExcludePreparingDeleteKey] == "true")

			written := &v1beta1.CloneSet{}
			assert.NoError(t, served.ConvertTo(written))
			assert.Equal(t, tt.exclude, written.Spec.ScaleStrategy.ExcludePreparingDelete)
			assert.Equal(t, tt.labels["app"], written.Labels["app"])
		})
	}
}

func TestCloneSet_ConvertFrom(t *testing.T) {
	tests := []struct {
		name     string
		src      *v1beta1.CloneSet
		expected *CloneSet
	}{
		{
			name: "convert from v1beta1 with all fields populated",
			src: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs",
					Namespace: "default",
					Labels:    map[string]string{"app": "test"},
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(5),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{"app": "test"},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:1.14.2",
								},
							},
						},
					},
					VolumeClaimTemplates: []corev1.PersistentVolumeClaim{
						{
							ObjectMeta: metav1.ObjectMeta{
								Name: "data",
							},
							Spec: corev1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
							},
						},
					},
					ScaleStrategy: v1beta1.CloneSetScaleStrategy{
						PodsToDelete:           []string{"pod-1"},
						MaxUnavailable:         intstrIntPtr(1),
						EnablePVCReuse:         false,
						ExcludePreparingDelete: true,
					},
					UpdateStrategy: v1beta1.CloneSetUpdateStrategy{
						Type: v1beta1.RollingUpdateCloneSetUpdateStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateCloneSetStrategy{
							PodUpdatePolicy: v1beta1.InPlaceIfPossibleCloneSetPodUpdateStrategyType,
							Partition:       intstrIntPtr(2),
							MaxUnavailable:  intstrPtr("20%"),
							MaxSurge:        intstrIntPtr(1),
							Paused:          false,
						},
					},
					RevisionHistoryLimit: int32Ptr(10),
					MinReadySeconds:      30,
				},
				Status: v1beta1.CloneSetStatus{
					ObservedGeneration:       1,
					Replicas:                 5,
					ReadyReplicas:            5,
					AvailableReplicas:        5,
					UpdatedReplicas:          3,
					UpdatedReadyReplicas:     3,
					UpdatedAvailableReplicas: 3,
					ExpectedUpdatedReplicas:  3,
					UpdateRevision:           "rev-123",
					CurrentRevision:          "rev-122",
					CollisionCount:           int32Ptr(0),
					LabelSelector:            "app=test",
				},
			},
			expected: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs",
					Namespace: "default",
					Labels: map[string]string{
						"app":                                    "test",
						CloneSetScalingExcludePreparingDeleteKey: "true",
					},
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(5),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{"app": "test"},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:1.14.2",
								},
							},
						},
					},
					VolumeClaimTemplates: []corev1.PersistentVolumeClaim{
						{
							ObjectMeta: metav1.ObjectMeta{
								Name: "data",
							},
							Spec: corev1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
							},
						},
					},
					ScaleStrategy: CloneSetScaleStrategy{
						PodsToDelete:    []string{"pod-1"},
						MaxUnavailable:  intstrIntPtr(1),
						DisablePVCReuse: true,
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type:           InPlaceIfPossibleCloneSetUpdateStrategyType,
						Partition:      intstrIntPtr(2),
						MaxUnavailable: intstrPtr("20%"),
						MaxSurge:       intstrIntPtr(1),
						Paused:         false,
					},
					RevisionHistoryLimit: int32Ptr(10),
					MinReadySeconds:      30,
				},
				Status: CloneSetStatus{
					ObservedGeneration:       1,
					Replicas:                 5,
					ReadyReplicas:            5,
					AvailableReplicas:        5,
					UpdatedReplicas:          3,
					UpdatedReadyReplicas:     3,
					UpdatedAvailableReplicas: 3,
					ExpectedUpdatedReplicas:  3,
					UpdateRevision:           "rev-123",
					CurrentRevision:          "rev-122",
					CollisionCount:           int32Ptr(0),
					LabelSelector:            "app=test",
				},
			},
		},
		{
			name: "convert from v1beta1 with excludePreparingDelete true",
			src: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-exclude",
					Namespace: "default",
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: v1beta1.CloneSetScaleStrategy{
						ExcludePreparingDelete: true,
						EnablePVCReuse:         false,
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
			expected: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-exclude",
					Namespace: "default",
					Labels:    map[string]string{CloneSetScalingExcludePreparingDeleteKey: "true"},
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: CloneSetScaleStrategy{
						DisablePVCReuse: true,
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type: RecreateCloneSetUpdateStrategyType,
					},
				},
				Status: CloneSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 with minimal fields",
			src: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-cs",
					Namespace: "default",
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(1),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
			expected: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "minimal-cs",
					Namespace: "default",
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(1),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: CloneSetScaleStrategy{
						DisablePVCReuse: true, // v1beta1 EnablePVCReuse defaults to false, so DisablePVCReuse should be true
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type: RecreateCloneSetUpdateStrategyType,
					},
				},
				Status: CloneSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 with disablePVCReuse false",
			src: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-pvc-reuse",
					Namespace: "default",
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: v1beta1.CloneSetScaleStrategy{
						EnablePVCReuse: true,
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
			expected: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-pvc-reuse",
					Namespace: "default",
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: CloneSetScaleStrategy{
						DisablePVCReuse: false,
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type: RecreateCloneSetUpdateStrategyType,
					},
				},
				Status: CloneSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 with ReCreate update strategy",
			src: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-recreate",
					Namespace: "default",
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: v1beta1.CloneSetUpdateStrategy{
						Type: v1beta1.RollingUpdateCloneSetUpdateStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateCloneSetStrategy{
							PodUpdatePolicy: v1beta1.RecreateCloneSetPodUpdateStrategyType,
						},
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
			expected: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-recreate",
					Namespace: "default",
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: CloneSetScaleStrategy{
						DisablePVCReuse: true, // v1beta1 EnablePVCReuse defaults to false, so DisablePVCReuse should be true
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type: RecreateCloneSetUpdateStrategyType,
					},
				},
				Status: CloneSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 with InPlaceOnly update strategy",
			src: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-inplaceonly",
					Namespace: "default",
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: v1beta1.CloneSetUpdateStrategy{
						Type: v1beta1.RollingUpdateCloneSetUpdateStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateCloneSetStrategy{
							PodUpdatePolicy: v1beta1.InPlaceOnlyCloneSetPodUpdateStrategyType,
						},
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
			expected: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-inplaceonly",
					Namespace: "default",
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: CloneSetScaleStrategy{
						DisablePVCReuse: true, // v1beta1 EnablePVCReuse defaults to false, so DisablePVCReuse should be true
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type: InPlaceOnlyCloneSetUpdateStrategyType,
					},
				},
				Status: CloneSetStatus{},
			},
		},
		{
			name: "convert from v1beta1 with image pre-download spec fields to annotations",
			src: &v1beta1.CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-with-spec-fields",
					Namespace: "default",
				},
				Spec: v1beta1.CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					UpdateStrategy: v1beta1.CloneSetUpdateStrategy{
						Type: v1beta1.RollingUpdateCloneSetUpdateStrategyType,
						RollingUpdate: &v1beta1.RollingUpdateCloneSetStrategy{
							PodUpdatePolicy: v1beta1.InPlaceIfPossibleCloneSetPodUpdateStrategyType,
							InPlaceUpdateStrategy: &appspub.InPlaceUpdateStrategy{
								ImagePreDownloadParallelism:         intstrIntPtr(3),
								ImagePreDownloadTimeoutSeconds:      int32Ptr(450),
								ImagePreDownloadMinUpdatedReadyPods: int32Ptr(10),
							},
						},
					},
				},
				Status: v1beta1.CloneSetStatus{},
			},
			expected: &CloneSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cs-with-spec-fields",
					Namespace: "default",
					Annotations: map[string]string{
						"apps.kruise.io/image-predownload-parallelism":            "3",
						"apps.kruise.io/image-predownload-timeout-seconds":        "450",
						"apps.kruise.io/image-predownload-min-updated-ready-pods": "10",
					},
				},
				Spec: CloneSetSpec{
					Replicas: int32Ptr(3),
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": "test"},
					},
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "nginx",
									Image: "nginx:latest",
								},
							},
						},
					},
					ScaleStrategy: CloneSetScaleStrategy{
						DisablePVCReuse: true, // v1beta1 EnablePVCReuse defaults to false, so DisablePVCReuse should be true
					},
					UpdateStrategy: CloneSetUpdateStrategy{
						Type:                  InPlaceIfPossibleCloneSetUpdateStrategyType,
						InPlaceUpdateStrategy: &appspub.InPlaceUpdateStrategy{},
					},
				},
				Status: CloneSetStatus{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := &CloneSet{}
			err := cs.ConvertFrom(tt.src)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, cs)
		})
	}
}
func TestWorkloadSpread_ConvertTo(t *testing.T) {
	tests := []struct {
		name     string
		src      *WorkloadSpread
		validate func(t *testing.T, dst *v1beta1.WorkloadSpread)
	}{
		{
			name: "all fields populated with node selectors and conditions",
			src: &WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-test", Namespace: "default"},
				Spec: WorkloadSpreadSpec{
					TargetReference: &TargetReference{APIVersion: "apps/v1", Kind: "Deployment", Name: "my-deploy"},
					TargetFilter: &TargetFilter{
						ReplicasPathList: []string{"spec.replicas"},
					},
					Subsets: []WorkloadSpreadSubset{
						{
							Name: "zone-a",
							RequiredNodeSelectorTerm: &corev1.NodeSelectorTerm{
								MatchExpressions: []corev1.NodeSelectorRequirement{
									{Key: "zone", Operator: corev1.NodeSelectorOpIn, Values: []string{"a"}},
								},
							},
							PreferredNodeSelectorTerms: []corev1.PreferredSchedulingTerm{
								{Weight: 10, Preference: corev1.NodeSelectorTerm{}},
							},
							MaxReplicas: intstrIntPtr(5),
						},
					},
					ScheduleStrategy: WorkloadSpreadScheduleStrategy{
						Type: AdaptiveWorkloadSpreadScheduleStrategyType,
						Adaptive: &AdaptiveWorkloadSpreadStrategy{
							DisableSimulationSchedule: true,
							RescheduleCriticalSeconds: int32Ptr(30),
						},
					},
				},
				Status: WorkloadSpreadStatus{
					ObservedGeneration: 3,
					SubsetStatuses: []WorkloadSpreadSubsetStatus{
						{
							Name:            "zone-a",
							Replicas:        2,
							MissingReplicas: 1,
							Conditions: []WorkloadSpreadSubsetCondition{
								{
									Type:    SubsetSchedulable,
									Status:  corev1.ConditionFalse,
									Reason:  "InsufficientResources",
									Message: "no CPU",
								},
							},
						},
					},
				},
			},
			validate: func(t *testing.T, dst *v1beta1.WorkloadSpread) {
				assert.Equal(t, "ws-test", dst.Name)
				assert.Equal(t, "my-deploy", dst.Spec.TargetReference.Name)
				// field renames
				assert.NotNil(t, dst.Spec.Subsets[0].RequiredNodeSelector)
				assert.Equal(t, "zone", dst.Spec.Subsets[0].RequiredNodeSelector.MatchExpressions[0].Key)
				assert.Len(t, dst.Spec.Subsets[0].PreferredNodeSelector, 1)
				// conditions
				assert.Len(t, dst.Status.SubsetStatuses[0].Conditions, 1)
				assert.Equal(t, "Schedulable", dst.Status.SubsetStatuses[0].Conditions[0].Type)
				assert.Equal(t, metav1.ConditionFalse, dst.Status.SubsetStatuses[0].Conditions[0].Status)
				assert.Equal(t, "InsufficientResources", dst.Status.SubsetStatuses[0].Conditions[0].Reason)
				assert.Equal(t, int64(3), dst.Status.ObservedGeneration)
			},
		},
		{
			name: "empty reason in alpha condition becomes Unknown in beta",
			src: &WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-noreason"},
				Status: WorkloadSpreadStatus{
					SubsetStatuses: []WorkloadSpreadSubsetStatus{
						{
							Name: "s1",
							Conditions: []WorkloadSpreadSubsetCondition{
								{Type: SubsetSchedulable, Status: corev1.ConditionTrue, Reason: "", Message: ""},
							},
						},
					},
				},
			},
			validate: func(t *testing.T, dst *v1beta1.WorkloadSpread) {
				assert.Equal(t, "Unknown", dst.Status.SubsetStatuses[0].Conditions[0].Reason)
			},
		},
		{
			name: "nil RequiredNodeSelectorTerm stays nil RequiredNodeSelector",
			src: &WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-nil"},
				Spec: WorkloadSpreadSpec{
					Subsets: []WorkloadSpreadSubset{{Name: "s1", RequiredNodeSelectorTerm: nil}},
				},
			},
			validate: func(t *testing.T, dst *v1beta1.WorkloadSpread) {
				assert.Nil(t, dst.Spec.Subsets[0].RequiredNodeSelector)
			},
		},
		{
			name: "empty PreferredNodeSelectorTerms stays nil PreferredNodeSelector",
			src: &WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-empty-pref"},
				Spec: WorkloadSpreadSpec{
					Subsets: []WorkloadSpreadSubset{{Name: "s1", PreferredNodeSelectorTerms: nil}},
				},
			},
			validate: func(t *testing.T, dst *v1beta1.WorkloadSpread) {
				assert.Nil(t, dst.Spec.Subsets[0].PreferredNodeSelector)
			},
		},
		{
			name: "versioned subset statuses conditions are converted",
			src: &WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-versioned"},
				Status: WorkloadSpreadStatus{
					VersionedSubsetStatuses: map[string][]WorkloadSpreadSubsetStatus{
						"v1": {
							{
								Name: "zone-a",
								Conditions: []WorkloadSpreadSubsetCondition{
									{Type: SubsetSchedulable, Status: corev1.ConditionTrue, Reason: "OK"},
								},
							},
						},
					},
				},
			},
			validate: func(t *testing.T, dst *v1beta1.WorkloadSpread) {
				conds := dst.Status.VersionedSubsetStatuses["v1"][0].Conditions
				assert.Len(t, conds, 1)
				assert.Equal(t, "Schedulable", conds[0].Type)
				assert.Equal(t, "OK", conds[0].Reason)
			},
		},
		{
			name: "nil subsets slice does not panic",
			src: &WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-no-subsets"},
				Spec:       WorkloadSpreadSpec{Subsets: nil},
			},
			validate: func(t *testing.T, dst *v1beta1.WorkloadSpread) {
				assert.Nil(t, dst.Spec.Subsets)
			},
		},
		{
			name: "nil VersionedSubsetStatuses map does not panic",
			src: &WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-nil-versioned"},
				Status: WorkloadSpreadStatus{
					VersionedSubsetStatuses: nil,
				},
			},
			validate: func(t *testing.T, dst *v1beta1.WorkloadSpread) {
				assert.Nil(t, dst.Status.VersionedSubsetStatuses)
			},
		},
		{
			name: "subset with no conditions converts without panic",
			src: &WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-no-conds"},
				Status: WorkloadSpreadStatus{
					SubsetStatuses: []WorkloadSpreadSubsetStatus{
						{Name: "zone-a", Replicas: 1, Conditions: nil},
					},
				},
			},
			validate: func(t *testing.T, dst *v1beta1.WorkloadSpread) {
				assert.Nil(t, dst.Status.SubsetStatuses[0].Conditions)
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dst := &v1beta1.WorkloadSpread{}
			err := tc.src.ConvertTo(dst)
			assert.NoError(t, err)
			tc.validate(t, dst)
		})
	}
}

func TestWorkloadSpread_ConvertFrom(t *testing.T) {
	tests := []struct {
		name     string
		src      *v1beta1.WorkloadSpread
		validate func(t *testing.T, dst *WorkloadSpread)
	}{
		{
			name: "all fields populated - field renames reversed",
			src: &v1beta1.WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-test", Namespace: "default"},
				Spec: v1beta1.WorkloadSpreadSpec{
					TargetReference: &v1beta1.TargetReference{APIVersion: "apps/v1", Kind: "CloneSet", Name: "cs"},
					Subsets: []v1beta1.WorkloadSpreadSubset{
						{
							Name: "zone-b",
							RequiredNodeSelector: &corev1.NodeSelectorTerm{
								MatchExpressions: []corev1.NodeSelectorRequirement{
									{Key: "zone", Operator: corev1.NodeSelectorOpIn, Values: []string{"b"}},
								},
							},
							PreferredNodeSelector: []corev1.PreferredSchedulingTerm{
								{Weight: 5, Preference: corev1.NodeSelectorTerm{}},
							},
						},
					},
				},
				Status: v1beta1.WorkloadSpreadStatus{
					ObservedGeneration: 7,
					SubsetStatuses: []v1beta1.WorkloadSpreadSubsetStatus{
						{
							Name: "zone-b",
							Conditions: []metav1.Condition{
								{
									Type:               "Schedulable",
									Status:             metav1.ConditionTrue,
									Reason:             "OK",
									Message:            "all good",
									LastTransitionTime: metav1.Now(),
									ObservedGeneration: 7,
								},
							},
						},
					},
				},
			},
			validate: func(t *testing.T, dst *WorkloadSpread) {
				assert.Equal(t, "cs", dst.Spec.TargetReference.Name)
				// reverse field renames
				assert.NotNil(t, dst.Spec.Subsets[0].RequiredNodeSelectorTerm)
				assert.Equal(t, "zone", dst.Spec.Subsets[0].RequiredNodeSelectorTerm.MatchExpressions[0].Key)
				assert.Len(t, dst.Spec.Subsets[0].PreferredNodeSelectorTerms, 1)
				// ObservedGeneration dropped from condition, rest preserved
				assert.Equal(t, SubsetSchedulable, dst.Status.SubsetStatuses[0].Conditions[0].Type)
				assert.Equal(t, corev1.ConditionTrue, dst.Status.SubsetStatuses[0].Conditions[0].Status)
				assert.Equal(t, "OK", dst.Status.SubsetStatuses[0].Conditions[0].Reason)
				assert.Equal(t, int64(7), dst.Status.ObservedGeneration)
			},
		},
		{
			name: "nil RequiredNodeSelector stays nil RequiredNodeSelectorTerm",
			src: &v1beta1.WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-nil"},
				Spec: v1beta1.WorkloadSpreadSpec{
					Subsets: []v1beta1.WorkloadSpreadSubset{{Name: "s1", RequiredNodeSelector: nil}},
				},
			},
			validate: func(t *testing.T, dst *WorkloadSpread) {
				assert.Nil(t, dst.Spec.Subsets[0].RequiredNodeSelectorTerm)
			},
		},
		{
			name: "versioned subset statuses conditions are converted back",
			src: &v1beta1.WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-v"},
				Status: v1beta1.WorkloadSpreadStatus{
					VersionedSubsetStatuses: map[string][]v1beta1.WorkloadSpreadSubsetStatus{
						"v2": {
							{
								Name: "zone-a",
								Conditions: []metav1.Condition{
									{Type: "Schedulable", Status: metav1.ConditionFalse, Reason: "Drained", Message: "no nodes"},
								},
							},
						},
					},
				},
			},
			validate: func(t *testing.T, dst *WorkloadSpread) {
				conds := dst.Status.VersionedSubsetStatuses["v2"][0].Conditions
				assert.Len(t, conds, 1)
				assert.Equal(t, SubsetSchedulable, conds[0].Type)
				assert.Equal(t, "Drained", conds[0].Reason)
			},
		},
		{
			name: "nil subsets in beta does not panic on ConvertFrom",
			src: &v1beta1.WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-nil-subs"},
				Spec:       v1beta1.WorkloadSpreadSpec{Subsets: nil},
			},
			validate: func(t *testing.T, dst *WorkloadSpread) {
				assert.Nil(t, dst.Spec.Subsets)
			},
		},
		{
			name: "nil VersionedSubsetStatuses in beta does not panic",
			src: &v1beta1.WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-nil-ver"},
				Status:     v1beta1.WorkloadSpreadStatus{VersionedSubsetStatuses: nil},
			},
			validate: func(t *testing.T, dst *WorkloadSpread) {
				assert.Nil(t, dst.Status.VersionedSubsetStatuses)
			},
		},
		{
			name: "subset with no conditions in beta converts without panic",
			src: &v1beta1.WorkloadSpread{
				ObjectMeta: metav1.ObjectMeta{Name: "ws-no-conds"},
				Status: v1beta1.WorkloadSpreadStatus{
					SubsetStatuses: []v1beta1.WorkloadSpreadSubsetStatus{
						{Name: "zone-a", Replicas: 2, Conditions: nil},
					},
				},
			},
			validate: func(t *testing.T, dst *WorkloadSpread) {
				assert.Nil(t, dst.Status.SubsetStatuses[0].Conditions)
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dst := &WorkloadSpread{}
			err := dst.ConvertFrom(tc.src)
			assert.NoError(t, err)
			tc.validate(t, dst)
		})
	}
}

func TestWorkloadSpread_RoundTrip(t *testing.T) {
	src := &WorkloadSpread{
		ObjectMeta: metav1.ObjectMeta{Name: "ws-rt", Namespace: "default", Labels: map[string]string{"env": "prod"}},
		Spec: WorkloadSpreadSpec{
			TargetReference: &TargetReference{APIVersion: "apps.kruise.io/v1beta1", Kind: "CloneSet", Name: "cs-rt"},
			Subsets: []WorkloadSpreadSubset{
				{
					Name: "zone-a",
					RequiredNodeSelectorTerm: &corev1.NodeSelectorTerm{
						MatchExpressions: []corev1.NodeSelectorRequirement{
							{Key: "topology.kubernetes.io/zone", Operator: corev1.NodeSelectorOpIn, Values: []string{"us-east-1a"}},
						},
					},
					PreferredNodeSelectorTerms: []corev1.PreferredSchedulingTerm{
						{Weight: 100, Preference: corev1.NodeSelectorTerm{
							MatchExpressions: []corev1.NodeSelectorRequirement{
								{Key: "node-type", Operator: corev1.NodeSelectorOpIn, Values: []string{"fast"}},
							},
						}},
					},
					MaxReplicas: intstrIntPtr(3),
				},
			},
			ScheduleStrategy: WorkloadSpreadScheduleStrategy{
				Type: FixedWorkloadSpreadScheduleStrategyType,
			},
		},
		Status: WorkloadSpreadStatus{
			ObservedGeneration: 5,
			SubsetStatuses: []WorkloadSpreadSubsetStatus{
				{
					Name:            "zone-a",
					Replicas:        3,
					MissingReplicas: 0,
					Conditions: []WorkloadSpreadSubsetCondition{
						{
							Type:    SubsetSchedulable,
							Status:  corev1.ConditionTrue,
							Reason:  "Sufficient",
							Message: "all nodes available",
						},
					},
				},
			},
		},
	}

	hub := &v1beta1.WorkloadSpread{}
	if err := src.ConvertTo(hub); err != nil {
		t.Fatalf("ConvertTo failed: %v", err)
	}

	dst := &WorkloadSpread{}
	if err := dst.ConvertFrom(hub); err != nil {
		t.Fatalf("ConvertFrom failed: %v", err)
	}

	assert.Equal(t, src.Name, dst.Name)
	assert.Equal(t, src.Spec.TargetReference.Name, dst.Spec.TargetReference.Name)
	assert.Equal(t, src.Spec.Subsets[0].Name, dst.Spec.Subsets[0].Name)
	assert.Equal(t, src.Spec.Subsets[0].RequiredNodeSelectorTerm, dst.Spec.Subsets[0].RequiredNodeSelectorTerm)
	assert.Equal(t, src.Spec.Subsets[0].PreferredNodeSelectorTerms, dst.Spec.Subsets[0].PreferredNodeSelectorTerms)
	assert.Equal(t, src.Spec.Subsets[0].MaxReplicas, dst.Spec.Subsets[0].MaxReplicas)
	assert.Equal(t, src.Spec.ScheduleStrategy.Type, dst.Spec.ScheduleStrategy.Type)
	assert.Equal(t, src.Status.ObservedGeneration, dst.Status.ObservedGeneration)
	assert.Equal(t, src.Status.SubsetStatuses[0].Name, dst.Status.SubsetStatuses[0].Name)
	assert.Equal(t, src.Status.SubsetStatuses[0].Replicas, dst.Status.SubsetStatuses[0].Replicas)
	assert.Equal(t, src.Status.SubsetStatuses[0].Conditions[0].Type, dst.Status.SubsetStatuses[0].Conditions[0].Type)
	assert.Equal(t, src.Status.SubsetStatuses[0].Conditions[0].Reason, dst.Status.SubsetStatuses[0].Conditions[0].Reason)
}

func FuzzWorkloadSpreadConversion(f *testing.F) {
	f.Add("ws-0", "zone-a", "apps/v1", "Deployment", "my-deploy", int32(3), true)
	f.Add("ws-1", "", "apps.kruise.io/v1beta1", "CloneSet", "cs", int32(0), false)

	f.Fuzz(func(t *testing.T, wsName, subsetName, apiVersion, kind, targetName string, maxReplicas int32, disableSim bool) {
		maxR := intstr.FromInt32(maxReplicas)
		src := &WorkloadSpread{
			ObjectMeta: metav1.ObjectMeta{Name: wsName, Namespace: "default"},
			Spec: WorkloadSpreadSpec{
				TargetReference: &TargetReference{APIVersion: apiVersion, Kind: kind, Name: targetName},
				Subsets: []WorkloadSpreadSubset{
					{
						Name:        subsetName,
						MaxReplicas: &maxR,
					},
				},
				ScheduleStrategy: WorkloadSpreadScheduleStrategy{
					Type: AdaptiveWorkloadSpreadScheduleStrategyType,
					Adaptive: &AdaptiveWorkloadSpreadStrategy{
						DisableSimulationSchedule: disableSim,
					},
				},
			},
		}
		hub := &v1beta1.WorkloadSpread{}
		if err := src.ConvertTo(hub); err != nil {
			return
		}
		dst := &WorkloadSpread{}
		if err := dst.ConvertFrom(hub); err != nil {
			return
		}
		if dst.Spec.TargetReference != nil && dst.Spec.TargetReference.Name != src.Spec.TargetReference.Name {
			t.Errorf("TargetReference.Name mismatch: got %q want %q", dst.Spec.TargetReference.Name, src.Spec.TargetReference.Name)
		}
	})
}

func TestContainerRecreateRequest_ConvertTo(t *testing.T) {
	ts := metav1.Time{Time: time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)}
	syncJSON := `[{"name":"app","ready":true,"restartCount":3,"containerID":"docker://abc123"}]`

	tests := []struct {
		name     string
		src      *ContainerRecreateRequest
		expected *v1beta1.ContainerRecreateRequest
	}{
		{
			name: "all fields populated with annotation promotion",
			src: &ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-crr",
					Namespace: "default",
					Labels: map[string]string{
						ContainerRecreateRequestPodUIDKey:   "uid-001",
						ContainerRecreateRequestNodeNameKey: "node-1",
						ContainerRecreateRequestActiveKey:   "true",
					},
					Annotations: map[string]string{
						ContainerRecreateRequestSyncContainerStatusesKey: syncJSON,
						ContainerRecreateRequestUnreadyAcquiredKey:       ts.UTC().Format(time.RFC3339),
					},
					Finalizers: []string{ContainerRecreateRequestUnreadyAcquiredKey},
				},
				Spec: ContainerRecreateRequestSpec{
					PodName:                 "pod-0",
					ActiveDeadlineSeconds:   int64Ptr(60),
					TTLSecondsAfterFinished: int32Ptr(10),
					Containers: []ContainerRecreateRequestContainer{
						{
							Name: "app",
							StatusContext: &ContainerRecreateRequestContainerContext{
								ContainerID:  "docker://abc123",
								RestartCount: 3,
							},
						},
					},
					Strategy: &ContainerRecreateRequestStrategy{
						FailurePolicy:                 ContainerRecreateRequestFailurePolicyFail,
						OrderedRecreate:               true,
						ForceRecreate:                 true,
						TerminationGracePeriodSeconds: int64Ptr(30),
						UnreadyGracePeriodSeconds:     int64Ptr(5),
						MinStartedSeconds:             int32(10),
					},
				},
				Status: ContainerRecreateRequestStatus{
					Phase:          ContainerRecreateRequestRecreating,
					CompletionTime: &ts,
					Message:        "in progress",
					ContainerRecreateStates: []ContainerRecreateRequestContainerRecreateState{
						{Name: "app", Phase: ContainerRecreateRequestRecreating, IsKilled: true},
					},
				},
			},
			expected: &v1beta1.ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-crr",
					Namespace: "default",
					Labels: map[string]string{
						v1beta1.ContainerRecreateRequestPodUIDKey:   "uid-001",
						v1beta1.ContainerRecreateRequestNodeNameKey: "node-1",
						v1beta1.ContainerRecreateRequestActiveKey:   "true",
					},
					Annotations: map[string]string{
						ContainerRecreateRequestSyncContainerStatusesKey:   syncJSON,
						v1beta1.ContainerRecreateRequestUnreadyAcquiredKey: ts.UTC().Format(time.RFC3339),
					},
					Finalizers: []string{v1beta1.ContainerRecreateRequestUnreadyAcquiredKey},
				},
				Spec: v1beta1.ContainerRecreateRequestSpec{
					PodName:                 "pod-0",
					ActiveDeadlineSeconds:   int64Ptr(60),
					TTLSecondsAfterFinished: int32Ptr(10),
					Containers: []v1beta1.ContainerRecreateRequestContainer{
						{
							Name: "app",
							StatusContext: &v1beta1.ContainerRecreateRequestContainerContext{
								ContainerID:  "docker://abc123",
								RestartCount: 3,
							},
						},
					},
					Strategy: &v1beta1.ContainerRecreateRequestStrategy{
						FailurePolicy:                 v1beta1.ContainerRecreateRequestFailurePolicyFail,
						OrderedRecreate:               true,
						ForceRecreate:                 true,
						TerminationGracePeriodSeconds: int64Ptr(30),
						UnreadyGracePeriodSeconds:     int64Ptr(5),
						MinStartedSeconds:             int32(10),
					},
				},
				Status: v1beta1.ContainerRecreateRequestStatus{
					Phase:          v1beta1.ContainerRecreateRequestRecreating,
					CompletionTime: &ts,
					Message:        "in progress",
					ContainerRecreateStates: []v1beta1.ContainerRecreateRequestContainerRecreateState{
						{Name: "app", Phase: v1beta1.ContainerRecreateRequestRecreating, IsKilled: true},
					},
					ContainerStatusSnapshot: []v1beta1.ContainerRecreateRequestSyncContainerStatus{
						{Name: "app", Ready: true, RestartCount: 3, ContainerID: "docker://abc123"},
					},
					Conditions: []metav1.Condition{
						{
							Type:               v1beta1.ContainerRecreateRequestPreRecreateGraceType,
							Status:             metav1.ConditionTrue,
							LastTransitionTime: ts,
							Reason:             "PreRecreateGrace",
							Message:            "Pod has been forced to not-ready for unreadyGracePeriodSeconds drain",
						},
					},
				},
			},
		},
		{
			name: "empty annotations produce no snapshot or conditions",
			src: &ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{Name: "minimal", Namespace: "default"},
				Spec: ContainerRecreateRequestSpec{
					PodName:    "pod-0",
					Containers: []ContainerRecreateRequestContainer{{Name: "app"}},
				},
			},
			expected: &v1beta1.ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{Name: "minimal", Namespace: "default"},
				Spec: v1beta1.ContainerRecreateRequestSpec{
					PodName:    "pod-0",
					Containers: []v1beta1.ContainerRecreateRequestContainer{{Name: "app"}},
				},
				Status: v1beta1.ContainerRecreateRequestStatus{},
			},
		},
		{
			name: "malformed unready-acquired time is silently ignored",
			src: &ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{
					Name:        "bad-time",
					Namespace:   "default",
					Annotations: map[string]string{ContainerRecreateRequestUnreadyAcquiredKey: "not-a-time"},
				},
				Spec: ContainerRecreateRequestSpec{
					PodName:    "pod-0",
					Containers: []ContainerRecreateRequestContainer{{Name: "app"}},
				},
			},
			expected: &v1beta1.ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{
					Name:        "bad-time",
					Namespace:   "default",
					Annotations: map[string]string{v1beta1.ContainerRecreateRequestUnreadyAcquiredKey: "not-a-time"},
				},
				Spec: v1beta1.ContainerRecreateRequestSpec{
					PodName:    "pod-0",
					Containers: []v1beta1.ContainerRecreateRequestContainer{{Name: "app"}},
				},
				Status: v1beta1.ContainerRecreateRequestStatus{},
			},
		},
		{
			name: "malformed sync-container-statuses JSON is silently ignored",
			src: &ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{
					Name:        "bad-json",
					Namespace:   "default",
					Annotations: map[string]string{ContainerRecreateRequestSyncContainerStatusesKey: "{invalid}"},
				},
				Spec: ContainerRecreateRequestSpec{
					PodName:    "pod-0",
					Containers: []ContainerRecreateRequestContainer{{Name: "app"}},
				},
			},
			expected: &v1beta1.ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{
					Name:        "bad-json",
					Namespace:   "default",
					Annotations: map[string]string{ContainerRecreateRequestSyncContainerStatusesKey: "{invalid}"},
				},
				Spec: v1beta1.ContainerRecreateRequestSpec{
					PodName:    "pod-0",
					Containers: []v1beta1.ContainerRecreateRequestContainer{{Name: "app"}},
				},
				Status: v1beta1.ContainerRecreateRequestStatus{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := &v1beta1.ContainerRecreateRequest{}
			err := tt.src.ConvertTo(dst)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, dst)
		})
	}
}

func TestContainerRecreateRequest_ConvertFrom(t *testing.T) {
	ts := metav1.Time{Time: time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)}

	tests := []struct {
		name     string
		src      *v1beta1.ContainerRecreateRequest
		expected *ContainerRecreateRequest
	}{
		{
			name: "all v1beta1 fields populated; new-only fields are dropped",
			src: &v1beta1.ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-crr",
					Namespace: "default",
					Labels: map[string]string{
						v1beta1.ContainerRecreateRequestPodUIDKey:   "uid-001",
						v1beta1.ContainerRecreateRequestNodeNameKey: "node-1",
					},
				},
				Spec: v1beta1.ContainerRecreateRequestSpec{
					PodName:                 "pod-0",
					ActiveDeadlineSeconds:   int64Ptr(60),
					TTLSecondsAfterFinished: int32Ptr(10),
					Containers: []v1beta1.ContainerRecreateRequestContainer{
						{
							Name: "app",
							StatusContext: &v1beta1.ContainerRecreateRequestContainerContext{
								ContainerID:  "docker://abc123",
								RestartCount: 3,
							},
						},
					},
					Strategy: &v1beta1.ContainerRecreateRequestStrategy{
						FailurePolicy:     v1beta1.ContainerRecreateRequestFailurePolicyIgnore,
						OrderedRecreate:   true,
						MinStartedSeconds: 5,
					},
				},
				Status: v1beta1.ContainerRecreateRequestStatus{
					Phase:          v1beta1.ContainerRecreateRequestCompleted,
					CompletionTime: &ts,
					Message:        "done",
					ContainerRecreateStates: []v1beta1.ContainerRecreateRequestContainerRecreateState{
						{Name: "app", Phase: v1beta1.ContainerRecreateRequestSucceeded, IsKilled: true},
					},
					ContainerStatusSnapshot: []v1beta1.ContainerRecreateRequestSyncContainerStatus{
						{Name: "app", Ready: true, RestartCount: 3, ContainerID: "docker://abc123"},
					},
					Conditions: []metav1.Condition{
						{
							Type:               v1beta1.ContainerRecreateRequestPreRecreateGraceType,
							Status:             metav1.ConditionTrue,
							LastTransitionTime: ts,
							Reason:             "PreRecreateGrace",
						},
					},
				},
			},
			expected: &ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-crr",
					Namespace: "default",
					Labels: map[string]string{
						ContainerRecreateRequestPodUIDKey:   "uid-001",
						ContainerRecreateRequestNodeNameKey: "node-1",
					},
					Annotations: map[string]string{
						ContainerRecreateRequestSyncContainerStatusesKey: `[{"name":"app","ready":true,"restartCount":3,"containerID":"docker://abc123"}]`,
						ContainerRecreateRequestUnreadyAcquiredKey:       ts.UTC().Format(time.RFC3339),
					},
				},
				Spec: ContainerRecreateRequestSpec{
					PodName:                 "pod-0",
					ActiveDeadlineSeconds:   int64Ptr(60),
					TTLSecondsAfterFinished: int32Ptr(10),
					Containers: []ContainerRecreateRequestContainer{
						{
							Name: "app",
							StatusContext: &ContainerRecreateRequestContainerContext{
								ContainerID:  "docker://abc123",
								RestartCount: 3,
							},
						},
					},
					Strategy: &ContainerRecreateRequestStrategy{
						FailurePolicy:     ContainerRecreateRequestFailurePolicyIgnore,
						OrderedRecreate:   true,
						MinStartedSeconds: 5,
					},
				},
				Status: ContainerRecreateRequestStatus{
					Phase:          ContainerRecreateRequestCompleted,
					CompletionTime: &ts,
					Message:        "done",
					ContainerRecreateStates: []ContainerRecreateRequestContainerRecreateState{
						{Name: "app", Phase: ContainerRecreateRequestSucceeded, IsKilled: true},
					},
				},
			},
		},
		{
			name: "minimal v1beta1 object converts cleanly",
			src: &v1beta1.ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{Name: "min", Namespace: "default"},
				Spec: v1beta1.ContainerRecreateRequestSpec{
					PodName:    "pod-0",
					Containers: []v1beta1.ContainerRecreateRequestContainer{{Name: "app"}},
				},
			},
			expected: &ContainerRecreateRequest{
				ObjectMeta: metav1.ObjectMeta{Name: "min", Namespace: "default"},
				Spec: ContainerRecreateRequestSpec{
					PodName:    "pod-0",
					Containers: []ContainerRecreateRequestContainer{{Name: "app"}},
				},
				Status: ContainerRecreateRequestStatus{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := &ContainerRecreateRequest{}
			err := dst.ConvertFrom(tt.src)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, dst)
		})
	}
}

func TestContainerRecreateRequest_RoundTrip(t *testing.T) {
	syncJSON := `[{"name":"app","ready":true,"restartCount":2,"containerID":"docker://xyz"}]`
	ts := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	tsStr := ts.UTC().Format(time.RFC3339)

	original := &ContainerRecreateRequest{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "crr-rt",
			Namespace: "default",
			Labels: map[string]string{
				ContainerRecreateRequestPodUIDKey:   "uid-rt",
				ContainerRecreateRequestNodeNameKey: "node-rt",
				ContainerRecreateRequestActiveKey:   "true",
			},
			Annotations: map[string]string{
				ContainerRecreateRequestSyncContainerStatusesKey: syncJSON,
				ContainerRecreateRequestUnreadyAcquiredKey:       tsStr,
			},
		},
		Spec: ContainerRecreateRequestSpec{
			PodName:                 "pod-rt",
			ActiveDeadlineSeconds:   int64Ptr(120),
			TTLSecondsAfterFinished: int32Ptr(30),
			Containers: []ContainerRecreateRequestContainer{
				{
					Name: "app",
					StatusContext: &ContainerRecreateRequestContainerContext{
						ContainerID:  "docker://xyz",
						RestartCount: 2,
					},
				},
			},
			Strategy: &ContainerRecreateRequestStrategy{
				FailurePolicy:     ContainerRecreateRequestFailurePolicyFail,
				OrderedRecreate:   true,
				MinStartedSeconds: 10,
			},
		},
		Status: ContainerRecreateRequestStatus{
			Phase:   ContainerRecreateRequestRecreating,
			Message: "running",
			ContainerRecreateStates: []ContainerRecreateRequestContainerRecreateState{
				{Name: "app", Phase: ContainerRecreateRequestRecreating},
			},
		},
	}

	hub := &v1beta1.ContainerRecreateRequest{}
	assert.NoError(t, original.ConvertTo(hub))

	roundTripped := &ContainerRecreateRequest{}
	assert.NoError(t, roundTripped.ConvertFrom(hub))

	assert.Equal(t, original.ObjectMeta, roundTripped.ObjectMeta)
	assert.Equal(t, original.Spec, roundTripped.Spec)
	assert.Equal(t, original.Status.Phase, roundTripped.Status.Phase)
	assert.Equal(t, original.Status.Message, roundTripped.Status.Message)
	assert.Equal(t, original.Status.ContainerRecreateStates, roundTripped.Status.ContainerRecreateStates)
}

func FuzzContainerRecreateRequestConversion(f *testing.F) {
	f.Add("pod-0", "app", "docker://abc", int64(60), int32(10), true, false, "2024-06-01T10:00:00Z")
	f.Add("", "", "", int64(0), int32(0), false, false, "")
	f.Add("pod-x", "sidecar", "containerd://def456", int64(300), int32(60), true, true, "not-a-time")

	f.Fuzz(func(t *testing.T, podName, containerName, containerID string, deadlineSec int64, ttl int32, ordered, force bool, unreadyTime string) {
		src := &ContainerRecreateRequest{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "fuzz-crr",
				Namespace: "default",
				Annotations: map[string]string{
					ContainerRecreateRequestUnreadyAcquiredKey: unreadyTime,
				},
			},
			Spec: ContainerRecreateRequestSpec{
				PodName: podName,
				Containers: []ContainerRecreateRequestContainer{
					{Name: containerName, StatusContext: &ContainerRecreateRequestContainerContext{ContainerID: containerID}},
				},
				ActiveDeadlineSeconds:   &deadlineSec,
				TTLSecondsAfterFinished: &ttl,
				Strategy: &ContainerRecreateRequestStrategy{
					OrderedRecreate: ordered,
					ForceRecreate:   force,
				},
			},
		}
		hub := &v1beta1.ContainerRecreateRequest{}
		if err := src.ConvertTo(hub); err != nil {
			return
		}
		dst := &ContainerRecreateRequest{}
		if err := dst.ConvertFrom(hub); err != nil {
			return
		}
		if dst.Spec.PodName != src.Spec.PodName {
			t.Errorf("PodName mismatch: got %q want %q", dst.Spec.PodName, src.Spec.PodName)
		}
	})
}
