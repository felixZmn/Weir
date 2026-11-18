package greader

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	clientLoginTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "weir_greader_clientlogin_total",
		Help: "ClientLogin attempts by result",
	}, []string{"result"})
	editTagTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "weir_greader_edittag_total",
		Help: "edit-tag mutations",
	})
	streamFetchTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "weir_greader_stream_fetch_total",
		Help: "stream contents fetches",
	})
)

func observeClientLogin(ok bool) {
	if ok {
		clientLoginTotal.WithLabelValues("ok").Inc()
		return
	}
	clientLoginTotal.WithLabelValues("fail").Inc()
}

func wrapCounted(counter prometheus.Counter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		counter.Inc()
		next(w, r)
	}
}
