package store

import (
	"context"
	"fmt"
	"time"
)

// ListNexActivity reads durable observations without exposing event payloads.
// Capacity alerts have no project identity and belong only in the global view.
func (s *Store) ListNexActivity(ctx context.Context, projectID, kind string, since, until time.Time, limit int) ([]EventMetadata, error) {
	if limit < 1 || limit > 100 {
		return nil, fmt.Errorf("invalid activity limit")
	}
	switch kind {
	case "resume", "attention", "decisions", "missions", "alerts":
	default:
		return nil, fmt.Errorf("invalid activity kind")
	}
	rows, err := s.db.QueryContext(ctx, `WITH activity(id,project,source,kind,ts,summary) AS (
 SELECT d.id,r.project_id,'mission_intervention_resolutions','decision',d.resolved_at,d.option_id
 FROM mission_intervention_resolutions d JOIN mission_runs r ON r.id=d.run_id
 WHERE ?1 IN ('resume','attention','decisions')
 UNION ALL
 SELECT e.id,r.project_id,'mission_run_events',e.event_type,e.created_at,e.run_id
 FROM mission_run_events e JOIN mission_runs r ON r.id=e.run_id
 WHERE ?1 IN ('resume','attention','missions')
 UNION ALL
 SELECT id,project_id,'mission_runs',state,updated_at,id FROM mission_runs
 WHERE ?1 IN ('resume','attention','missions')
 UNION ALL
 SELECT id,'','capacity_events',event_type,emitted_at,provider || ' · ' || severity FROM capacity_events
 WHERE ?2='' AND ?1 IN ('resume','attention','alerts')
 )
 SELECT id,project,source,kind,ts,summary FROM activity
 WHERE (?2='' OR project=?2) AND (?3='' OR julianday(ts)>=julianday(?3))
 AND (?4='' OR julianday(ts)<julianday(?4))
 ORDER BY julianday(ts) DESC,source,id LIMIT ?5`, kind, projectID, nexTimeBound(since), nexTimeBound(until), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []EventMetadata{}
	for rows.Next() {
		var event EventMetadata
		var stamp string
		if err := rows.Scan(&event.ID, &event.ProjectID, &event.Source, &event.Kind, &stamp, &event.Summary); err != nil {
			return nil, err
		}
		event.Timestamp, err = time.Parse(time.RFC3339Nano, stamp)
		if err != nil {
			return nil, err
		}
		event.Summary = event.Kind + " · " + event.Summary
		events = append(events, event)
	}
	return events, rows.Err()
}

func nexTimeBound(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return formatStoreTime(at)
}
