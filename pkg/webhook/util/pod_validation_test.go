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

package util

import "testing"

func TestDefaultPodValidationOptions(t *testing.T) {
	opts := DefaultPodValidationOptions()

	if !opts.AllowInvalidPodDeletionCost {
		t.Errorf("AllowInvalidPodDeletionCost should default to true")
	}
	if !opts.AllowIndivisibleHugePagesValues {
		t.Errorf("AllowIndivisibleHugePagesValues should default to true")
	}
	if !opts.AllowInvalidLabelValueInSelector {
		t.Errorf("AllowInvalidLabelValueInSelector should default to true")
	}
	if !opts.AllowInvalidTopologySpreadConstraintLabelSelector {
		t.Errorf("AllowInvalidTopologySpreadConstraintLabelSelector should default to true")
	}
	if opts.ResourceIsPod {
		t.Errorf("ResourceIsPod should default to false for workload pod templates")
	}
}
