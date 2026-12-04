package main

import (
	"flag"
	"os"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	webv1alpha1 "github.com/vivekbhat07/website-operator/api/v1alpha1"
	"github.com/vivekbhat07/website-operator/internal/controller"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

const leaderElectionID = "website-operator.web.example.com"

type config struct {
	metricsAddr string
	probeAddr   string
	leaderElect bool
	zapOpts     zap.Options
}

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(webv1alpha1.AddToScheme(scheme))
}

// exitOnError logs the error and terminates the process, mirroring the
// original "log + os.Exit(1)" behaviour at every setup step.
func exitOnError(err error, msg string, keysAndValues ...interface{}) {
	if err != nil {
		setupLog.Error(err, msg, keysAndValues...)
		os.Exit(1)
	}
}

func parseFlags() config {
	var cfg config
	opts := zap.Options{Development: true}

	flag.StringVar(&cfg.metricsAddr, "metrics-bind-address", ":8080", "Address the metrics endpoint binds to.")
	flag.StringVar(&cfg.probeAddr, "health-probe-bind-address", ":8081", "Address the health probe endpoint binds to.")
	flag.BoolVar(&cfg.leaderElect, "leader-elect", false, "Enable leader election (use when running multiple replicas).")
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	cfg.zapOpts = opts
	return cfg
}

func newManager(cfg config) ctrl.Manager {
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsserver.Options{BindAddress: cfg.metricsAddr},
		HealthProbeBindAddress: cfg.probeAddr,
		LeaderElection:         cfg.leaderElect,
		LeaderElectionID:       leaderElectionID,
	})
	exitOnError(err, "unable to create manager")
	return mgr
}

func registerControllers(mgr ctrl.Manager) {
	err := (&controller.WebsiteReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr)
	exitOnError(err, "unable to create controller", "controller", "Website")
}

func registerHealthChecks(mgr ctrl.Manager) {
	exitOnError(mgr.AddHealthzCheck("healthz", healthz.Ping), "unable to set up health check")
	exitOnError(mgr.AddReadyzCheck("readyz", healthz.Ping), "unable to set up ready check")
}

func main() {
	cfg := parseFlags()
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&cfg.zapOpts)))

	mgr := newManager(cfg)
	registerControllers(mgr)
	registerHealthChecks(mgr)

	setupLog.Info("starting manager")
	exitOnError(mgr.Start(ctrl.SetupSignalHandler()), "problem running manager")
}
