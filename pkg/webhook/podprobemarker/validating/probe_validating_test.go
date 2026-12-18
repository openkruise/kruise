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

package validating

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/openkruise/kruise/apis/apps/pub"
	appsv1alpha1 "github.com/openkruise/kruise/apis/apps/v1alpha1"
	"github.com/openkruise/kruise/pkg/util"
)

func init() {
	scheme = runtime.NewScheme()
	utilruntime.Must(appsv1alpha1.AddToScheme(scheme))
}

var (
	scheme *runtime.Scheme

	ppmDemo = appsv1alpha1.PodProbeMarker{
		ObjectMeta: metav1.ObjectMeta{
			Name: "ppm-test",
		},
		Spec: appsv1alpha1.PodProbeMarkerSpec{
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app": "test",
				},
			},
			Probes: []appsv1alpha1.PodContainerProbe{
				{
					Name:          "healthy",
					ContainerName: "main",
					Probe: appsv1alpha1.ContainerProbeSpec{
						Probe: corev1.Probe{
							ProbeHandler: corev1.ProbeHandler{
								Exec: &corev1.ExecAction{
									Command: []string{"/bin/sh", "-c", "/healthy.sh"},
								},
							},
						},
					},
					PodConditionType: "game.kruise.io/healthy",
					MarkerPolicy: []appsv1alpha1.ProbeMarkerPolicy{
						{
							State: appsv1alpha1.ProbeSucceeded,
							Annotations: map[string]string{
								"controller.kubernetes.io/pod-deletion-cost": "10",
							},
							Labels: map[string]string{
								"server-healthy": "true",
							},
						},
						{
							State: appsv1alpha1.ProbeFailed,
							Annotations: map[string]string{
								"controller.kubernetes.io/pod-deletion-cost": "-10",
							},
							Labels: map[string]string{
								"server-healthy": "false",
							},
						},
					},
				},
			},
		},
	}
)

func TestValidatingPodProbeMarker(t *testing.T) {
	cases := []struct {
		name          string
		getPpm        func() *appsv1alpha1.PodProbeMarker
		expectErrList int
	}{
		{
			name: "test1, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Selector = nil
				return ppm
			},
			expectErrList: 1,
		},
		{
			name: "test2, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes = nil
				return ppm
			},
			expectErrList: 1,
		},
		{
			name: "test3, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes = append(ppm.Spec.Probes, appsv1alpha1.PodContainerProbe{
					Name:          "healthy",
					ContainerName: "other",
				})
				return ppm
			},
			expectErrList: 1,
		},
		{
			name: "test4, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes = append(ppm.Spec.Probes, appsv1alpha1.PodContainerProbe{
					Name:          "check",
					ContainerName: "other",
					Probe: appsv1alpha1.ContainerProbeSpec{
						Probe: corev1.Probe{
							ProbeHandler: corev1.ProbeHandler{
								HTTPGet: &corev1.HTTPGetAction{
									Path:   "/index.html",
									Scheme: corev1.URISchemeHTTP,
									Port:   intstr.FromInt(80),
								},
							},
						},
					},
					PodConditionType: "game.kruise.io/check",
				})
				return ppm
			},
			expectErrList: 0,
		},
		{
			name: "test5, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes = append(ppm.Spec.Probes, appsv1alpha1.PodContainerProbe{
					Name:          "check",
					ContainerName: "other",
					Probe: appsv1alpha1.ContainerProbeSpec{
						Probe: corev1.Probe{
							ProbeHandler: corev1.ProbeHandler{
								Exec: &corev1.ExecAction{},
							},
						},
					},
					PodConditionType: "game.kruise.io/check",
				})
				return ppm
			},
			expectErrList: 1,
		},
		{
			name: "test6, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].MarkerPolicy = []appsv1alpha1.ProbeMarkerPolicy{
					{
						State: appsv1alpha1.ProbeUnknown,
						Annotations: map[string]string{
							"controller.kubernetes.io/pod-deletion-cost": "10",
						},
						Labels: map[string]string{
							"server-healthy": "true",
						},
					},
				}
				return ppm
			},
			expectErrList: 1,
		},
		{
			name: "test7, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].MarkerPolicy = []appsv1alpha1.ProbeMarkerPolicy{
					{
						State: appsv1alpha1.ProbeSucceeded,
						Annotations: map[string]string{
							"controller.kubernetes.io/pod-deletion-cost": "10",
						},
						Labels: map[string]string{
							"server-/$healthy": "true",
						},
					},
				}
				return ppm
			},
			expectErrList: 2,
		},
		{
			name: "test8, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].Name = string(corev1.PodInitialized)
				return ppm
			},
			expectErrList: 1,
		},
		{
			name: "test9, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].PodConditionType = "#5invalid"
				return ppm
			},
			expectErrList: 1,
		},
		{
			name: "test10, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].Name = ""
				return ppm
			},
			expectErrList: 1,
		},
		{
			name: "test11, invalid ppm",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].ContainerName = ""
				return ppm
			},
			expectErrList: 1,
		},
		{
			name: "test12, httpGet Host header is rejected (SSRF)",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes = append(ppm.Spec.Probes, appsv1alpha1.PodContainerProbe{
					Name:          "check",
					ContainerName: "other",
					Probe: appsv1alpha1.ContainerProbeSpec{
						Probe: corev1.Probe{
							ProbeHandler: corev1.ProbeHandler{
								HTTPGet: &corev1.HTTPGetAction{
									Path:   "/index.html",
									Scheme: corev1.URISchemeHTTP,
									Port:   intstr.FromInt(80),
									HTTPHeaders: []corev1.HTTPHeader{
										{Name: "host", Value: "169.254.169.254"},
									},
								},
							},
						},
					},
					PodConditionType: "game.kruise.io/check",
				})
				return ppm
			},
			expectErrList: 1,
		},
	}

	decoder := admission.NewDecoder(scheme)
	perHandler := PodProbeMarkerCreateUpdateHandler{
		Decoder: decoder,
	}
	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			errList := perHandler.validatingPodProbeMarkerFn(cs.getPpm(), nil)
			if len(errList) != cs.expectErrList {
				t.Fatalf("expect errList(%d) but get(%d) error: %s", cs.expectErrList, len(errList), errList.ToAggregate().Error())
			}
		})
	}
}

func TestValidateHandler(t *testing.T) {
	successCases := []corev1.ProbeHandler{
		{Exec: &corev1.ExecAction{Command: []string{"echo"}}},
		{TCPSocket: &corev1.TCPSocketAction{
			Port: intstr.IntOrString{Type: intstr.Int, IntVal: int32(8000)},
		}},
		{TCPSocket: &corev1.TCPSocketAction{
			Port: intstr.IntOrString{Type: intstr.String, StrVal: "container-port"},
		}},
	}
	for _, h := range successCases {
		if errs := validateHandler(&h, field.NewPath("field")); len(errs) != 0 {
			t.Errorf("expected success: %v", errs)
		}
	}

	errorCases := []corev1.ProbeHandler{
		{},
		{Exec: &corev1.ExecAction{Command: []string{}}},
		{TCPSocket: &corev1.TCPSocketAction{
			Port: intstr.IntOrString{Type: intstr.String, StrVal: "container-port-v2"},
		}},
		{TCPSocket: &corev1.TCPSocketAction{
			Port: intstr.IntOrString{Type: intstr.Int, IntVal: -1},
		}},
		{HTTPGet: &corev1.HTTPGetAction{Path: "", Port: intstr.FromInt(0), Host: ""}},
		{HTTPGet: &corev1.HTTPGetAction{Path: "/foo", Port: intstr.FromInt(65536), Host: "host"}},
		{HTTPGet: &corev1.HTTPGetAction{Path: "", Port: intstr.FromString(""), Host: ""}},
		{
			Exec: &corev1.ExecAction{Command: []string{}},
			TCPSocket: &corev1.TCPSocketAction{
				Port: intstr.IntOrString{Type: intstr.String, StrVal: "container-port-v2"},
			},
		},
		{
			Exec:    &corev1.ExecAction{Command: []string{}},
			HTTPGet: &corev1.HTTPGetAction{Path: "", Port: intstr.FromString(""), Host: ""},
		},
		{
			TCPSocket: &corev1.TCPSocketAction{
				Port: intstr.IntOrString{Type: intstr.String, StrVal: "container-port-v2"},
			},
			HTTPGet: &corev1.HTTPGetAction{Path: "", Port: intstr.FromString(""), Host: ""},
		},
		{
			Exec: &corev1.ExecAction{Command: []string{}},
			TCPSocket: &corev1.TCPSocketAction{
				Port: intstr.IntOrString{Type: intstr.String, StrVal: "container-port-v2"},
			},
			HTTPGet: &corev1.HTTPGetAction{Path: "", Port: intstr.FromString(""), Host: ""},
		},
	}
	for _, h := range errorCases {
		if errs := validateHandler(&h, field.NewPath("field")); len(errs) == 0 {
			t.Errorf("expected failure for %#v", h)
		}
	}
}

func TestValidatePortNumOrName(t *testing.T) {
	successCases := []struct {
		port    intstr.IntOrString
		fldPath *field.Path
	}{
		{
			port: intstr.IntOrString{
				Type:   intstr.Int,
				IntVal: 80,
			},
			fldPath: field.NewPath("field"),
		},
		{
			port: intstr.IntOrString{
				Type:   intstr.String,
				StrVal: "abc",
			},
			fldPath: field.NewPath("field"),
		},
	}
	for _, cs := range successCases {
		if getErrs := ValidatePortNumOrName(cs.port, cs.fldPath); len(getErrs) != 0 {
			t.Errorf("expect failure for %#v", util.DumpJSON(cs))
		}
	}

	errorCases := []struct {
		port    intstr.IntOrString
		fldPath *field.Path
	}{
		{
			port: intstr.IntOrString{
				Type:   intstr.Int,
				IntVal: -1,
			},
			fldPath: field.NewPath("field"),
		},
		{
			port: intstr.IntOrString{
				Type:   intstr.String,
				StrVal: "",
			},
			fldPath: field.NewPath("field"),
		},
		{
			// IsValidPortName check that the argument is valid syntax. It must be
			// non-empty and no more than 15 characters long. It may contain only [-a-z0-9]
			// and must contain at least one letter [a-z].
			port: intstr.IntOrString{
				Type:   intstr.String,
				StrVal: "aaaaabbbbbcccccd", // more than 15 characters
			},
			fldPath: field.NewPath("field"),
		},
		{
			port: intstr.IntOrString{
				Type: 3, // fake type
			},
			fldPath: field.NewPath("field"),
		},
	}
	for _, cs := range errorCases {
		if getErrs := ValidatePortNumOrName(cs.port, cs.fldPath); len(getErrs) == 0 {
			t.Errorf("expect failure for %#v", util.DumpJSON(cs))
		}
	}
}

func TestValidateTCPSocketAction(t *testing.T) {
	successCases := []struct {
		tcp     *corev1.TCPSocketAction
		fldPath *field.Path
	}{
		{
			tcp: &corev1.TCPSocketAction{
				Port: intstr.IntOrString{
					Type:   intstr.Int,
					IntVal: 80,
				},
			},
			fldPath: field.NewPath("field"),
		},
		{
			tcp: &corev1.TCPSocketAction{
				Port: intstr.IntOrString{
					Type:   intstr.String,
					StrVal: "abc",
				},
			},
			fldPath: field.NewPath("field"),
		},
	}
	for _, cs := range successCases {
		if getErrs := validateTCPSocketAction(cs.tcp, cs.fldPath); len(getErrs) != 0 {
			t.Errorf("expect failure for %#v", util.DumpJSON(cs))
		}
	}

	errorCases := []struct {
		tcp     *corev1.TCPSocketAction
		fldPath *field.Path
	}{
		{
			tcp: &corev1.TCPSocketAction{
				Port: intstr.IntOrString{
					Type:   intstr.Int,
					IntVal: -1,
				},
			},
			fldPath: field.NewPath("field"),
		},
		{
			tcp: &corev1.TCPSocketAction{
				Port: intstr.IntOrString{
					Type:   intstr.String,
					StrVal: "",
				},
			},
			fldPath: field.NewPath("field"),
		},
		{
			tcp: &corev1.TCPSocketAction{
				// IsValidPortName check that the argument is valid syntax. It must be
				// non-empty and no more than 15 characters long. It may contain only [-a-z0-9]
				// and must contain at least one letter [a-z].
				Port: intstr.IntOrString{
					Type:   intstr.String,
					StrVal: "aaaaabbbbbcccccd", // more than 15 characters
				},
			},
			fldPath: field.NewPath("field"),
		},
		{
			tcp: &corev1.TCPSocketAction{
				Port: intstr.IntOrString{
					Type: 3, // fake type
				},
			},
			fldPath: field.NewPath("field"),
		},
		{
			tcp: &corev1.TCPSocketAction{
				Port: intstr.IntOrString{
					Type:   intstr.Int,
					IntVal: 80,
				},
				Host: "127.0.0.1",
			},
			fldPath: field.NewPath("field"),
		},
	}
	for _, cs := range errorCases {
		if getErrs := validateTCPSocketAction(cs.tcp, cs.fldPath); len(getErrs) == 0 {
			t.Errorf("expect failure for %#v", util.DumpJSON(cs))
		}
	}
}

func TestValidateHTTPGetAction(t *testing.T) {
	path := field.NewPath("test")
	testCases := []struct {
		name       string
		httpGet    *corev1.HTTPGetAction
		expectErrs int
	}{
		{
			name: "valid http get action",
			httpGet: &corev1.HTTPGetAction{
				Path:   "/healthz",
				Port:   intstr.FromInt(8080),
				Scheme: corev1.URISchemeHTTP,
			},
			expectErrs: 0,
		},
		{
			name: "missing path",
			httpGet: &corev1.HTTPGetAction{
				Path:   "",
				Port:   intstr.FromInt(8080),
				Scheme: corev1.URISchemeHTTP,
			},
			expectErrs: 1,
		},
		{
			name: "invalid port number",
			httpGet: &corev1.HTTPGetAction{
				Path:   "/healthz",
				Port:   intstr.FromInt(65536),
				Scheme: corev1.URISchemeHTTP,
			},
			expectErrs: 1,
		},
		{
			name: "invalid port name",
			httpGet: &corev1.HTTPGetAction{
				Path:   "/healthz",
				Port:   intstr.FromString("invalid-port-name-!@#"),
				Scheme: corev1.URISchemeHTTP,
			},
			expectErrs: 2,
		},
		{
			name: "unsupported scheme",
			httpGet: &corev1.HTTPGetAction{
				Path:   "/healthz",
				Port:   intstr.FromInt(8080),
				Scheme: "FTP",
			},
			expectErrs: 1,
		},
		{
			name: "invalid header name",
			httpGet: &corev1.HTTPGetAction{
				Path:   "/healthz",
				Port:   intstr.FromInt(8080),
				Scheme: corev1.URISchemeHTTPS,
				HTTPHeaders: []corev1.HTTPHeader{
					{
						Name:  "Invalid Header:Name",
						Value: "value",
					},
				},
			},
			expectErrs: 1,
		},
		{
			name: "multiple errors",
			httpGet: &corev1.HTTPGetAction{
				Path:   "",
				Port:   intstr.FromInt(99999),
				Scheme: "FTP",
				HTTPHeaders: []corev1.HTTPHeader{
					{
						Name:  "Invalid:Header",
						Value: "value",
					},
				},
			},
			expectErrs: 4, // missing path, invalid port, unsupported scheme, invalid header
		},
		{
			name: "invalid path",
			httpGet: &corev1.HTTPGetAction{
				Path:   "path%notvalid",
				Port:   intstr.FromInt(8080),
				Scheme: corev1.URISchemeHTTP,
				HTTPHeaders: []corev1.HTTPHeader{
					{
						Name:  "Valid-Header",
						Value: "value",
					},
				},
			},
			expectErrs: 1,
		},
		{
			name: "invalid host field",
			httpGet: &corev1.HTTPGetAction{
				Host:   "127.0.0.1",
				Path:   "/healthz",
				Port:   intstr.FromInt(8080),
				Scheme: corev1.URISchemeHTTP,
			},
			expectErrs: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			errs := validateHTTPGetAction(tc.httpGet, path)
			if len(errs) != tc.expectErrs {
				t.Errorf("Expected %d errors, got %d: %v", tc.expectErrs, len(errs), errs)
			}
		})
	}
}

func TestValidatingPodProbeMarkerFieldPaths(t *testing.T) {
	testCases := []struct {
		name          string
		getPpm        func() *appsv1alpha1.PodProbeMarker
		expectedField string
	}{
		{
			name: "spec.selector empty",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Selector = nil
				return ppm
			},
			expectedField: "spec.selector",
		},
		{
			name: "spec.probes empty",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes = nil
				return ppm
			},
			expectedField: "spec.probes",
		},
		{
			name: "spec.probes[0].name invalid char",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].Name = "probe#1"
				return ppm
			},
			expectedField: "spec.probes[0].name",
		},
		{
			name: "spec.probes[0].name empty",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].Name = ""
				return ppm
			},
			expectedField: "spec.probes[0].name",
		},
		{
			name: "spec.probes[0].containerName empty",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].ContainerName = ""
				return ppm
			},
			expectedField: "spec.probes[0].containerName",
		},
		{
			name: "spec.probes[0].name k8s native condition",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].Name = string(corev1.PodReady)
				return ppm
			},
			expectedField: "spec.probes[0].name",
		},
		{
			name: "spec.probes[1].name duplicate",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes = append(ppm.Spec.Probes, appsv1alpha1.PodContainerProbe{
					Name:          "healthy",
					ContainerName: "sidecar",
				})
				return ppm
			},
			expectedField: "spec.probes[1].name",
		},
		{
			name: "spec.probes[0].probe.exec.command empty",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].Probe = appsv1alpha1.ContainerProbeSpec{
					Probe: corev1.Probe{
						ProbeHandler: corev1.ProbeHandler{
							Exec: &corev1.ExecAction{Command: []string{}},
						},
					},
				}
				return ppm
			},
			expectedField: "spec.probes[0].probe.exec.command",
		},
		{
			name: "spec.probes[0].podConditionType and markerPolicy both empty",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].PodConditionType = ""
				ppm.Spec.Probes[0].MarkerPolicy = nil
				return ppm
			},
			expectedField: "spec.probes[0]",
		},
		{
			name: "spec.probes[0].podConditionType invalid",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].PodConditionType = "#invalid-condition"
				return ppm
			},
			expectedField: "spec.probes[0].podConditionType",
		},
		{
			name: "spec.probes[0].podConditionType k8s native condition",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].PodConditionType = string(corev1.PodReady)
				return ppm
			},
			expectedField: "spec.probes[0].podConditionType",
		},
		{
			name: "spec.probes[0].podConditionType kruise readiness gate",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].PodConditionType = string(pub.KruisePodReadyConditionType)
				return ppm
			},
			expectedField: "spec.probes[0].podConditionType",
		},
		{
			name: "spec.probes[0].podConditionType in-place update gate",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].PodConditionType = string(pub.InPlaceUpdateReady)
				return ppm
			},
			expectedField: "spec.probes[0].podConditionType",
		},
		{
			name: "spec.probes[1].podConditionType duplicate",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes = append(ppm.Spec.Probes, appsv1alpha1.PodContainerProbe{
					Name:             "healthy-2",
					ContainerName:    "sidecar",
					Probe:            ppmDemo.Spec.Probes[0].Probe,
					PodConditionType: ppmDemo.Spec.Probes[0].PodConditionType,
				})
				return ppm
			},
			expectedField: "spec.probes[1].podConditionType",
		},
		{
			name: "spec.probes[0].markerPolicy[0].state invalid",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].MarkerPolicy = []appsv1alpha1.ProbeMarkerPolicy{
					{
						State: "InvalidState",
						Labels: map[string]string{
							"server-healthy": "true",
						},
					},
				}
				return ppm
			},
			expectedField: "spec.probes[0].markerPolicy[0].state",
		},
		{
			name: "spec.probes[0].markerPolicy[1].state duplicate",
			getPpm: func() *appsv1alpha1.PodProbeMarker {
				ppm := ppmDemo.DeepCopy()
				ppm.Spec.Probes[0].MarkerPolicy = []appsv1alpha1.ProbeMarkerPolicy{
					{
						State: appsv1alpha1.ProbeSucceeded,
						Labels: map[string]string{
							"server-healthy": "true",
						},
					},
					{
						State: appsv1alpha1.ProbeSucceeded,
						Labels: map[string]string{
							"server-healthy": "true",
						},
					},
				}
				return ppm
			},
			expectedField: "spec.probes[0].markerPolicy[1].state",
		},
	}

	decoder := admission.NewDecoder(scheme)
	handler := PodProbeMarkerCreateUpdateHandler{
		Decoder: decoder,
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			errList := handler.validatingPodProbeMarkerFn(tc.getPpm(), nil)
			if len(errList) == 0 {
				t.Fatalf("expected error for field %s, but got no errors", tc.expectedField)
			}
			found := false
			for _, err := range errList {
				if err.Field == tc.expectedField {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected error field %s, but got fields: %v", tc.expectedField, errList)
			}
		})
	}
}

func TestValidatingPodProbeMarkerUpdate(t *testing.T) {
	oldPpm := ppmDemo.DeepCopy()
	newPpm := ppmDemo.DeepCopy()
	newPpm.Spec.Selector = &metav1.LabelSelector{
		MatchLabels: map[string]string{
			"app": "new-test",
		},
	}

	decoder := admission.NewDecoder(scheme)
	handler := PodProbeMarkerCreateUpdateHandler{
		Decoder: decoder,
	}

	errList := handler.validatingPodProbeMarkerFn(newPpm, oldPpm)
	if len(errList) == 0 {
		t.Fatalf("expected error when selector changed on update, got none")
	}
	expectedField := "spec.selector"
	if errList[0].Field != expectedField {
		t.Errorf("expected error field %s, got %s", expectedField, errList[0].Field)
	}
}
