/*
Copyright 2021 The Kruise Authors.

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
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2"

	appsv1beta1 "github.com/openkruise/kruise/apis/apps/v1beta1"
	"github.com/openkruise/kruise/pkg/controller/util"
	wsutil "github.com/openkruise/kruise/pkg/webhook/workloadspread/validating"
)

// rescheduleSubset will delete some unschedulable Pods that still in pending status. Some subsets have no
// sufficient resource can lead to some Pods scheduled failed. WorkloadSpread has multiple subset, so these
// unschedulable Pods should be rescheduled to other subsets.
// Controller will mark the subset contains unschedulable Pods to unschedulable status and Webhook cannot inject
// Pod into this subset by check subset's status. The unschedulable subset' status can be kept for 5 minutes and then
// should be recovered schedulable status to try scheduling Pods again.
// TODO optimize the unschedulable duration of subset.
// releaseTime is when terminating Pods release the resources of this subset, zero if it is unknown.
// return one parameters - unschedulable Pods belongs to this subset.
func (r *ReconcileWorkloadSpread) rescheduleSubset(ws *appsv1beta1.WorkloadSpread,
	pods []*corev1.Pod, releaseTime time.Time,
	subsetStatus, oldSubsetStatus *appsv1beta1.WorkloadSpreadSubsetStatus) []*corev1.Pod {
	scheduleFailedPods := make([]*corev1.Pod, 0)
	for i := range pods {
		if PodUnscheduledTimeout(ws, pods[i], releaseTime) {
			scheduleFailedPods = append(scheduleFailedPods, pods[i])
		}
	}
	unschedulable := len(scheduleFailedPods) > 0
	if unschedulable {
		klog.V(3).InfoS("Subset of WorkloadSpread is unschedulable", "subsetName", subsetStatus.Name, "workloadSpread", klog.KObj(ws))
	}

	oldCondition := GetWorkloadSpreadSubsetCondition(oldSubsetStatus, appsv1beta1.SubsetSchedulable)
	if oldCondition == nil {
		if unschedulable {
			setWorkloadSpreadSubsetCondition(subsetStatus, NewWorkloadSpreadSubsetCondition(appsv1beta1.SubsetSchedulable, metav1.ConditionFalse, "PodUnschedulable", ""))
		} else {
			setWorkloadSpreadSubsetCondition(subsetStatus, NewWorkloadSpreadSubsetCondition(appsv1beta1.SubsetSchedulable, metav1.ConditionTrue, "Sufficient", ""))
		}
		return scheduleFailedPods
	}

	// copy old condition to avoid unnecessary update.
	oldCopy := *oldCondition
	setWorkloadSpreadSubsetCondition(subsetStatus, &oldCopy)
	if unschedulable {
		setWorkloadSpreadSubsetCondition(subsetStatus, NewWorkloadSpreadSubsetCondition(appsv1beta1.SubsetSchedulable, metav1.ConditionFalse, "PodUnschedulable", ""))
	} else {
		// consider to recover
		if oldCondition.Status == metav1.ConditionFalse {
			expectReschedule := oldCondition.LastTransitionTime.Add(wsutil.MaxScheduledFailedDuration)
			currentTime := time.Now()
			// the duration of unschedule status more than 5 minutes, recover to schedulable.
			if expectReschedule.Before(currentTime) {
				r.recorder.Eventf(ws, corev1.EventTypeNormal,
					"RecoverSchedulable", "Subset %s of WorkloadSpread %s/%s is recovered from unschedulable to schedulable",
					subsetStatus.Name, ws.Namespace, ws.Name)
				setWorkloadSpreadSubsetCondition(subsetStatus, NewWorkloadSpreadSubsetCondition(appsv1beta1.SubsetSchedulable, metav1.ConditionTrue, "Sufficient", ""))
			} else {
				// less 5 minutes, keep unschedulable.
				durationStore.Push(getWorkloadSpreadKey(ws), expectReschedule.Sub(currentTime))
			}
		}
	}

	return scheduleFailedPods
}

func (r *ReconcileWorkloadSpread) cleanupUnscheduledPods(ws *appsv1beta1.WorkloadSpread,
	scheduleFailedPodsMap map[string][]*corev1.Pod) error {
	for subsetName, pods := range scheduleFailedPodsMap {
		if err := r.deletePodsForSubset(ws, pods, subsetName); err != nil {
			return err
		}
	}
	return nil
}

func (r *ReconcileWorkloadSpread) deletePodsForSubset(ws *appsv1beta1.WorkloadSpread,
	pods []*corev1.Pod, subsetName string) error {
	for _, pod := range pods {
		if err := r.Client.Delete(context.TODO(), pod); err != nil {
			r.recorder.Eventf(ws, corev1.EventTypeWarning,
				"DeletePodFailed",
				"Failed to delete unschedulabe Pod %s/%s in Subset %s of WorkloadSpread %s/%s",
				pod.Namespace, pod.Name, subsetName, ws.Namespace, ws.Name)
			return err
		}
		klog.V(3).InfoS("WorkloadSpread deleted unschedulabe Pod in Subset successfully", "workloadSpread", klog.KObj(ws), "pod", klog.KObj(pod), "subsetName", subsetName)
	}
	return nil
}

// PodUnscheduledTimeout return true when Pod was scheduled failed and timeout.
// The timeout is counted from the creation of the Pod, or from releaseTime if that is later.
func PodUnscheduledTimeout(ws *appsv1beta1.WorkloadSpread, pod *corev1.Pod, releaseTime time.Time) bool {
	timeout := time.Second * time.Duration(*ws.Spec.ScheduleStrategy.Adaptive.RescheduleCriticalSeconds)
	if releaseTime.After(pod.CreationTimestamp.Time) {
		timeout += releaseTime.Sub(pod.CreationTimestamp.Time)
	}
	timeouted, nextCheckAfter := util.GetTimeBeforePendingTimeout(pod, timeout, time.Now())
	if nextCheckAfter > 0 {
		durationStore.Push(getWorkloadSpreadKey(ws), nextCheckAfter)
	}
	return timeouted
}
