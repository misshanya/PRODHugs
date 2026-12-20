package metrics

import (
	"net/http/httptest"
	"strings"
	"testing"

	"go-service-template/internal/errorz"
)

func TestBusinessMetricsUseLowCardinalityLabels(t *testing.T) {
	hugActionsTotal.Reset()
	captchaEventsTotal.Reset()
	ObserveHugAction("suggest", nil)
	ObserveHugAction("suggest", errorz.ErrPendingHugExists)
	ObserveCaptchaEvent("sudoku", "verify", "incorrect", nil)
	ObserveCaptchaEvent("casino", "challenge", "", errorz.ErrCaptchaCooldown)

	srv := Register("", nil)
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	body := rec.Body.String()
	for _, want := range []string{
		`prodhugs_hug_actions_total{action="suggest",reason="none",result="success"} 1`,
		`prodhugs_hug_actions_total{action="suggest",reason="pending_pair",result="rejected"} 1`,
		`prodhugs_captcha_events_total{event="verify",reason="none",result="incorrect",type="sudoku"} 1`,
		`prodhugs_captcha_events_total{event="challenge",reason="captcha_cooldown",result="rejected",type="casino"} 1`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing metric %q", want)
		}
	}
	for _, forbidden := range []string{"user_id", "username", "127.0.0.1"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("metric contains forbidden value %q", forbidden)
		}
	}
}
