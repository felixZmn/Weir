package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/api/feedbridge"
	"github.com/felix/weir/internal/api/httpserver"
	"github.com/felix/weir/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	dsn, err := store.DSNFromEnv()
	if err != nil {
		slog.Error("database config", "err", err)
		os.Exit(1)
	}
	pool, err := store.NewPool(ctx, dsn)
	if err != nil {
		slog.Error("database pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	st := store.New(pool)

	issuer := os.Getenv("AUTH_ISSUER")
	audience := os.Getenv("AUTH_AUDIENCE")
	discovery := os.Getenv("AUTH_DISCOVERY_URL")
	rewrite := os.Getenv("AUTH_REWRITE_BASE")
	verifier, err := auth.NewVerifier(ctx, auth.Config{
		Issuer:       issuer,
		DiscoveryURL: discovery,
		RewriteBase:  rewrite,
		Audience:     audience,
	})
	if err != nil {
		slog.Error("oidc verifier", "err", err)
		os.Exit(1)
	}

	ns := os.Getenv("WATCH_NAMESPACE")
	if ns == "" {
		ns = "default"
	}
	var bridge *feedbridge.Bridge
	cfg, err := rest.InClusterConfig()
	if err != nil {
		slog.Warn("no in-cluster config; Feed ensure disabled", "err", err)
	} else {
		scheme := runtime.NewScheme()
		utilruntime.Must(clientgoscheme.AddToScheme(scheme))
		utilruntime.Must(weirv1a1.AddToScheme(scheme))
		c, err := client.New(cfg, client.Options{Scheme: scheme})
		if err != nil {
			slog.Error("kubernetes client", "err", err)
			os.Exit(1)
		}
		bridge = &feedbridge.Bridge{Client: c, Namespace: ns}
	}

	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           httpserver.NewRouter(httpserver.Deps{Store: st, Verifier: verifier, Bridge: bridge}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("api listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("listen", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
