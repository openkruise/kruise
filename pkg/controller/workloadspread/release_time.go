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

package workloadspread

import (
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
)

// releaseTimeStore records, for each WorkloadSpread and subset, when terminating Pods release their resources.
//
// It has to be remembered across reconciles: the deletionTimestamp is gone together with the Pod, but the Pods waiting
// for its resources still need time to be scheduled after that. The record is only kept in memory. If it is lost,
// the timeout is counted from the creation of the unschedulable Pod again.
type releaseTimeStore struct {
	// the key is the WorkloadSpread, and the value is a map[string]time.Time from subset name to release time
	store sync.Map
}

// update refreshes the release times of the WorkloadSpread by its current Pods, and returns them by subset name.
func (s *releaseTimeStore) update(key string, subsetPodMap map[string][]*corev1.Pod, now time.Time) map[string]time.Time {
	var old map[string]time.Time
	if value, ok := s.store.Load(key); ok {
		old = value.(map[string]time.Time)
	}

	releaseTimes := make(map[string]time.Time)
	for subset, pods := range subsetPodMap {
		if releaseTime := latestReleaseTime(pods); !releaseTime.IsZero() {
			releaseTimes[subset] = releaseTime
		} else if releaseTime, ok := old[subset]; ok {
			// The terminating Pods are gone, probably before the end of their grace period.
			if releaseTime.After(now) {
				releaseTime = now
			}
			releaseTimes[subset] = releaseTime
		}
	}

	if len(releaseTimes) == 0 {
		s.store.Delete(key)
	} else {
		s.store.Store(key, releaseTimes)
	}
	return releaseTimes
}

func (s *releaseTimeStore) delete(key string) {
	s.store.Delete(key)
}

// latestReleaseTime returns the latest time when the terminating Pods are expected to release their resources, or zero
// if there are no such Pods. The deletionTimestamp already includes the grace period, so a Pod that is stuck in
// terminating can not delay rescheduling forever.
func latestReleaseTime(pods []*corev1.Pod) time.Time {
	var latest time.Time
	for _, pod := range pods {
		// Pods that are not scheduled or already finished do not occupy any resources.
		if pod.DeletionTimestamp == nil || pod.Spec.NodeName == "" ||
			pod.Status.Phase == corev1.PodSucceeded || pod.Status.Phase == corev1.PodFailed {
			continue
		}
		if pod.DeletionTimestamp.After(latest) {
			latest = pod.DeletionTimestamp.Time
		}
	}
	return latest
}
