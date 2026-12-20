package metrics

import (
	"maps"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestCommerceSeries(t *testing.T) {
	reg := prometheus.NewRegistry()
	purchases.Reset()
	coinsSpent.Reset()
	logins.Reset()
	registerCommerce(reg)

	want := map[string]float64{}
	for _, item := range []string{"slot", "cooldown", "vip", "tag"} {
		want["prodhugs_purchases_total/item/"+item] = 0
		want["prodhugs_coins_spent_total/item/"+item] = 0
	}
	for _, method := range []string{"password", "telegram", "miniapp"} {
		want["prodhugs_logins_total/method/"+method] = 0
	}
	check := func() {
		t.Helper()
		families, err := reg.Gather()
		if err != nil {
			t.Fatal(err)
		}
		got := make(map[string]float64)
		for _, family := range families {
			for _, m := range family.Metric {
				if len(m.Label) != 1 || m.Counter == nil {
					t.Fatalf("unexpected metric %v", m)
				}
				label := m.Label[0]
				got[family.GetName()+"/"+label.GetName()+"/"+label.GetValue()] = m.Counter.GetValue()
			}
		}
		if !maps.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	check()
	ObservePurchase("vip", 7)
	ObservePurchase("vip", 3)
	ObservePurchase("vip", 0)
	ObservePurchase("vip", -2)
	ObservePurchase("unknown", 6)
	ObserveLogin("refresh")
	ObserveLogin("miniapp")
	want["prodhugs_purchases_total/item/vip"] = 2
	want["prodhugs_coins_spent_total/item/vip"] = 10
	want["prodhugs_logins_total/method/miniapp"] = 1
	check()
}
