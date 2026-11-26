package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

var (
	FetchDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "weir_feed_fetch_duration_seconds",
		Help:    "Feed fetch duration",
		Buckets: prometheus.DefBuckets,
	}, []string{"feed"})

	FetchOutcomes = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "weir_feed_fetch_outcomes_total",
		Help: "Completed feed checks by result: changed, unchanged, failed, or retry_after",
	}, []string{"result"})

	FetchErrors = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "weir_feed_errors_total",
		Help: "Feed fetch/parse errors",
	}, []string{"reason"})

	IconResults = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "weir_feed_icon_results_total",
		Help: "Feed icon collection results: stored, kept, or absent",
	}, []string{"result"})
)

func init() {
	metrics.Registry.MustRegister(FetchDuration, FetchOutcomes, FetchErrors, IconResults)
}
