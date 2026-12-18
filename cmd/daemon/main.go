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

package main

import (
	"flag"
	"net/http"
	_ "net/http/pprof"
	"os"

	"github.com/spf13/pflag"
	"k8s.io/klog/v2"
	"k8s.io/klog/v2/klogr"
	"k8s.io/kubernetes/pkg/credentialprovider/plugin"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/config"
	"sigs.k8s.io/controller-runtime/pkg/manager/signals"

	"github.com/openkruise/kruise/pkg/client"
	"github.com/openkruise/kruise/pkg/daemon"
	"github.com/openkruise/kruise/pkg/features"
	utilfeature "github.com/openkruise/kruise/pkg/util/feature"
	"github.com/openkruise/kruise/pkg/util/secret"
)

var (
	bindAddr         = flag.String("addr", ":10221", "The address the metric endpoint and healthz binds to.")
	pprofAddr        = flag.String("pprof-addr", ":10222", "The address the pprof binds to.")
	enablePprof      = flag.Bool("enable-pprof", false, "Enable pprof for daemon.")
	pluginConfigFile = flag.String("plugin-config-file", "/kruise/CredentialProviderPlugin.yaml", "The path of plugin config file.")
	pluginBinDir     = flag.String("plugin-bin-dir", "/kruise/plugins", "The path of directory of plugin binaries.")

	// TODO: After the feature is stable, the default value should also be restricted, e.g. 5.

	// Users can set this value to limit the number of workers for pulling images,
	// preventing the consumption of all available disk IOPS or network bandwidth,
	// which could otherwise impact the performance of other running pods.
	maxWorkersForPullImage = flag.Int("max-workers-for-pull-image", -1, "The maximum number of workers for pulling images.")

	restConfigQPS   = flag.Int("rest-config-qps", 0, "QPS of rest config. Defaults to 0, which means using the default value of client-go.")
	restConfigBurst = flag.Int("rest-config-burst", 0, "Burst of rest config. Defaults to 0, which means using the default value of client-go.")
)

func main() {
	utilfeature.DefaultMutableFeatureGate.AddFlag(pflag.CommandLine)
	klog.InitFlags(nil)
	// Opt into the new klog behavior so that -stderrthreshold is honored even
	// when -logtostderr=true (the default).
	// Ref: kubernetes/klog#212, kubernetes/klog#432
	if err := flag.Set("legacy_stderr_threshold_behavior", "false"); err != nil {
		klog.Fatalf("Failed to set flag %q: %v", "legacy_stderr_threshold_behavior", err)
	}
	if err := flag.Set("stderrthreshold", "INFO"); err != nil {
		klog.Fatalf("Failed to set flag %q: %v", "stderrthreshold", err)
	}
	pflag.CommandLine.AddGoFlagSet(flag.CommandLine)
	pflag.Parse()
	features.SetDefaultFeatureGates()
	ctrl.SetLogger(klogr.New())

	cfg := config.GetConfigOrDie()
	cfg.UserAgent = "kruise-daemon"
	if *restConfigQPS > 0 {
		cfg.QPS = float32(*restConfigQPS)
	}
	if *restConfigBurst > 0 {
		cfg.Burst = *restConfigBurst
	}
	if err := client.NewRegistry(cfg); err != nil {
		klog.Fatalf("Failed to init clientset registry: %v", err)
	}
	if enablePprof != nil && *enablePprof {
		go func() {
			if err := http.ListenAndServe(*pprofAddr, nil); err != nil {
				klog.Fatal(err, "unable to start pprof")
			}
		}()
	}
	ctx := signals.SetupSignalHandler()
	d, err := daemon.NewDaemon(cfg, *bindAddr, *maxWorkersForPullImage)
	if err != nil {
		klog.Fatalf("Failed to new daemon: %v", err)
	}

	if _, err := os.Stat(*pluginConfigFile); err == nil {
		err = plugin.RegisterCredentialProviderPlugins(*pluginConfigFile, *pluginBinDir)
		if err != nil {
			klog.ErrorS(err, "Failed to register credential provider plugins")
		}
	} else if os.IsNotExist(err) {
		klog.InfoS("No plugin config file found, skipping", "configFile", *pluginConfigFile)
	} else {
		klog.ErrorS(err, "Failed to check plugin config file")
	}
	// make sure the new docker key ring is made and set after the credential plugins are registered
	secret.MakeAndSetKeyring()

	if err := d.Run(ctx); err != nil {
		klog.Fatalf("Failed to start daemon: %v", err)
	}
}
