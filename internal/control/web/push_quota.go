package web

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

const (
	pushQuotaInterval = time.Minute
	// An account counts as recovered only well above the low mark, so a
	// reading that moves around it does not notify again and again.
	quotaRecoveredPercent = lowAccountPercent + 5
)

type quotaPushTexts struct{ left, exhausted, renews, dayFormat string }

var quotaPushTextsByLanguage = map[string]quotaPushTexts{
	"pt-BR": {"Resta {n}% do limite", "Chegou ao limite", "renova ", "02/01 15:04"},
	"en":    {"{n}% of the limit left", "Reached its limit", "renews ", "Jan 2 15:04"},
	"es":    {"Queda {n}% del límite", "Llegó al límite", "se renueva ", "02/01 15:04"},
}

type quotaLevel int

const (
	quotaUnknown quotaLevel = iota
	quotaFine
	quotaLow
	quotaExhausted
)

type quotaNotice struct {
	key, provider, profile string
	level                  quotaLevel
	left                   float64
	resetAt                *time.Time
}

func (n quotaNotice) category() notify.Category {
	if n.level == quotaExhausted {
		return notify.CategoryQuotaExhausted
	}
	return notify.CategoryQuotaLow
}

// readQuota says how an account stands. A reading from before the renewal
// says nothing about the account now.
func readQuota(account nexus.HUDProvider, now time.Time) quotaNotice {
	notice := quotaNotice{
		key:      strings.ToLower(account.Provider + "\x00" + account.Profile),
		provider: account.Provider, profile: account.Profile,
	}
	window := account.LimitingWindow
	if window != nil {
		if window.ResetAt != nil && !window.ResetAt.After(now) {
			return notice
		}
		notice.resetAt = window.ResetAt
	}
	if account.RateLimited {
		notice.level = quotaExhausted
		return notice
	}
	if low := lowestAccount([]nexus.HUDProvider{account}, now); low != nil && low.RemainingPercent != nil {
		notice.level, notice.left = quotaLow, *low.RemainingPercent
		if notice.left < 0.5 {
			notice.level = quotaExhausted
		}
		return notice
	}
	if window != nil && window.RemainingPercent != nil && *window.RemainingPercent >= quotaRecoveredPercent {
		notice.level = quotaFine
	}
	return notice
}

// quotaPushTracker remembers what was already told about each account: once
// when it runs low and once when it reaches the limit, until it renews.
type quotaPushTracker struct {
	primed bool
	told   map[string]quotaNotice
}

func newQuotaPushTracker() *quotaPushTracker {
	return &quotaPushTracker{told: map[string]quotaNotice{}}
}

// Diff returns what is worth telling now. The first reading is only a starting
// point: restarting Nexus must not repeat old news.
func (t *quotaPushTracker) Diff(accounts []nexus.HUDProvider, now time.Time, enabled func(notify.Category) bool) []quotaNotice {
	for key, told := range t.told {
		if told.resetAt != nil && !told.resetAt.After(now) {
			delete(t.told, key)
		}
	}
	var fresh []quotaNotice
	for _, account := range accounts {
		notice := readQuota(account, now)
		if notice.level == quotaFine {
			delete(t.told, notice.key)
		}
		if notice.level < quotaLow || notice.level <= t.told[notice.key].level {
			continue
		}
		if t.primed {
			// Silenced for now, such as in quiet hours: tell it afterwards.
			if !enabled(notice.category()) {
				continue
			}
			fresh = append(fresh, notice)
		}
		t.told[notice.key] = notice
	}
	t.primed = true
	return fresh
}

// Retry forgets a notice that reached no phone.
func (t *quotaPushTracker) Retry(notice quotaNotice) { delete(t.told, notice.key) }

func quotaPushPayload(notice quotaNotice, sub PushSubscription, now time.Time) []byte {
	texts := quotaPushTextsByLanguage[pushLanguage(sub.Language)]
	body := texts.exhausted
	if notice.level == quotaLow {
		body = strings.Replace(texts.left, "{n}", strconv.Itoa(int(math.Round(notice.left))), 1)
	}
	if notice.resetAt != nil {
		at, format := notice.resetAt.Local(), "15:04"
		if at.Format(time.DateOnly) != now.Local().Format(time.DateOnly) {
			format = texts.dayFormat
		}
		body = joinPushText(body, texts.renews+at.Format(format))
	}
	// An account named after an e-mail does not show it on a locked screen.
	profile, _, _ := strings.Cut(notice.profile, "@")
	title := joinPushText(cleanPushText(providerLabel(notice.provider), 40), cleanPushText(profile, 40))
	// One tag per account: reaching the limit replaces "running low".
	tag := "nexus-quota-" + shortPushKey(notice.key)
	return encodePushPayload(title, body, pushAgentsRoute, tag, tag)
}

// pollQuota tells the phones about accounts used by agents opened in Nexus. It
// reads the measurement instead of the event bus because another Nexus process
// may be the one measuring.
func (s *Server) pollQuota(ctx context.Context, tracker *quotaPushTracker, now time.Time) int {
	if s.accountsInUse == nil {
		return 0
	}
	svc, err := s.pushService()
	if err != nil || svc.Count() == 0 {
		return 0
	}
	accounts, err := s.accountsInUse(ctx)
	if err != nil {
		return 0
	}
	fresh := tracker.Diff(accounts, now, notify.CategoryEnabled)
	if len(fresh) == 0 {
		return 0
	}
	s.pruneEndedPushDevices(svc)
	delivered := 0
	for _, notice := range fresh {
		nexActive := notify.ShouldSuppressFallback(notice.category())
		result := svc.NotifyEach(func(sub PushSubscription) []byte {
			if nexActive && !sub.remote() {
				return nil
			}
			return quotaPushPayload(notice, sub, now)
		})
		delivered += result.Delivered
		if result.Attempted > result.Pruned && result.Delivered == 0 {
			tracker.Retry(notice)
		}
	}
	return delivered
}
