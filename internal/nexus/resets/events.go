package resets

import (
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/reset"
	"github.com/IAPro-Community/nexus/internal/localization"
)

type Event struct {
	ID        int64   `json:"id"`
	Account   string  `json:"account"`
	Kind      string  `json:"kind"`
	At        int64   `json:"at"`
	Amount    int     `json:"amount"`
	Recovered float64 `json:"recovered"`
}
type Report struct {
	Received  int     `json:"received"`
	Used      int     `json:"used"`
	Expired   int     `json:"expired"`
	Restored  int     `json:"restored"`
	Recovered float64 `json:"recovered"`
}

// accountTitle says which account a notice is about. It can show on a locked
// screen, so an account named after an e-mail keeps only the part before "@".
func accountTitle(provider, account string) string {
	account, _, _ = strings.Cut(account, "@")
	if provider == "" || account == "" {
		return localization.T("resets.title")
	}
	return strings.ToUpper(provider[:1]) + provider[1:] + " · " + account
}

func deliver(e Event) bool {
	provider, account, _ := strings.Cut(e.Account, ":")
	title := accountTitle(provider, account)
	body := localization.T("resets." + e.Kind)
	tag := "resets-" + reset.Hash(e)[:24]
	events.DefaultBus().Publish(events.NewEvent("", provider, account, events.EventQuotaReset, body, map[string]any{"kind": e.Kind, "account": e.Account, "tag": tag, "title": title}))
	if !notify.CategoryEnabled(notify.CategoryActionRequired) {
		return false
	}
	if notify.ShouldSuppressFallback(notify.CategoryActionRequired) {
		return !notify.CurrentNexHubStatus().DoNotDisturb
	}
	n := notify.Default()
	return notify.IsAvailable(n) && n.Notify(notify.Payload{Category: notify.CategoryActionRequired, Title: title, Body: body, Tag: tag, EpisodeKey: tag}) == nil
}

func (s *Service) record(e Event, key string) bool {
	if e.Amount == 0 {
		e.Amount = 1
	}
	e.At = s.now().Unix()
	err := s.db.QueryRow(`INSERT OR IGNORE INTO reset_events(fingerprint,profile,kind,occurred,amount,recovered) VALUES(?,?,?,?,?,?) RETURNING id`,
		reset.Hash([]string{key, e.Kind}), e.Account, e.Kind, e.At, e.Amount, e.Recovered).Scan(&e.ID)
	if err != nil {
		return false
	}
	return s.notify(e)
}

func (s *Service) alerts(p model.Profile, prev, snap reset.Snapshot) {
	now := s.now()
	if snap.Status == "surface" && prev.Status != "surface" {
		s.record(Event{Account: name(p), Kind: "website"}, p.Provider+now.Format("2006-01-02"))
	}
	if snap.Status == reset.Login || snap.Status == reset.Mismatch {
		s.record(Event{Account: name(p), Kind: "attention"}, name(p)+now.Format("2006-01-02"))
	}
	if snap.Status != reset.Ready {
		return
	}
	for _, g := range snap.Grants {
		key := reset.Hash([]any{snap.Identity, g.Key, g.Expires})
		s.record(Event{Account: name(p), Kind: "received", Amount: g.Count}, key)
		if g.Expires == 0 {
			continue
		}
		left := time.Unix(g.Expires, 0).Sub(now)
		var kind string
		switch {
		case left <= 0:
			continue
		case left <= time.Hour:
			kind = "hour"
		case left <= 6*time.Hour:
			kind = "six"
		case left <= 24*time.Hour:
			kind = "day"
		default:
			continue
		}
		s.record(Event{Account: name(p), Kind: kind}, key)
	}
	if prev.Identity != snap.Identity {
		return
	}
	for _, g := range prev.Grants {
		if g.Expires == 0 || g.Expires > now.Unix() {
			continue
		}
		var attempted bool
		err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM reset_attempts WHERE identity=? AND balance=? AND outcome!='refused')", snap.Identity, balance(&g)).Scan(&attempted)
		if err == nil && !attempted {
			s.record(Event{Account: name(p), Kind: "expired", Amount: g.Count}, reset.Hash([]any{snap.Identity, g.Key, g.Expires}))
		}
	}
}

func (s *Service) history() ([]Event, Report, error) {
	var report Report
	now := s.now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	err := s.db.QueryRow(`SELECT coalesce(sum(amount) FILTER(WHERE kind='received'),0),coalesce(sum(amount) FILTER(WHERE kind='used'),0),
 coalesce(sum(amount) FILTER(WHERE kind='expired'),0),coalesce(sum(amount) FILTER(WHERE kind='restored'),0),coalesce(sum(recovered),0)
 FROM reset_events WHERE occurred>=?`, start.Unix()).Scan(&report.Received, &report.Used, &report.Expired, &report.Restored, &report.Recovered)
	if err != nil {
		return nil, report, err
	}
	rows, err := s.db.Query("SELECT id,profile,kind,occurred,amount,recovered FROM reset_events ORDER BY id DESC LIMIT 100")
	if err != nil {
		return nil, report, err
	}
	defer rows.Close()
	var history []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.Account, &e.Kind, &e.At, &e.Amount, &e.Recovered); err != nil {
			return nil, report, err
		}
		history = append(history, e)
	}
	return history, report, rows.Err()
}
