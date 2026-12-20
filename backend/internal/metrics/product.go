package metrics

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go-service-template/internal/db/sqlc/storage"
)

// Only the elected worker publishes a snapshot. Scrapes never query Postgres.
var product atomic.Pointer[productSample]

type productSample struct {
	storage.ProductSnapshotRow
	at time.Time
}

func RefreshProduct(ctx context.Context, db storage.DBTX) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	row, err := storage.New(db).ProductSnapshot(ctx)
	if err != nil {
		return err
	}
	product.Store(&productSample{row, time.Now()})
	return nil
}

var (
	counts  = prometheus.NewDesc("prodhugs_product_count", "Latest product snapshot counts. Rolling windows use elapsed hours.", []string{"indicator"}, nil)
	median  = prometheus.NewDesc("prodhugs_product_response_seconds", "Median time to accept for hugs accepted in the last 24 hours.", nil, nil)
	updated = prometheus.NewDesc("prodhugs_product_updated_timestamp_seconds", "Last successful product snapshot.", nil, nil)
)

type productCollector struct{}

func (productCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- counts
	ch <- median
	ch <- updated
}
func (productCollector) Collect(ch chan<- prometheus.Metric) {
	s := product.Load()
	if s == nil {
		return
	}
	ch <- prometheus.MustNewConstMetric(updated, prometheus.GaugeValue, float64(s.at.Unix()))
	// Let stale counts disappear while keeping the age visible.
	if time.Since(s.at) > 12*time.Minute {
		return
	}
	if s.Accepted > 0 {
		ch <- prometheus.MustNewConstMetric(median, prometheus.GaugeValue, s.Median)
	}
	for name, n := range map[string]int64{
		"accounts": s.Accounts, "registrations_24h": s.Registrations, "dau": s.Dau, "wau": s.Wau, "mau": s.Mau,
		"upgraded": s.Upgraded, "vip": s.Vip, "coins": s.Coins,
		"base0": s.Base0, "active0": s.Active0, "base1": s.Base1, "active1": s.Active1, "base7": s.Base7, "active7": s.Active7, "base30": s.Base30, "active30": s.Active30,
		"sent_24h": s.Sent, "accepted_24h": s.Accepted, "pending": s.Pending, "mature": s.Mature, "converted": s.Converted,
	} {
		ch <- prometheus.MustNewConstMetric(counts, prometheus.GaugeValue, float64(n), name)
	}
}
