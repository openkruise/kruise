/*
Copyright 2022 The Kruise Authors.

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

import (
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	corevalidation "k8s.io/kubernetes/pkg/apis/core/validation"
	"k8s.io/kubernetes/pkg/features"
)

// DefaultPodValidationOptions keeps the backward-compatibility allowances that
// kruise has always applied to workload pod templates, while the feature-gated
// options follow the upstream kube-apiserver defaults (see
// k8s.io/kubernetes/pkg/api/pod.GetValidationOptionsFromPodSpecAndMeta).
func DefaultPodValidationOptions() corevalidation.PodValidationOptions {
	return corevalidation.PodValidationOptions{
		AllowInvalidPodDeletionCost:     true,
		AllowIndivisibleHugePagesValues: true,

		AllowInvalidLabelValueInSelector:                  true,
		AllowInvalidTopologySpreadConstraintLabelSelector: true,
		ResourceIsPod: false,

		AllowPodLifecycleSleepActionZeroValue:               utilfeature.DefaultFeatureGate.Enabled(features.PodLifecycleSleepActionAllowZero),
		PodLevelResourcesEnabled:                            utilfeature.DefaultFeatureGate.Enabled(features.PodLevelResources),
		InPlacePodLevelResourcesVerticalScalingEnabled:      utilfeature.DefaultFeatureGate.Enabled(features.InPlacePodLevelResourcesVerticalScaling),
		AllowSidecarResizePolicy:                            utilfeature.DefaultFeatureGate.Enabled(features.InPlacePodVerticalScaling),
		AllowMatchLabelKeysInPodTopologySpread:              utilfeature.DefaultFeatureGate.Enabled(features.MatchLabelKeysInPodTopologySpread),
		AllowMatchLabelKeysInPodTopologySpreadSelectorMerge: utilfeature.DefaultFeatureGate.Enabled(features.MatchLabelKeysInPodTopologySpreadSelectorMerge),
		AllowContainerRestartPolicyRules:                    utilfeature.DefaultFeatureGate.Enabled(features.ContainerRestartRules),
		AllowRestartAllContainers:                           utilfeature.DefaultFeatureGate.Enabled(features.RestartAllContainersOnContainerExits),
		AllowImageVolumeWithDigest:                          utilfeature.DefaultFeatureGate.Enabled(features.ImageVolumeWithDigest),
		AllowRelaxedEnvironmentVariableValidation:           utilfeature.DefaultFeatureGate.Enabled(features.RelaxedEnvironmentVariableValidation),
		AllowRelaxedDNSSearchValidation:                     utilfeature.DefaultFeatureGate.Enabled(features.RelaxedDNSSearchValidation),
		AllowEnvFilesValidation:                             utilfeature.DefaultFeatureGate.Enabled(features.EnvFiles),
		AllowUserNamespacesHostNetworkSupport:               utilfeature.DefaultFeatureGate.Enabled(features.UserNamespacesHostNetworkSupport),
		AllowOnlyRecursiveSELinuxChangePolicy:               !utilfeature.DefaultFeatureGate.Enabled(features.SELinuxMount),
		AllowTaintTolerationComparisonOperators:             utilfeature.DefaultFeatureGate.Enabled(features.TaintTolerationComparisonOperators),
	}
}
