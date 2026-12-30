package capacitymonitor

import (
	"errors"
	"math"
	"sort"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// PaceForecast is an advisory projection of recent used-percent movement.
// Its estimates must never be fed back as authoritative quota evidence.
type PaceForecast struct {
	Status               string     `json:"status"` // RISING, RESET_FIRST or STABLE
	Confidence           string     `json:"confidence"`
	Samples              int        `json:"samples"`
	UsedPerHour          float64    `json:"used_per_hour"`
	ExhaustsAt           *time.Time `json:"exhausts_at,omitempty"`
	ResetAt              time.Time  `json:"reset_at"`
	ProjectedUsedAtReset float64    `json:"projected_used_at_reset"`
}

// Shortest history that supports a projection. A weekly window needs half a
// day, or a short burst would be read as the pace of the whole week.
const (
	shortWindowMinSpan = 10 * time.Minute
	longWindowMinSpan  = 12 * time.Hour
)

func minimumPaceSpan(kind string) time.Duration {
	if quota.WindowDuration(kind) > quota.LongWindow {
		return longWindowMinSpan
	}
	return shortWindowMinSpan
}

// PredictPace requires >= 3 fresh samples spanning minimumPaceSpan from a
// single provider/profile/account/group/window/reset cycle. It rejects usage
// decreases, resets and ambiguous data instead of making invented estimates.
func PredictPace(samples []store.CapacityPaceSample, now time.Time) *PaceForecast {
	if len(samples) < 3 {
		return nil
	}
	list := append([]store.CapacityPaceSample(nil), samples...)
	sort.Slice(list, func(i, j int) bool { return list[i].ObservedAt.Before(list[j].ObservedAt) })
	first, last := list[0], list[len(list)-1]
	if first.AccountScope == "" || first.Provider == "" || first.Profile == "" ||
		first.WindowKind == "" || first.ResetAt.IsZero() || !first.ResetAt.After(now) ||
		last.ObservedAt.After(now.Add(time.Minute)) || now.Sub(last.ObservedAt) > 10*time.Minute {
		return nil
	}
	for i, sample := range list {
		if sample.Provider != first.Provider || sample.Profile != first.Profile ||
			sample.AccountScope != first.AccountScope || sample.QuotaGroup != first.QuotaGroup ||
			sample.WindowKind != first.WindowKind || !sample.ResetAt.Equal(first.ResetAt) ||
			sample.ObservedAt.After(now.Add(time.Minute)) || sample.ObservedAt.Before(now.Add(-24*time.Hour)) ||
			math.IsNaN(sample.UsedPercent) || math.IsInf(sample.UsedPercent, 0) ||
			sample.UsedPercent < 0 || sample.UsedPercent > 100 {
			return nil
		}
		if i > 0 && sample.UsedPercent < list[i-1].UsedPercent-1 {
			return nil // refill or changed semantics, even within the same reset cycle
		}
	}
	span := last.ObservedAt.Sub(first.ObservedAt)
	if span < minimumPaceSpan(first.WindowKind) {
		return nil
	}
	perHour := (last.UsedPercent - first.UsedPercent) / span.Hours()
	if perHour < 0 || math.IsNaN(perHour) || math.IsInf(perHour, 0) {
		return nil
	}
	confidence := "LOW"
	if len(list) >= 4 && span >= 20*time.Minute {
		confidence = "MEDIUM"
	}
	if len(list) >= 6 && span >= 30*time.Minute {
		confidence = "HIGH"
	}
	forecast := &PaceForecast{Status: "STABLE", Confidence: confidence, Samples: len(list),
		UsedPerHour: math.Round(perHour*100) / 100, ResetAt: first.ResetAt,
		ProjectedUsedAtReset: math.Round((last.UsedPercent+perHour*first.ResetAt.Sub(last.ObservedAt).Hours())*100) / 100}
	if perHour < 0.1 || last.UsedPercent >= 100 {
		return forecast
	}
	hours := (100 - last.UsedPercent) / perHour
	if hours <= 0 || hours > 24*365 {
		return forecast
	}
	exhaustsAt := last.ObservedAt.Add(time.Duration(hours * float64(time.Hour)))
	if !exhaustsAt.After(now) {
		return forecast
	}
	if exhaustsAt.Before(first.ResetAt) {
		forecast.Status = "RISING"
		forecast.ExhaustsAt = &exhaustsAt
	} else {
		forecast.Status = "RESET_FIRST"
	}
	return forecast
}

// ForecastForObservation selects exactly the reset cycle and account that
// produced the currently displayed observation, live or recently cached. Older identities and
// older cycles can never appear as a current projection.
func ForecastForObservation(all []store.CapacityPaceSample, current store.ObservationRecord, now time.Time) *PaceForecast {
	if current.AccountScope == "" || !trustedPaceStatus(model.UsageStatus(current.Status)) ||
		current.FetchedAt.IsZero() || current.FetchedAt.After(now.Add(time.Minute)) ||
		now.Sub(current.FetchedAt) > 10*time.Minute {
		return nil
	}
	var cycle time.Time
	var latest time.Time
	for _, v := range all {
		if v.Provider != current.Provider || v.Profile != current.Profile ||
			v.AccountScope != current.AccountScope || v.QuotaGroup != current.QuotaGroup ||
			v.WindowKind != current.WindowKind || !v.ResetAt.After(now) ||
			(current.ResetAt != nil && !store.SameCapacityCycle(v.ResetAt, *current.ResetAt)) {
			continue
		}
		if v.ObservedAt.After(latest) &&
			!v.ObservedAt.Before(current.FetchedAt.Add(-10*time.Minute)) &&
			!v.ObservedAt.After(current.FetchedAt.Add(time.Minute)) {
			latest = v.ObservedAt
			cycle = v.ResetAt
		}
	}
	if cycle.IsZero() || current.UsedPercent == nil {
		return nil
	}
	// The newest bucket must agree with the live quota reading; otherwise
	// an abrupt provider update may make an old slope misleading.
	for _, v := range all {
		if v.Provider == current.Provider && v.Profile == current.Profile &&
			v.AccountScope == current.AccountScope && v.QuotaGroup == current.QuotaGroup &&
			v.WindowKind == current.WindowKind && v.ResetAt.Equal(cycle) &&
			v.ObservedAt.Equal(latest) && math.Abs(v.UsedPercent-*current.UsedPercent) > 5 {
			return nil
		}
	}
	selected := make([]store.CapacityPaceSample, 0, 16)
	for _, v := range all {
		if v.Provider == current.Provider && v.Profile == current.Profile &&
			v.AccountScope == current.AccountScope && v.QuotaGroup == current.QuotaGroup &&
			v.WindowKind == current.WindowKind && v.ResetAt.Equal(cycle) {
			selected = append(selected, v)
		}
	}
	return PredictPace(selected, now)
}

// paceEvidenceMaxAge bounds how old a reading may be and still be recorded or
// projected. The original FetchedAt is always kept.
const paceEvidenceMaxAge = 10 * time.Minute

// trustedPaceStatus accepts a cached copy of a live reading: the capacity probe
// labels every reading CACHED on purpose, so requiring LIVE recorded nothing.
func trustedPaceStatus(status model.UsageStatus) bool {
	switch normalizeStatus(status) {
	case string(model.UsageLive), string(model.UsageCached):
		return true
	default:
		return false
	}
}

// PaceSamples extracts the history points of one reading. Estimated,
// rate-limited, unattributed or old readings produce none.
func PaceSamples(snap model.UsageSnapshot, now time.Time) []store.CapacityPaceSample {
	scope := scopeKey(snap.AccountScope)
	if scope == "" || !trustedPaceStatus(snap.Status) || !trustedPaceSource(snap.Source) ||
		snap.FetchedAt.IsZero() || snap.FetchedAt.After(now.Add(time.Minute)) ||
		now.Sub(snap.FetchedAt) > paceEvidenceMaxAge {
		return nil
	}
	samples := make([]store.CapacityPaceSample, 0, len(snap.Windows))
	for _, w := range snap.Windows {
		if w.ResetTime == nil || w.UsedPercent == nil {
			continue
		}
		samples = append(samples, store.CapacityPaceSample{
			Provider: snap.ProviderID, Profile: snap.ProfileID, AccountScope: scope,
			QuotaGroup: w.Group, WindowKind: w.Kind, ResetAt: *w.ResetTime,
			ObservedAt: snap.FetchedAt, UsedPercent: *w.UsedPercent, Source: string(snap.Source),
		})
	}
	return samples
}

// RecordPace stores the history points of one reading. The reset time identifies
// the cycle, so small differences between readings keep the first one seen.
func RecordPace(st *store.Store, snap model.UsageSnapshot, now time.Time) error {
	var errs []error
	for _, sample := range PaceSamples(snap, now) {
		known, err := st.LatestCapacityReset(sample)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !known.IsZero() && store.SameCapacityCycle(known, sample.ResetAt) {
			sample.ResetAt = known
		}
		errs = append(errs, st.RecordCapacityPaceSample(sample))
	}
	return errors.Join(errs...)
}

// ForecastsForSnapshot projects every window of a reading, keyed by
// quota.ForecastKey. Windows without enough history are absent.
func ForecastsForSnapshot(st *store.Store, snap model.UsageSnapshot, now time.Time) map[string]quota.WindowForecast {
	forecasts := map[string]quota.WindowForecast{}
	for _, sample := range PaceSamples(snap, now) {
		observation := store.ObservationRecord{
			Provider: sample.Provider, Profile: sample.Profile, AccountScope: sample.AccountScope,
			QuotaGroup: sample.QuotaGroup, WindowKind: sample.WindowKind, Status: string(snap.Status),
			Source: sample.Source, UsedPercent: &sample.UsedPercent, FetchedAt: sample.ObservedAt, ResetAt: &sample.ResetAt,
		}
		history, err := st.ListCapacityPaceSamplesForResource(observation, now.Add(-24*time.Hour))
		if err != nil {
			continue
		}
		if forecast := ForecastForObservation(history, observation, now); forecast != nil {
			forecasts[quota.ForecastKey(sample.QuotaGroup, sample.WindowKind)] = forecast.Window()
		}
	}
	return forecasts
}

// Window converts the projection to the vocabulary shared by every surface.
func (f *PaceForecast) Window() quota.WindowForecast {
	if f == nil {
		return quota.WindowForecast{Status: quota.ForecastInsufficient}
	}
	status := quota.ForecastLasts
	if f.Status == "RISING" {
		status = quota.ForecastExhausts
	}
	return quota.WindowForecast{Status: status, ExhaustsAt: f.ExhaustsAt, UsedPerHour: f.UsedPerHour, Confidence: f.Confidence, Samples: f.Samples}
}

// Pace sampling requires a provider-sourced observation. Local-file,
// inferred and unattributed observations cannot seed a reliable slope.
func trustedPaceSource(source model.UsageSource) bool {
	switch source {
	case model.SourceOfficialAPI, model.SourceCLIOutput, model.SourceResponseHeader:
		return true
	default:
		return false
	}
}
