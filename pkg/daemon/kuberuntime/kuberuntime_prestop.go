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

package kuberuntime

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	runtimeapi "k8s.io/cri-api/pkg/apis/runtime/v1"
	"k8s.io/klog/v2"
	kubelettypes "k8s.io/kubelet/pkg/types"
	kubeletcontainer "k8s.io/kubernetes/pkg/kubelet/container"
	"k8s.io/kubernetes/pkg/kubelet/util/format"

	"github.com/openkruise/kruise/pkg/features"
	"github.com/openkruise/kruise/pkg/util"
	utilfeature "github.com/openkruise/kruise/pkg/util/feature"
)

// hookPodStatusProvider gives the kubelet handler runner the Pod IPs, which it needs to run
// HTTPGet hooks that have no explicit host. It is separate from genericRuntimeManager.GetPodStatus
// so that the sandbox is only inspected when a hook really needs the IPs.
type hookPodStatusProvider struct {
	manager *genericRuntimeManager
}

// GetPodStatus returns a status that only contains the identity and IPs of the Pod.
func (p *hookPodStatusProvider) GetPodStatus(ctx context.Context, uid types.UID, name, namespace string) (*kubeletcontainer.PodStatus, error) {
	ips, err := p.manager.getPodIPs(ctx, uid)
	if err != nil {
		return nil, err
	}
	return &kubeletcontainer.PodStatus{ID: uid, Name: name, Namespace: namespace, IPs: ips}, nil
}

// getPodIPs returns the IPs of the latest ready sandbox of the Pod, with the primary one first.
// The runtime does not report any IP for host network Pods, in which case the result is empty.
func (m *genericRuntimeManager) getPodIPs(ctx context.Context, uid types.UID) ([]string, error) {
	sandboxes, err := m.runtimeService.ListPodSandbox(ctx, &runtimeapi.PodSandboxFilter{
		State:         &runtimeapi.PodSandboxStateValue{State: runtimeapi.PodSandboxState_SANDBOX_READY},
		LabelSelector: map[string]string{kubelettypes.KubernetesPodUIDLabel: string(uid)},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list sandboxes: %w", err)
	}

	var latest *runtimeapi.PodSandbox
	for _, sandbox := range sandboxes {
		if latest == nil || sandbox.CreatedAt > latest.CreatedAt {
			latest = sandbox
		}
	}
	if latest == nil {
		return nil, fmt.Errorf("no ready sandbox found for pod uid %s", uid)
	}

	resp, err := m.runtimeService.PodSandboxStatus(ctx, latest.Id, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get status of sandbox %s: %w", latest.Id, err)
	}

	network := resp.GetStatus().GetNetwork()
	var ips []string
	if ip := network.GetIp(); ip != "" {
		ips = append(ips, ip)
	}
	for _, additional := range network.GetAdditionalIps() {
		if ip := additional.GetIp(); ip != "" {
			ips = append(ips, ip)
		}
	}
	return ips, nil
}

// runPreStopHook runs the preStop hook of the container. The kubelet handler runner rejects TCPSocket
// hooks as invalid, so they are handled here. The returned message is used for the event on failure.
func (m *genericRuntimeManager) runPreStopHook(pod *v1.Pod, containerID kubeletcontainer.ContainerID, container *v1.Container, gracePeriod int64) (string, error) {
	handler := container.Lifecycle.PreStop
	if handler.TCPSocket == nil || !utilfeature.DefaultFeatureGate.Enabled(features.TCPSocketPreStopHook) {
		return m.runner.Run(context.TODO(), containerID, pod, container, handler)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(gracePeriod)*time.Second)
	defer cancel()
	if err := m.runTCPSocketHook(ctx, pod, container, handler.TCPSocket); err != nil {
		return fmt.Sprintf("TCPSocket lifecycle hook for Container %q in Pod %q failed - error: %v", container.Name, format.Pod(pod), err), err
	}
	return "", nil
}

// runTCPSocketHook succeeds once a TCP connection to the target is established. The connection is
// closed right away without exchanging any data, the same as a TCPSocket probe.
func (m *genericRuntimeManager) runTCPSocketHook(ctx context.Context, pod *v1.Pod, container *v1.Container, action *v1.TCPSocketAction) error {
	port, err := util.ExtractPort(action.Port, *container)
	if err != nil {
		return fmt.Errorf("failed to resolve port %q: %w", action.Port.String(), err)
	}

	host := action.Host
	if host == "" {
		ips, err := m.getPodIPs(ctx, pod.UID)
		if err != nil {
			return err
		}
		if len(ips) == 0 {
			// Do not fall back to localhost, which is the node rather than the Pod for kruise-daemon.
			return fmt.Errorf("no IP reported by the sandbox, host must be set for host network Pods")
		}
		host = ips[0]
	}

	address := net.JoinHostPort(host, strconv.Itoa(port))
	klog.V(4).InfoS("Running TCPSocket preStop hook", "pod", klog.KObj(pod), "containerName", container.Name, "address", address)
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}
	if err := conn.Close(); err != nil {
		klog.V(4).ErrorS(err, "Failed to close connection of TCPSocket preStop hook", "pod", klog.KObj(pod), "address", address)
	}
	return nil
}
