package main

import (
	"context"
	"flag"
	"os"
	"strings"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/controller"
	"github.com/felix/weir/internal/fetch"
	"github.com/felix/weir/internal/store"
)

var scheme = runtime.NewScheme()

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(weirv1a1.AddToScheme(scheme))
}

func main() {
	var metricsAddr string
	var probeAddr string
	var enableLeaderElection bool
	flag.StringVar(&metricsAddr, "metrics-bind-address", ":8080", "metrics bind address")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "health probe bind address")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false, "enable leader election")
	opts := zap.Options{Development: true}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))
	setupLog := ctrl.Log.WithName("setup")

	cfg := fetch.Defaults()
	fetchClient := fetch.NewClient(cfg)
	if v := os.Getenv("WEIR_SSRF_ALLOW_CIDRS"); v != "" {
		fetchClient.AllowCIDRs = splitCSV(v)
	}
	if v := os.Getenv("WEIR_SSRF_ALLOW_HOSTS"); v != "" {
		fetchClient.AllowHosts = splitCSV(v)
	}

	var itemStore *store.Store
	if dsn, err := store.DSNFromEnv(); err != nil {
		setupLog.Info("no database DSN; running without durable store", "err", err.Error())
	} else {
		pool, err := store.NewPool(context.Background(), dsn)
		if err != nil {
			setupLog.Error(err, "unable to connect to database")
			os.Exit(1)
		}
		itemStore = store.New(pool)
		setupLog.Info("connected to database")
	}

	mgrOpts := ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsserver.Options{BindAddress: metricsAddr},
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "weir.rss",
	}
	// Prefer namespaced Role: limit cache to WATCH_NAMESPACE when set.
	if ns := os.Getenv("WATCH_NAMESPACE"); ns != "" {
		mgrOpts.Cache = cache.Options{
			DefaultNamespaces: map[string]cache.Config{
				ns: {},
			},
		}
		setupLog.Info("watching namespace", "namespace", ns)
	}
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), mgrOpts)
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	if err := (&controller.SubscriptionReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create Subscription controller")
		os.Exit(1)
	}
	if err := (&controller.FeedReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
		Store:  itemStore,
		Fetch:  fetchClient,
		Cfg:    cfg,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create Feed controller")
		os.Exit(1)
	}

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}

	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
