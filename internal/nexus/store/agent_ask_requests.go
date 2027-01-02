package store

import (
	"fmt"
	"time"
)

// agentAskRetention bounds how long a repeated request is recognized.
const agentAskRetention = 7 * 24 * time.Hour

// AgentAskAdmission is what is already known about a request ID.
type AgentAskAdmission struct {
	// Admitted means this caller owns the request and must dispatch it.
	Admitted bool
	// RequestHash is the hash stored by whoever admitted the ID first.
	RequestHash string
	// ResultJSON is empty while the delivery is unconfirmed.
	ResultJSON string
}

// AdmitAgentAsk claims requestID for one dispatch. It survives restarts, so a
// client repeating a request after a lost response never dispatches twice.
func (s *Store) AdmitAgentAsk(agentID, requestID, requestHash string) (AgentAskAdmission, error) {
	now := time.Now().UTC()
	if _, err := s.db.Exec(`DELETE FROM agent_ask_requests WHERE created_at < ?`,
		now.Add(-agentAskRetention).Unix()); err != nil {
		return AgentAskAdmission{}, fmt.Errorf("expire agent requests: %w", err)
	}
	inserted, err := s.db.Exec(
		`INSERT OR IGNORE INTO agent_ask_requests(agent_id, request_id, request_hash, created_at)
		 VALUES(?,?,?,?)`, agentID, requestID, requestHash, now.Unix())
	if err != nil {
		return AgentAskAdmission{}, fmt.Errorf("admit agent request: %w", err)
	}
	if rows, err := inserted.RowsAffected(); err != nil {
		return AgentAskAdmission{}, fmt.Errorf("admit agent request: %w", err)
	} else if rows == 1 {
		return AgentAskAdmission{Admitted: true, RequestHash: requestHash}, nil
	}
	known := AgentAskAdmission{}
	if err := s.db.QueryRow(
		`SELECT request_hash, result_json FROM agent_ask_requests WHERE agent_id=? AND request_id=?`,
		agentID, requestID).Scan(&known.RequestHash, &known.ResultJSON); err != nil {
		return AgentAskAdmission{}, fmt.Errorf("read agent request: %w", err)
	}
	return known, nil
}

// CompleteAgentAsk records the answer a repeated request must receive.
func (s *Store) CompleteAgentAsk(agentID, requestID, resultJSON string) error {
	_, err := s.db.Exec(
		`UPDATE agent_ask_requests SET result_json=? WHERE agent_id=? AND request_id=?`,
		resultJSON, agentID, requestID)
	if err != nil {
		return fmt.Errorf("complete agent request: %w", err)
	}
	return nil
}

// ReleaseAgentAsk frees an ID whose request certainly never reached the agent.
func (s *Store) ReleaseAgentAsk(agentID, requestID string) error {
	_, err := s.db.Exec(
		`DELETE FROM agent_ask_requests WHERE agent_id=? AND request_id=?`, agentID, requestID)
	if err != nil {
		return fmt.Errorf("release agent request: %w", err)
	}
	return nil
}
