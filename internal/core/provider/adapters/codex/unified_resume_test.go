package codex

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUnifiedResumeDiscoversAccountsAndUnindexedLegacySessions(t *testing.T) {
	data, host, cfg := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("NEXUS_CONFIG_DIR", cfg)
	t.Setenv("NEXUS_REAL_HOME", host)
	t.Setenv("AI_REAL_HOME", host)
	profiles := filepath.Join(data, "profiles", "codex")
	for _, p := range []struct{ name, account, email string }{
		{"sistemas", "account-sistemas", "sistemas@example.test"},
		{"alias", "account-sistemas", "sistemas@example.test"},
		{"edu", "account-edu", "edu@example.test"},
	} {
		root := filepath.Join(profiles, p.name)
		if err := os.MkdirAll(root, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(fmt.Sprintf(`{"provider":"codex","name":%q}`, p.name)), 0600); err != nil {
			t.Fatal(err)
		}
		writeAuth(t, filepath.Join(root, "home", "auth.json"), p.account, p.email)
	}
	ids := []string{"aaaaaaaa-1111-4111-8111-111111111111", "bbbbbbbb-2222-4222-8222-222222222222", "cccccccc-3333-4333-8333-333333333333"}
	for i, item := range []struct{ home, cwd string }{
		{filepath.Join(profiles, "sistemas", "home"), "/projects/one"},
		{filepath.Join(profiles, "edu", "home"), "/projects/two"},
		{filepath.Join(host, ".codex-accounts", "old"), "/projects/legacy"},
	} {
		if i == 2 {
			writeAuth(t, filepath.Join(item.home, "auth.json"), "account-sistemas", "sistemas@example.test")
		}
		path := filepath.Join(item.home, "sessions", "2020", "01", "01", "rollout-2020-01-01T00-00-00-"+ids[i]+".jsonl")
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf("{\"timestamp\":\"2020-01-01T00:00:00Z\",\"type\":\"session_meta\",\"payload\":{\"id\":%q,\"cwd\":%q}}\n", ids[i], item.cwd)
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, time.Unix(int64(100+i), 0), time.Unix(int64(100+i), 0)); err != nil {
			t.Fatal(err)
		}
	}
	index := fmt.Sprintf("{\"id\":%q,\"thread_name\":\"Plano de conta\",\"updated_at\":\"2025-01-01T00:00:00Z\"}\n", ids[0])
	if err := os.WriteFile(filepath.Join(profiles, "sistemas", "home", "session_index.jsonl"), []byte(index), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := ListUnifiedResumeSessions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d sessions: %+v", len(got), got)
	}
	byID := make(map[string]UnifiedResumeSession)
	for _, s := range got {
		byID[s.ID] = s
	}
	if s := byID[ids[0]]; s.Title != "Plano de conta" || s.Workspace != "/projects/one" || s.Account != "sistemas@example.test" || s.Profile != "sistemas" {
		t.Fatalf("indexed origin: %+v", s)
	}
	if s := byID[ids[1]]; s.Profile != "edu" || s.Workspace != "/projects/two" || s.UnavailableReason != "" {
		t.Fatalf("other account: %+v", s)
	}
	if s := byID[ids[2]]; s.Account != "sistemas@example.test" || s.Profile == "" || s.UnavailableReason != "" {
		t.Fatalf("legacy recovery: %+v", s)
	}
}

func TestUnifiedResumeReadsSQLiteTitlesWithoutJSONIndex(t *testing.T) {
	data, host := t.TempDir(), t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", host)
	root := filepath.Join(data, "profiles", "codex", "work")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"work"}`), 0600); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "home")
	writeAuth(t, filepath.Join(home, "auth.json"), "account-work", "work@example.test")
	id := "aaaaaaaa-1111-4111-8111-111111111111"
	writeDiscoveryRollout(t, filepath.Join(home, "sessions"), "rollout-2020-01-01T00-00-00-"+id+".jsonl", "/project", time.Now())
	db, err := sql.Open("sqlite", filepath.Join(home, "state_5.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE threads (id TEXT, title TEXT, cwd TEXT, updated_at INTEGER)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO threads VALUES (?, ?, ?, ?)`, id, "Título pesquisável", "/project", 1700000000); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	list, err := ListUnifiedResumeSessions(context.Background())
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %+v %v", list, err)
	}
	if list[0].Title != "Título pesquisável" {
		t.Fatalf("sqlite title lost: %+v", list[0])
	}
}

func TestUnifiedResumeReadsCompressedSessionsFromTheDatabase(t *testing.T) {
	homes := newAccounts(t, "a", "b")
	id := "aaaaaaaa-1111-4111-8111-111111111111"
	sub := "bbbbbbbb-2222-4222-8222-222222222222"
	for _, s := range []string{id, sub} {
		writeFile(t, rolloutFile(homes["a"], s)+".zst", "not readable without zstd", time.Unix(1700000000, 0))
	}
	db, err := sql.Open("sqlite", filepath.Join(homes["a"], "state_5.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`CREATE TABLE threads (id TEXT, title TEXT, cwd TEXT, updated_at INTEGER, source TEXT, thread_source TEXT, creator_account_id TEXT)`,
		`INSERT INTO threads VALUES ('` + id + `', 'Conversa antiga', '/project', 1700000000, 'cli', 'user', 'account-b')`,
		`INSERT INTO threads VALUES ('` + sub + `', 'Subagente', '/project', 1700000000, '{"subagent":{}}', 'subagent', NULL)`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	_ = db.Close()
	list, err := ListUnifiedResumeSessions(context.Background())
	if err != nil || len(list) != 2 {
		t.Fatalf("list: %+v %v", list, err)
	}
	for _, s := range list {
		if s.ID == sub && !s.Automation {
			t.Fatalf("subagent listed as a person's conversation: %+v", s)
		}
		if s.ID == id && (s.Title != "Conversa antiga" || s.Workspace != "/project" || s.UnavailableReason != "" ||
			s.Automation || s.Account != "b@example.test" || s.Profile != "b") {
			t.Fatalf("compressed conversation: %+v", s)
		}
	}
}

func TestUnifiedResumeMergesCopiesIntoTheMostCompleteOne(t *testing.T) {
	homes := newAccounts(t, "a", "b")
	id := "aaaaaaaa-1111-4111-8111-111111111111"
	head := `{"type":"session_meta","payload":{"cwd":"/project","source":"cli","creator_account_id":"account-a"}}` + "\n"
	writeFile(t, rolloutFile(homes["a"], id), head, time.Unix(200, 0))
	writeFile(t, rolloutFile(homes["b"], id), head+"{}\n", time.Unix(100, 0))
	list, err := ListUnifiedResumeSessions(context.Background())
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %+v %v", list, err)
	}
	if got := list[0]; got.SourceHome != homes["b"] || got.Account != "a@example.test" || got.Profile != "a" || got.Diverged {
		t.Fatalf("continued copy: %+v", got)
	}
	writeFile(t, rolloutFile(homes["a"], id), head+"[]\n", time.Unix(200, 0))
	list, err = ListUnifiedResumeSessions(context.Background())
	if err != nil || len(list) != 1 || !list[0].Diverged || list[0].Profile != "a" {
		t.Fatalf("diverging copies: %+v %v", list, err)
	}
}

func TestUnifiedResumeKeepsUnknownOriginAvailable(t *testing.T) {
	homes := newAccounts(t, "a")
	if err := os.Remove(filepath.Join(homes["a"], "auth.json")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, rolloutFile(homes["a"], "aaaaaaaa-1111-4111-8111-111111111111"), "{}\n", time.Now())
	list, err := ListUnifiedResumeSessions(context.Background())
	if err != nil || len(list) != 1 || list[0].Account != unknownOrigin || list[0].UnavailableReason != "" {
		t.Fatalf("list: %+v %v", list, err)
	}
}
