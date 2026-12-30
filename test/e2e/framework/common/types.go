/*
Copyright 2019 The Kruise Authors.
Copyright 2017 The Kubernetes Authors.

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

package common

import (
	imageutils "k8s.io/kubernetes/test/utils/image"
)

var (
	// WebserverImage is the fully qualified URI to the Httpd image
	WebserverImage = HttpdConfig.GetE2EImage()

	// NewWebserverImage is the fully qualified URI to the HttpdNew image
	NewWebserverImage = HttpdNewConfig.GetE2EImage()

	// AgnhostImage is the fully qualified URI to the Agnhost image
	AgnhostImage = imageutils.GetE2EImage(imageutils.Agnhost)

	// NginxImage gets a Niginx image
	NginxImage = imageutils.GetE2EImage(imageutils.Nginx)

	// NewNginxImage gets a Niginx image
	NewNginxImage = imageutils.GetE2EImage(imageutils.NginxNew)

	// BusyboxImage gets a Busybox image
	BusyboxImage = imageutils.GetE2EImage(imageutils.BusyBox)

	// InvalidImage is the fully qualified URI to the invalid image
	InvalidImage = imageutils.GetE2EImage(imageutils.InvalidRegistryImage)

	// RedisImage is the fully qualified URI to the Redis image
	RedisImage = RedisConfig.GetE2EImage()
)

// Httpd, HttpdNew and Redis were removed from k8s.io/kubernetes/test/utils/image
// in v1.36; keep the historical e2e image coordinates locally, based on the
// registry of the current e2e images.
var (
	HttpdConfig    = legacyImageConfig("httpd", "2.4.38-4")
	HttpdNewConfig = legacyImageConfig("httpd", "2.4.39-4")
	RedisConfig    = legacyImageConfig("redis", "5.0.5-3")
)

func legacyImageConfig(name, version string) imageutils.Config {
	c := imageutils.GetConfig(imageutils.Agnhost)
	c.SetName(name)
	c.SetVersion(version)
	return c
}
