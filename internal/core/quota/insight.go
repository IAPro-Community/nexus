package quota

import (
	"math"
	"strings"
	"time"
)

// AccountState is the single answer to "can I use this account now?". The
// terminal, `nexus usage --json` and the Manager read it instead of deriving
// their own from status, freshness and percentages.
type AccountState string

const (
	StateReady         AccountState = "ready"
	StateAttention     AccountState = "attention"
	StateStale         AccountState = "stale"
	StateLimited       AccountState = "limited"
	StateExhausted     AccountState = "exhausted"
	StateLoginRequired AccountState = "login_required"
	StateNoData        AccountState = "no_data"
)

// Rank orders accounts for display: a reading that cannot be trusted never
// comes before an account that is known to work.
func (s AccountState) Rank() int {
	switch s {
	case StateReady:
		return 0
	case StateAttention:
		return 1
	case StateStale:
		return 2
	case StateLimited:
		return 3
	case StateExhausted:
		return 4
	case StateLoginRequired:
		return 5
	default:
		return 6
	}
}

// Usable reports whether the account is known to accept work now.
func (s AccountState) Usable() bool { return s == StateReady || s == StateAttention }

const (
	WindowMeasured   = "measured"
	WindowNotStarted = "not_started"
	WindowExpired    = "expired"

	ForecastExhausts     = "exhausts"
	ForecastLasts        = "lasts"
	ForecastInsufficient = "insufficient"

	ActionUse         = "use"
	ActionLogin       = "login"
	ActionRefresh     = "refresh"
	ActionWaitReset   = "wait_reset"
	ActionWaitSession = "wait_session"

	// InsightStaleAfter is the age at which a reading stops describing now.
	InsightStaleAfter = 45 * time.Minute
	// attentionRemaining is the remaining percentage that asks for care.
	attentionRemaining = 20.0
	// LongWindow separates windows such as the weekly one, where a short burst
	// says little about the rest of the cycle.
	LongWindow = 24 * time.Hour
)

// WindowForecast is advisory. It must never be used as quota evidence.
type WindowForecast struct {
	Status      string     `json:"status"`
	ExhaustsAt  *time.Time `json:"exhausts_at,omitempty"`
	UsedPerHour float64    `json:"used_per_hour,omitempty"`
	Confidence  string     `json:"confidence,omitempty"`
	Samples     int        `json:"samples,omitempty"`
}

// WindowInsight explains one quota window.
type WindowInsight struct {
	Group     string     `json:"group,omitempty"`
	Kind      string     `json:"kind"`
	State     string     `json:"state"`
	Remaining *float64   `json:"remaining,omitempty"`
	ResetAt   *time.Time `json:"reset_at,omitempty"`
	// Pace is used% minus elapsed%. Positive means faster than sustainable.
	Pace     *float64       `json:"pace,omitempty"`
	Forecast WindowForecast `json:"forecast"`
}

// AccountInsight is the shared reading of one account.
type AccountInsight struct {
	State      AccountState    `json:"state"`
	NextAction string          `json:"next_action"`
	NextReset  *time.Time      `json:"next_reset,omitempty"`
	Windows    []WindowInsight `json:"windows"`
}

// InsightInput carries what the view alone does not know.
type InsightInput struct {
	Authenticated bool
	Health        string
	Now           time.Time
	// Forecasts is keyed by ForecastKey. Missing entries mean too few samples.
	Forecasts map[string]WindowForecast
}

// ForecastKey identifies a window inside an account.
func ForecastKey(group, kind string) string { return group + "/" + kind }

// WindowDuration returns the length of a known quota window, or zero.
func WindowDuration(kind string) time.Duration {
	switch kind = strings.ToLower(strings.TrimSpace(kind)); {
	case strings.HasSuffix(kind, "5h"):
		return 5 * time.Hour
	case strings.HasSuffix(kind, "weekly"):
		return 7 * 24 * time.Hour
	default:
		return 0
	}
}

// BuildInsight derives the account state, pace and forecast of a quota view.
func BuildInsight(view QuotaView, in InsightInput) AccountInsight {
	now := in.Now
	out := AccountInsight{Windows: []WindowInsight{}}
	measured := HasMeasuredEvidence(view.Status)
	for _, group := range view.ModelGroups {
		for _, window := range group.Windows {
			if !measured || window.Kind == "unknown" {
				continue
			}
			insight := windowInsight(group.Key, window, view.FetchedAt, now)
			if insight.State == WindowMeasured {
				if forecast, ok := in.Forecasts[ForecastKey(group.Key, window.Kind)]; ok {
					insight.Forecast = forecast
				}
				if insight.ResetAt != nil && (out.NextReset == nil || insight.ResetAt.Before(*out.NextReset)) {
					out.NextReset = insight.ResetAt
				}
			}
			out.Windows = append(out.Windows, insight)
		}
	}
	projection := view.ProjectionAt(now, InsightStaleAfter, in.Authenticated, in.Health)
	out.State = accountState(projection, out.Windows, view.FetchedAt, now)
	if view.AvailReasons.AuthRequired || strings.EqualFold(strings.TrimSpace(view.DiagnosticCode), "AUTH_REQUIRED") {
		out.State = StateLoginRequired
	}
	out.NextAction = nextAction(out.State, view.DiagnosticCode)
	return out
}

// HasMeasuredEvidence reports whether a snapshot status carries percentages.
func HasMeasuredEvidence(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "", "UNKNOWN", "ERROR", "UNSUPPORTED":
		return false
	default:
		return true
	}
}

func windowInsight(group string, window Window, fetchedAt, now time.Time) WindowInsight {
	out := WindowInsight{Group: group, Kind: window.Kind, State: WindowMeasured, Forecast: WindowForecast{Status: ForecastInsufficient}}
	duration := WindowDuration(window.Kind)
	age := now.Sub(fetchedAt)
	switch {
	case window.ResetTime != nil && !window.ResetTime.After(now),
		window.ResetTime == nil && duration > 0 && (fetchedAt.IsZero() || age >= duration):
		// The window has rolled over since the reading. Its percentage says
		// nothing about now, not even that the new window is full.
		out.State = WindowExpired
		return out
	case window.ResetTime == nil && duration > 0 && window.Remaining >= 100 && age < InsightStaleAfter:
		out.State = WindowNotStarted
	}
	remaining := window.Remaining
	out.Remaining = &remaining
	out.ResetAt = window.ResetTime
	if out.ResetAt == nil || duration == 0 {
		return out
	}
	// Compare with the time elapsed when the percentage was read.
	elapsed := 100 * (1 - float64(out.ResetAt.Sub(fetchedAt))/float64(duration))
	minimum := 3.0
	if duration > 24*time.Hour {
		minimum = 1
	}
	if elapsed >= minimum && elapsed <= 100 {
		pace := math.Round((100-remaining-elapsed)*10) / 10
		out.Pace = &pace
	}
	return out
}

func accountState(projection QuotaProjection, windows []WindowInsight, fetchedAt, now time.Time) AccountState {
	switch projection.TruthState {
	case TruthUnauthenticated:
		return StateLoginRequired
	case TruthUnsupported:
		return StateNoData
	}
	if len(windows) == 0 {
		if projection.TruthState == TruthRateLimited {
			return StateLimited
		}
		return StateNoData
	}
	for _, window := range windows {
		if window.State == WindowExpired {
			return StateStale
		}
	}
	if fetchedAt.IsZero() || now.Sub(fetchedAt) > InsightStaleAfter {
		return StateStale
	}
	switch projection.TruthState {
	case TruthRateLimited:
		return StateLimited
	case TruthExhausted:
		return StateExhausted
	case TruthUnknown:
		return StateNoData
	}
	if groupNeedsAttention(windows) {
		return StateAttention
	}
	return StateReady
}

// groupNeedsAttention is true only when no model group is comfortable:
// independent pools do not cancel each other. In a long window a forecast only
// counts when use is ahead of the elapsed time.
func groupNeedsAttention(windows []WindowInsight) bool {
	low := map[string]bool{}
	for _, window := range windows {
		tight := window.Remaining != nil && *window.Remaining <= attentionRemaining
		low[window.Group] = low[window.Group] || tight || forecastNeedsAttention(window)
	}
	for _, needsAttention := range low {
		if !needsAttention {
			return false
		}
	}
	return len(low) > 0
}

func forecastNeedsAttention(window WindowInsight) bool {
	if window.Forecast.Status != ForecastExhausts {
		return false
	}
	return WindowDuration(window.Kind) <= LongWindow || (window.Pace != nil && *window.Pace > 0)
}

func nextAction(state AccountState, diagnostic string) string {
	switch state {
	case StateReady, StateAttention:
		return ActionUse
	case StateLoginRequired:
		return ActionLogin
	case StateExhausted, StateLimited:
		return ActionWaitReset
	}
	if strings.EqualFold(strings.TrimSpace(diagnostic), "PROFILE_LOCKED") {
		return ActionWaitSession
	}
	return ActionRefresh
}
