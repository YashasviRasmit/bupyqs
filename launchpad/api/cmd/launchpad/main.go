// Command launchpad runs the Launchpad portal and API, or one janitor pass.
//
//	launchpad            serve the API and the portal (the default)
//	launchpad serve      the same
//	launchpad janitor    delete expired previews once and exit (run by a Kubernetes CronJob)
//	launchpad version    print the version
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/argocd"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/catalog"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/config"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/github"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/httpapi"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/preview"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/scaffold"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/webui"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel()}))
	slog.SetDefault(logger)

	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "serve":
		err = serve(logger)
	case "janitor":
		err = janitor(logger)
	case "version", "--version", "-v":
		fmt.Println(version)
	default:
		err = fmt.Errorf("unknown command %q (want serve, janitor or version)", cmd)
	}
	if err != nil {
		logger.Error("launchpad failed", "command", cmd, "err", err)
		os.Exit(1)
	}
}

func logLevel() slog.Level {
	if os.Getenv("LAUNCHPAD_LOG_LEVEL") == "debug" {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}

// app is everything both commands share.
type app struct {
	cfg     config.Config
	catalog *catalog.Catalog
	store   preview.Store
	github  *github.Client
	prs     preview.PullRequests
	lister  httpapi.PullRequestLister
	manager *preview.Manager
}

func build(logger *slog.Logger) (*app, error) {
	cfg, err := config.FromEnv()
	if err != nil {
		return nil, err
	}
	cat, err := catalog.LoadDir(cfg.CatalogDir)
	if err != nil {
		return nil, err
	}
	a := &app{cfg: cfg, catalog: cat}

	switch cfg.Mode {
	case config.ModeDemo:
		mem := preview.NewMemStore()
		mem.RolloutTime = 20 * time.Second
		demo := newDemoPullRequests()
		seedDemo(mem, cat, cfg)
		a.store, a.prs, a.lister = mem, demo, demo
		logger.Info("demo mode: previews live in memory and pull requests are samples")
	default:
		restCfg, err := kubeConfig()
		if err != nil {
			return nil, fmt.Errorf("connecting to Kubernetes: %w", err)
		}
		client, err := dynamic.NewForConfig(restCfg)
		if err != nil {
			return nil, err
		}
		a.store = argocd.NewStore(client, argocd.Config{
			Namespace: cfg.ArgoNamespace, Project: cfg.ArgoProject,
			GatewayName: cfg.GatewayName, GatewayNamespace: cfg.GatewayNamespace,
		})
		if cfg.GitHubEnabled {
			a.github = github.NewClient(cfg.GitHubToken)
			a.prs, a.lister = a.github, a.github
		}
	}

	a.manager = preview.NewManager(a.store, cat, a.prs, preview.Options{
		BaseDomain:       cfg.BaseDomain,
		Scheme:           cfg.Scheme,
		PublicPort:       cfg.PublicPort,
		DefaultTTL:       cfg.DefaultTTL,
		MaxTTL:           cfg.MaxTTL,
		MaxPreviews:      cfg.MaxPreviews,
		RevisionOverride: cfg.RevisionOverride,
	})
	return a, nil
}

// kubeConfig uses the pod's service account inside a cluster, or ~/.kube/config outside one.
func kubeConfig() (*rest.Config, error) {
	if c, err := rest.InClusterConfig(); err == nil {
		return c, nil
	}
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, &clientcmd.ConfigOverrides{}).ClientConfig()
}

func serve(logger *slog.Logger) error {
	a, err := build(logger)
	if err != nil {
		return err
	}
	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	reaped := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "launchpad_janitor_reaped_total",
		Help: "Expired previews deleted by the in-process janitor (demo mode; in a cluster a CronJob does this).",
	})
	reg.MustRegister(reaped)

	var ui http.Handler
	if h := webui.Handler(); h != nil {
		ui = h
	}
	handler := httpapi.New(httpapi.Deps{
		Manager:  a.manager,
		Catalog:  a.catalog,
		GitHub:   a.lister,
		Scaffold: scaffold.Options{PlatformRepoURL: a.cfg.PlatformRepoURL, PlatformChartPath: a.cfg.PlatformChartPath},
		Links: httpapi.Links{
			ArgoCD: a.cfg.LinkArgoCD, Grafana: a.cfg.LinkGrafana,
			Prometheus: a.cfg.LinkPrometheus, Repo: a.cfg.LinkRepo,
		},
		Mode:     a.cfg.Mode,
		Version:  version,
		Logger:   logger,
		Registry: reg,
		UI:       ui,
		Ready: func(ctx context.Context) error {
			_, err := a.store.List(ctx)
			return err
		},
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if a.cfg.JanitorInterval > 0 {
		go func() {
			t := time.NewTicker(a.cfg.JanitorInterval)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					names, err := a.manager.ReapExpired(ctx)
					reaped.Add(float64(len(names)))
					if len(names) > 0 {
						logger.Info("janitor deleted expired previews", "previews", names)
					}
					if err != nil {
						logger.Error("janitor", "err", err)
					}
				}
			}
		}()
	}

	srv := &http.Server{
		Addr:              a.cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errc := make(chan error, 1)
	go func() {
		logger.Info("launchpad listening", "addr", a.cfg.Addr, "mode", a.cfg.Mode, "version", version, "ui", ui != nil)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	// Kubernetes sends SIGTERM and stops routing traffic to the pod; finish what is in flight.
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func janitor(logger *slog.Logger) error {
	a, err := build(logger)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	names, err := a.manager.ReapExpired(ctx)
	logger.Info("janitor finished", "deleted", len(names), "previews", names)
	return err
}
