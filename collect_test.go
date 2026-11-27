package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
)

// A 200 response that isn't valid rawData (empty, or an error page) used to
// make decodeResponse return nil, which Collect then dereferenced and crashed
// the exporter. It should just report sbms_up 0.
func TestCollectReportsDownOnUnparseableResponse(t *testing.T) {
	for _, body := range []string{"", "<html>busy</html>", "var sbms=\"\";"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(body))
		}))

		reg := prometheus.NewPedanticRegistry()
		reg.MustRegister(SBMS0Collector{url: srv.URL})

		err := testutil.GatherAndCompare(reg, strings.NewReader(`
# HELP sbms_up 1 if the last scrape of the SBMS succeeded
# TYPE sbms_up gauge
sbms_up 0
`), "sbms_up")
		assert.NoError(t, err, "body %q", body)
		srv.Close()
	}
}
