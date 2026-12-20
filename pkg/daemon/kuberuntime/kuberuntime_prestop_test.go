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
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/tools/record"
	runtimeapi "k8s.io/cri-api/pkg/apis/runtime/v1"
	criapitesting "k8s.io/cri-api/pkg/apis/testing"
	kubelettypes "k8s.io/kubelet/pkg/types"
	_ "k8s.io/kubernetes/pkg/apis/core/install" // register core types in legacyscheme, which is used to build event references
	kubeletcontainer "k8s.io/kubernetes/pkg/kubelet/container"
	"k8s.io/kubernetes/pkg/kubelet/events"
	"k8s.io/utils/ptr"

	"github.com/openkruise/kruise/pkg/features"
	utilfeature "github.com/openkruise/kruise/pkg/util/feature"
)

const (
	testPodUID      = "pod-uid"
	testContainerID = "container-id"
)

func newTestSandbox(id, podUID string, state runtimeapi.PodSandboxState, createdAt int64, network *runtimeapi.PodSandboxNetworkStatus) *criapitesting.FakePodSandbox {
	return &criapitesting.FakePodSandbox{PodSandboxStatus: runtimeapi.PodSandboxStatus{
		Id:        id,
		State:     state,
		CreatedAt: createdAt,
		Network:   network,
		Labels:    map[string]string{kubelettypes.KubernetesPodUIDLabel: podUID},
	}}
}

func newTestRuntime(sandboxes ...*criapitesting.FakePodSandbox) (Runtime, *criapitesting.FakeRuntimeService, *record.FakeRecorder) {
	service := criapitesting.NewFakeRuntimeService()
	service.SetFakeSandboxes(sandboxes)
	service.SetFakeContainers([]*criapitesting.FakeContainer{{
		ContainerStatus: runtimeapi.ContainerStatus{Id: testContainerID, State: runtimeapi.ContainerState_CONTAINER_RUNNING},
	}})
	recorder := record.NewFakeRecorder(10)
	return NewGenericRuntime("containerd", service, recorder, &http.Client{}), service, recorder
}

func newTestPod(preStop *v1.LifecycleHandler, ports ...v1.ContainerPort) *v1.Pod {
	return &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "pod", UID: testPodUID},
		Spec: v1.PodSpec{
			TerminationGracePeriodSeconds: ptr.To[int64](10),
			Containers: []v1.Container{{
				Name:      "app",
				Ports:     ports,
				Lifecycle: &v1.Lifecycle{PreStop: preStop},
			}},
		},
	}
}

// listenTCP starts a TCP server and returns its port and a channel that gets a value for each connection.
func listenTCP(t *testing.T) (int, <-chan struct{}) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	accepted := make(chan struct{}, 10)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
			accepted <- struct{}{}
		}
	}()
	return listener.Addr().(*net.TCPAddr).Port, accepted
}

// failedHookEvents returns all recorded events about failed preStop hooks.
func failedHookEvents(recorder *record.FakeRecorder) []string {
	var failed []string
	for {
		select {
		case event := <-recorder.Events:
			if strings.Contains(event, events.FailedPreStopHook) {
				failed = append(failed, event)
			}
		default:
			return failed
		}
	}
}

func TestKillContainerWithTCPSocketPreStop(t *testing.T) {
	port, accepted := listenTCP(t)

	closed, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	closedPort := closed.Addr().(*net.TCPAddr).Port
	require.NoError(t, closed.Close())

	podNetwork := &runtimeapi.PodSandboxNetworkStatus{Ip: "127.0.0.1"}
	tests := []struct {
		name         string
		gateDisabled bool
		noSandbox    bool
		network      *runtimeapi.PodSandboxNetworkStatus
		action       v1.TCPSocketAction
		ports        []v1.ContainerPort
		expectedErr  string
	}{
		{
			name:    "connects to the pod IP by default",
			network: podNetwork,
			action:  v1.TCPSocketAction{Port: intstr.FromInt32(int32(port))},
		},
		{
			name:    "resolves a named port",
			network: podNetwork,
			action:  v1.TCPSocketAction{Port: intstr.FromString("shutdown")},
			ports:   []v1.ContainerPort{{Name: "shutdown", ContainerPort: int32(port)}},
		},
		{
			name:   "explicit host does not need the pod IP",
			action: v1.TCPSocketAction{Host: "127.0.0.1", Port: intstr.FromInt32(int32(port))},
		},
		{
			name:        "unknown named port",
			network:     podNetwork,
			action:      v1.TCPSocketAction{Port: intstr.FromString("shutdown")},
			expectedErr: `failed to resolve port "shutdown"`,
		},
		{
			name:        "does not fall back to localhost without a pod IP",
			network:     &runtimeapi.PodSandboxNetworkStatus{},
			action:      v1.TCPSocketAction{Port: intstr.FromInt32(int32(port))},
			expectedErr: "no IP reported by the sandbox",
		},
		{
			name:        "no ready sandbox",
			noSandbox:   true,
			action:      v1.TCPSocketAction{Port: intstr.FromInt32(int32(port))},
			expectedErr: "no ready sandbox found",
		},
		{
			name:        "connection refused",
			network:     podNetwork,
			action:      v1.TCPSocketAction{Port: intstr.FromInt32(int32(closedPort))},
			expectedErr: strconv.Itoa(closedPort),
		},
		{
			name:         "not executed when the feature gate is disabled",
			gateDisabled: true,
			network:      podNetwork,
			action:       v1.TCPSocketAction{Port: intstr.FromInt32(int32(port))},
			expectedErr:  "Cannot run handler",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer utilfeature.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.TCPSocketPreStopHook, !tt.gateDisabled)()

			var sandboxes []*criapitesting.FakePodSandbox
			if !tt.noSandbox {
				sandboxes = append(sandboxes, newTestSandbox("sandbox", testPodUID, runtimeapi.PodSandboxState_SANDBOX_READY, 1, tt.network))
			}
			runtime, service, recorder := newTestRuntime(sandboxes...)
			pod := newTestPod(&v1.LifecycleHandler{TCPSocket: &tt.action}, tt.ports...)
			err := runtime.KillContainer(pod, kubeletcontainer.ContainerID{Type: "containerd", ID: testContainerID}, "app", "", nil)
			require.NoError(t, err)
			// The container must be stopped no matter whether the hook succeeds.
			assert.Contains(t, service.GetCalls(), "StopContainer")

			failed := failedHookEvents(recorder)
			if tt.expectedErr != "" {
				require.Len(t, failed, 1)
				assert.Contains(t, failed[0], tt.expectedErr)
				assert.Empty(t, accepted)
				return
			}
			assert.Empty(t, failed)
			select {
			case <-accepted:
			case <-time.After(5 * time.Second):
				t.Fatal("expected the preStop hook to connect to the server")
			}
		})
	}
}

func TestKillContainerWithHTTPGetPreStopOnPodIP(t *testing.T) {
	requests := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
	}))
	defer server.Close()
	port := server.Listener.Addr().(*net.TCPAddr).Port

	runtime, _, recorder := newTestRuntime(newTestSandbox("sandbox", testPodUID, runtimeapi.PodSandboxState_SANDBOX_READY, 1,
		&runtimeapi.PodSandboxNetworkStatus{Ip: "127.0.0.1"}))
	pod := newTestPod(&v1.LifecycleHandler{HTTPGet: &v1.HTTPGetAction{Path: "/stop", Port: intstr.FromInt32(int32(port)), Scheme: v1.URISchemeHTTP}})
	err := runtime.KillContainer(pod, kubeletcontainer.ContainerID{Type: "containerd", ID: testContainerID}, "app", "", nil)
	require.NoError(t, err)

	assert.Empty(t, failedHookEvents(recorder))
	select {
	case path := <-requests:
		assert.Equal(t, "/stop", path)
	default:
		t.Fatal("expected the preStop hook to send a request to the pod IP")
	}
}

func TestKillContainerWithHTTPGetPreStopWithoutSandbox(t *testing.T) {
	runtime, service, recorder := newTestRuntime()
	pod := newTestPod(&v1.LifecycleHandler{HTTPGet: &v1.HTTPGetAction{Path: "/stop", Port: intstr.FromInt32(8080)}})
	err := runtime.KillContainer(pod, kubeletcontainer.ContainerID{Type: "containerd", ID: testContainerID}, "app", "", nil)
	require.NoError(t, err)

	// the container must be stopped even though the pod IP can not be found
	assert.Contains(t, service.GetCalls(), "StopContainer")
	failed := failedHookEvents(recorder)
	require.Len(t, failed, 1)
	assert.Contains(t, failed[0], "no ready sandbox found")
}

func TestGetPodIPs(t *testing.T) {
	ready, notReady := runtimeapi.PodSandboxState_SANDBOX_READY, runtimeapi.PodSandboxState_SANDBOX_NOTREADY
	network := func(ip string, additional ...string) *runtimeapi.PodSandboxNetworkStatus {
		status := &runtimeapi.PodSandboxNetworkStatus{Ip: ip}
		for _, a := range additional {
			status.AdditionalIps = append(status.AdditionalIps, &runtimeapi.PodIP{Ip: a})
		}
		return status
	}

	tests := []struct {
		name        string
		sandboxes   []*criapitesting.FakePodSandbox
		injectErr   string
		expected    []string
		expectError bool
	}{
		{
			name: "dual stack, ignores other pods and sandboxes that are not ready",
			sandboxes: []*criapitesting.FakePodSandbox{
				newTestSandbox("current", testPodUID, ready, 2, network("10.0.0.2", "fd00::2")),
				newTestSandbox("exited", testPodUID, notReady, 3, network("10.0.0.3")),
				newTestSandbox("other", "other-uid", ready, 4, network("10.0.0.4")),
			},
			expected: []string{"10.0.0.2", "fd00::2"},
		},
		{
			name: "uses the latest ready sandbox",
			sandboxes: []*criapitesting.FakePodSandbox{
				newTestSandbox("old", testPodUID, ready, 1, network("10.0.0.1")),
				newTestSandbox("new", testPodUID, ready, 2, network("10.0.0.2")),
			},
			expected: []string{"10.0.0.2"},
		},
		{
			name:      "host network",
			sandboxes: []*criapitesting.FakePodSandbox{newTestSandbox("sandbox", testPodUID, ready, 1, nil)},
		},
		{
			name:        "no sandbox",
			expectError: true,
		},
		{
			name:        "list error",
			injectErr:   "ListPodSandbox",
			expectError: true,
		},
		{
			name:        "status error",
			sandboxes:   []*criapitesting.FakePodSandbox{newTestSandbox("sandbox", testPodUID, ready, 1, network("10.0.0.1"))},
			injectErr:   "PodSandboxStatus",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runtime, service, _ := newTestRuntime(tt.sandboxes...)
			if tt.injectErr != "" {
				service.InjectError(tt.injectErr, fmt.Errorf("injected"))
			}
			ips, err := runtime.(*genericRuntimeManager).getPodIPs(context.TODO(), types.UID(testPodUID))
			assert.Equal(t, tt.expectError, err != nil, "unexpected error: %v", err)
			assert.Equal(t, tt.expected, ips)
		})
	}
}
