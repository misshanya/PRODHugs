package metrics

import (
	"slices"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	purchaseItems = []string{"slot", "cooldown", "vip", "tag"}
	loginMethods  = []string{"password", "telegram", "miniapp"}
	purchases     = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "prodhugs_purchases_total",
		Help: "Committed paid purchases, including VIP bid increases.",
	}, []string{"item"})
	coinsSpent = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "prodhugs_coins_spent_total",
		Help: "Coins debited for slot, cooldown, tag and VIP purchases.",
	}, []string{"item"})
	logins = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "prodhugs_logins_total",
		Help: "New login sessions persisted, excluding token rotations.",
	}, []string{"method"})
)

func registerCommerce(reg *prometheus.Registry) {
	for _, item := range purchaseItems {
		purchases.WithLabelValues(item)
		coinsSpent.WithLabelValues(item)
	}
	for _, method := range loginMethods {
		logins.WithLabelValues(method)
	}
	reg.MustRegister(purchases, coinsSpent, logins)
}

// ObservePurchase records the amount actually charged after commit.
func ObservePurchase(item string, amount int32) {
	if amount <= 0 || !slices.Contains(purchaseItems, item) {
		return
	}
	purchases.WithLabelValues(item).Inc()
	coinsSpent.WithLabelValues(item).Add(float64(amount))
}

// ObserveLogin counts new sessions, including first logins after registration.
func ObserveLogin(method string) {
	if slices.Contains(loginMethods, method) {
		logins.WithLabelValues(method).Inc()
	}
}
