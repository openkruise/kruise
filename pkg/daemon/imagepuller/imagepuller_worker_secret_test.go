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

package imagepuller

import (
	"context"
	"testing"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/record"

	appsv1beta1 "github.com/openkruise/kruise/apis/apps/v1beta1"
	daemonutil "github.com/openkruise/kruise/pkg/daemon/util"
)

func TestSecretSourceNamespace(t *testing.T) {
	testCases := []struct {
		name        string
		annotations map[string]string
		namespace   string
		expect      string
	}{
		{
			name:        "synced secret with source namespace",
			annotations: map[string]string{daemonutil.SecretAnnotationSourceSecretKey: "ns-a/regcred"},
			namespace:   "kruise-daemon-config",
			expect:      "ns-a",
		},
		{
			name:        "source key without namespace",
			annotations: map[string]string{daemonutil.SecretAnnotationSourceSecretKey: "regcred"},
			namespace:   "kruise-daemon-config",
			expect:      "kruise-daemon-config",
		},
		{
			name:        "malformed source key",
			annotations: map[string]string{daemonutil.SecretAnnotationSourceSecretKey: "a/b/c"},
			namespace:   "kruise-daemon-config",
			expect:      "kruise-daemon-config",
		},
		{
			name:        "empty source key",
			annotations: map[string]string{daemonutil.SecretAnnotationSourceSecretKey: ""},
			namespace:   "kruise-daemon-config",
			expect:      "kruise-daemon-config",
		},
		{
			name:      "no annotation",
			namespace: "kruise-daemon-config",
			expect:    "kruise-daemon-config",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			secret := v1.Secret{
				ObjectMeta: metav1.ObjectMeta{
					Namespace:   tc.namespace,
					Name:        "regcred",
					Annotations: tc.annotations,
				},
			}
			if got := secretSourceNamespace(secret); got != tc.expect {
				t.Errorf("expect source namespace %q, but got %q", tc.expect, got)
			}
		})
	}
}

func TestFilterSecretsForTag(t *testing.T) {
	synced := func(name, sourceNS string) v1.Secret {
		s := v1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: "kruise-daemon-config",
				Name:      name,
			},
		}
		if sourceNS != "" {
			s.Annotations = map[string]string{daemonutil.SecretAnnotationSourceSecretKey: sourceNS + "/regcred"}
		}
		return s
	}
	copyA := synced("copy-a", "ns-a")
	copyB := synced("copy-b", "ns-b")
	local := synced("local", "")
	secrets := []v1.Secret{copyA, copyB, local}

	owner := func(namespaces ...string) []v1.ObjectReference {
		var refs []v1.ObjectReference
		for _, ns := range namespaces {
			refs = append(refs, v1.ObjectReference{Namespace: ns, Name: "job"})
		}
		return refs
	}

	testCases := []struct {
		name   string
		owners []v1.ObjectReference
		expect []string
	}{
		{name: "owner in ns-a gets only ns-a secret", owners: owner("ns-a"), expect: []string{"copy-a"}},
		{name: "owner in ns-b gets only ns-b secret", owners: owner("ns-b"), expect: []string{"copy-b"}},
		{name: "owners in both namespaces get both secrets", owners: owner("ns-a", "ns-b"), expect: []string{"copy-a", "copy-b"}},
		{name: "no owner gets no secret", owners: nil, expect: nil},
		{name: "unrelated namespace gets no secret", owners: owner("ns-c"), expect: nil},
		{name: "kruise-daemon-config owner gets local secret", owners: owner("kruise-daemon-config"), expect: []string{"local"}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tagSpec := appsv1beta1.ImageTagSpec{Tag: "v1", OwnerReferences: tc.owners}
			got := filterSecretsForTag(secrets, tagSpec)
			if len(got) != len(tc.expect) {
				t.Fatalf("expect %v secrets, but got %d", tc.expect, len(got))
			}
			for i, s := range got {
				if s.Name != tc.expect[i] {
					t.Errorf("expect secret %q at %d, but got %q", tc.expect[i], i, s.Name)
				}
			}
		})
	}
}

type mapSecretManager struct {
	secrets map[string]v1.Secret
}

func (m *mapSecretManager) GetSecrets(refs []appsv1beta1.ReferenceObject) ([]v1.Secret, error) {
	var ret []v1.Secret
	for _, ref := range refs {
		if s, ok := m.secrets[ref.Namespace+"/"+ref.Name]; ok {
			ret = append(ret, s)
		}
	}
	return ret, nil
}

func secretNames(secrets []v1.Secret) []string {
	var names []string
	for _, s := range secrets {
		names = append(names, s.Name)
	}
	return names
}

func equalNames(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func waitPullsFinished(rt *fakeRuntime) {
	time.Sleep(time.Second)
	infos, _ := rt.ListImages(context.Background())
	for _, info := range infos {
		rt.increaseProgress(info.ID, 100)
	}
	time.Sleep(2 * time.Second)
}

func TestWorkerPoolSyncFiltersSecretsPerTag(t *testing.T) {
	rt := &fakeRuntime{images: make(map[string]*imageStatus)}
	sm := &mapSecretManager{secrets: map[string]v1.Secret{
		"kruise-daemon-config/copy-a": {
			ObjectMeta: metav1.ObjectMeta{
				Namespace:   "kruise-daemon-config",
				Name:        "copy-a",
				Annotations: map[string]string{daemonutil.SecretAnnotationSourceSecretKey: "ns-a/regcred"},
			},
		},
		"kruise-daemon-config/copy-b": {
			ObjectMeta: metav1.ObjectMeta{
				Namespace:   "kruise-daemon-config",
				Name:        "copy-b",
				Annotations: map[string]string{daemonutil.SecretAnnotationSourceSecretKey: "ns-b/regcred"},
			},
		},
		"kruise-daemon-config/local": {
			ObjectMeta: metav1.ObjectMeta{Namespace: "kruise-daemon-config", Name: "local"},
		},
	}}
	pool := newRealWorkerPool("victim/app", rt, sm, record.NewFakeRecorder(100))
	defer func() {
		waitPullsFinished(rt)
		pool.Stop()
		rt.clean()
	}()

	spec := &appsv1beta1.ImageSpec{
		PullSecrets: []appsv1beta1.ReferenceObject{
			{Namespace: "kruise-daemon-config", Name: "copy-a"},
			{Namespace: "kruise-daemon-config", Name: "copy-b"},
			{Namespace: "kruise-daemon-config", Name: "local"},
		},
		Tags: []appsv1beta1.ImageTagSpec{
			{Tag: "v1", Version: 1, OwnerReferences: []v1.ObjectReference{{Namespace: "ns-a", Name: "prewarm"}}},
			{Tag: "internal", Version: 1, OwnerReferences: []v1.ObjectReference{{Namespace: "ns-b", Name: "job"}}},
			{Tag: "sha256:abc", Version: 1, OwnerReferences: []v1.ObjectReference{{Namespace: "ns-a", Name: "digest-job"}}},
			{Tag: "orphan", Version: 1},
			{Tag: "admin", Version: 1, OwnerReferences: []v1.ObjectReference{{Namespace: "kruise-daemon-config", Name: "admin-job"}}},
		},
	}
	if err := pool.Sync(spec, nil, nil); err != nil {
		t.Fatalf("unexpected sync error: %v", err)
	}

	expect := map[string][]string{
		"v1":         {"copy-a"},
		"internal":   {"copy-b"},
		"sha256:abc": {"copy-a"},
		"orphan":     nil,
		"admin":      {"local"},
	}
	pool.Lock()
	for tag, want := range expect {
		worker, ok := pool.pullWorkers[tag]
		if !ok {
			pool.Unlock()
			t.Fatalf("expect worker for tag %q", tag)
		}
		if got := secretNames(worker.secrets); !equalNames(got, want) {
			t.Errorf("tag %q: expect secrets %v, but got %v", tag, want, got)
		}
	}
	pool.Unlock()
}

func TestWorkerPoolSyncVersionBumpRefreshesSecrets(t *testing.T) {
	rt := &fakeRuntime{images: make(map[string]*imageStatus)}
	sm := &mapSecretManager{secrets: map[string]v1.Secret{
		"kruise-daemon-config/copy-a": {
			ObjectMeta: metav1.ObjectMeta{
				Namespace:   "kruise-daemon-config",
				Name:        "copy-a",
				Annotations: map[string]string{daemonutil.SecretAnnotationSourceSecretKey: "ns-a/regcred"},
			},
		},
	}}
	pool := newRealWorkerPool("victim/app", rt, sm, record.NewFakeRecorder(100))
	defer func() {
		waitPullsFinished(rt)
		pool.Stop()
		rt.clean()
	}()

	spec := &appsv1beta1.ImageSpec{
		Tags: []appsv1beta1.ImageTagSpec{
			{Tag: "latest", Version: 1, OwnerReferences: []v1.ObjectReference{{Namespace: "ns-a", Name: "job"}}},
		},
	}
	if err := pool.Sync(spec, nil, nil); err != nil {
		t.Fatalf("unexpected sync error: %v", err)
	}
	workerSecrets := func(tag string) []string {
		pool.Lock()
		defer pool.Unlock()
		return secretNames(pool.pullWorkers[tag].secrets)
	}
	if got := workerSecrets("latest"); len(got) != 0 {
		t.Fatalf("expect no secret before the owner references one, but got %v", got)
	}
	waitPullsFinished(rt)

	spec.PullSecrets = []appsv1beta1.ReferenceObject{{Namespace: "kruise-daemon-config", Name: "copy-a"}}
	spec.Tags[0].Version = 2
	if err := pool.Sync(spec, nil, nil); err != nil {
		t.Fatalf("unexpected sync error: %v", err)
	}
	if got := workerSecrets("latest"); !equalNames(got, []string{"copy-a"}) {
		t.Errorf("expect secrets [copy-a] after version bump, but got %v", got)
	}
}
