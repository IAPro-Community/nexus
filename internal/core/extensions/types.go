// Package extensions distributes approved local packages. It never evaluates
// SKILL.md, resolves a prompt, or shares credentials between accounts.
package extensions

import (
	"errors"
	"time"
)

var (
	ErrStale   = errors.New("extensions preview expired")
	ErrInvalid = errors.New("invalid extensions selection")
	ErrBusy    = errors.New("extension maintenance in progress")
)

var providers = []string{"claude", "codex", "agy", "gemini", "cursor", "opencode"}

type Policy struct {
	Automatic bool              `json:"automatic"`
	Providers []string          `json:"providers"`
	Excluded  []string          `json:"excluded"`
	Items     map[string]Choice `json:"items"`
}

type Choice struct {
	Digest string   `json:"digest"`
	Except []string `json:"except,omitempty"`
}

type Target struct {
	ID         string `json:"id"`
	Provider   string `json:"provider"`
	Name       string `json:"name"`
	home       string
	generation string
}

type Variant struct {
	Digest  string   `json:"digest"`
	Version string   `json:"version,omitempty"`
	Sources []string `json:"sources"`
	path    string
}

type Item struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Kind     string    `json:"kind"`
	Provider string    `json:"provider,omitempty"`
	Variants []Variant `json:"variants"`
}

type Action struct {
	Target string `json:"target"`
	Item   string `json:"item"`
	Status string `json:"status"`
}

type Event struct {
	At        time.Time `json:"at"`
	Operation string    `json:"operation"`
	Revision  int64     `json:"revision"`
	Changes   int       `json:"changes"`
	Pending   int       `json:"pending"`
}

type View struct {
	Revision    int64    `json:"revision"`
	Policy      Policy   `json:"policy"`
	Targets     []Target `json:"targets"`
	Items       []Item   `json:"items"`
	Actions     []Action `json:"actions"`
	History     []Event  `json:"history"`
	Warnings    []string `json:"warnings"`
	CanRollback bool     `json:"canRollback"`
	Token       string   `json:"token,omitempty"`
}

type Request struct {
	Revision  *int64  `json:"revision,omitempty"`
	Operation string  `json:"operation"`
	Policy    *Policy `json:"policy,omitempty"`
	Token     string  `json:"token,omitempty"`
}

// Receipts distinguish an existing local package from one we installed.
// Original is the immutable snapshot to restore when management ends.
type receipt struct {
	Since    int64  `json:"since"`
	Digest   string `json:"digest"`
	Original string `json:"original,omitempty"`
}
type journalEntry struct {
	Target   string `json:"target"`
	Item     string `json:"item"`
	Previous string `json:"previous"`
	Want     string `json:"want"`
	Original string `json:"original"`
	Remove   bool   `json:"remove"`
}
type manifest struct {
	ClaudePins   map[string]string             `json:"claudePins,omitempty"`
	Journal      map[string]journalEntry       `json:"journal,omitempty"`
	Replacements map[string]string             `json:"replacements,omitempty"`
	Schema       int                           `json:"schema"`
	Revision     int64                         `json:"revision"`
	Policy       Policy                        `json:"policy"`
	Previous     *Policy                       `json:"previous,omitempty"`
	Owned        map[string]map[string]receipt `json:"owned"`
	History      []Event                       `json:"history"`
	Last         []Action                      `json:"last"`
}

func defaults() manifest {
	return manifest{Schema: 1, Policy: Policy{Providers: []string{"claude", "codex"}, Items: map[string]Choice{}}, Owned: map[string]map[string]receipt{}}
}

type library struct {
	claudeCommits map[string]string
	dir           string
	state         manifest
	targets       []Target
	items         map[string]*Item
	observed      map[string]map[string]string
	warnings      []string
}

func (t Target) destination() string {
	if t.Provider == "claude" {
		return ".claude/skills"
	}
	return ".agents/skills"
}
