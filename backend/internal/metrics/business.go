package metrics

import (
	"errors"

	"go-service-template/internal/errorz"

	"github.com/prometheus/client_golang/prometheus"
)

// Business counters intentionally use a small, fixed label set. They contain
// no account IDs, usernames, IP addresses, comments, or error text.
var (
	hugActionsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "prodhugs_hug_actions_total",
		Help: "Hug actions completed or rejected by the service.",
	}, []string{"action", "result", "reason"})
	captchaEventsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "prodhugs_captcha_events_total",
		Help: "Captcha challenges and verification outcomes.",
	}, []string{"type", "event", "result", "reason"})
)

// ObserveHugAction records a low-cardinality outcome for a hug operation.
func ObserveHugAction(action string, err error) {
	result, reason := classifyError(err)
	hugActionsTotal.WithLabelValues(action, result, reason).Inc()
}

// ObserveCaptchaEvent records a captcha lifecycle event. event is one of
// challenge, verify, complete, or spin. Callers must pass a stable captcha
// type such as sudoku or casino.
func ObserveCaptchaEvent(captchaType, event, result string, err error) {
	classifiedResult, reason := classifyError(err)
	if result == "" {
		result = classifiedResult
	}
	captchaEventsTotal.WithLabelValues(captchaType, event, result, reason).Inc()
}

func classifyError(err error) (result, reason string) {
	if err == nil {
		return "success", "none"
	}
	switch {
	case errors.Is(err, errorz.ErrCaptchaCooldown):
		return "rejected", "captcha_cooldown"
	case errors.Is(err, errorz.ErrCaptchaForbidden):
		return "rejected", "captcha_forbidden"
	case errors.Is(err, errorz.ErrCaptchaNotFound):
		return "rejected", "captcha_not_found"
	case errors.Is(err, errorz.ErrCaptchaGone):
		return "rejected", "captcha_gone"
	case errors.Is(err, errorz.ErrCaptchaRequired):
		return "rejected", "captcha_required"
	case errors.Is(err, errorz.ErrCaptchaFailed):
		return "rejected", "captcha_failed"
	case errors.Is(err, errorz.ErrHugCooldownActive):
		return "rejected", "hug_cooldown"
	case errors.Is(err, errorz.ErrDeclineCooldownActive):
		return "rejected", "decline_cooldown"
	case errors.Is(err, errorz.ErrAlreadyHasPendingHug):
		return "rejected", "pending_limit"
	case errors.Is(err, errorz.ErrPendingHugExists):
		return "rejected", "pending_pair"
	case errors.Is(err, errorz.ErrReversePendingHugExists):
		return "rejected", "reverse_pending_pair"
	case errors.Is(err, errorz.ErrUserBlocked):
		return "rejected", "blocked"
	case errors.Is(err, errorz.ErrHugNotFound):
		return "rejected", "not_found"
	case errors.Is(err, errorz.ErrHugNotPending):
		return "rejected", "not_pending"
	case errors.Is(err, errorz.ErrHugExpired):
		return "rejected", "expired"
	default:
		return "error", "internal"
	}
}
