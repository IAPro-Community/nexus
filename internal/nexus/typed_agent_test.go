package nexus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

const typedConversation = "0199aaaa-1111-7222-8333-444455556666"

type typedAgentFixture struct {
	service  *RuntimeApplicationService
	id       string
	current  protocol.TypedAgentData
	legacy   bool
	switched atomic.Int32
}

func newTypedAgentFixture(t *testing.T) *typedAgentFixture {
	t.Helper()
	f := &typedAgentFixture{id: fmt.Sprintf("typed-%d", time.Now().UnixNano()), current: protocol.TypedAgentData{
		ProviderID: "claude", ProviderSessionID: typedConversation, StartedAt: time.Unix(100, 50).UTC(),
		Login: registry.LoginComputer, Options: []string{"--model", "opus[1m]"}, Dropped: []string{},
	}}
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	listener, err := protocol.Listen(f.id)
	if err != nil {
		t.Fatal(err)
	}
	// On Windows the pipe library may never return from Close when it meets an
	// Accept that is just starting, as happens right after an answer.
	t.Cleanup(func() { go func() { _ = listener.Close() }() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			var request protocol.Request
			if json.NewDecoder(conn).Decode(&request) == nil {
				resp, _ := protocol.NewResponse(f.current)
				if f.legacy {
					resp = protocol.NewErrorResponse(`unknown command "typed_agent"`)
				} else if request.Command == protocol.CmdSwitchTypedAgent {
					f.switched.Add(1)
				}
				_ = json.NewEncoder(conn).Encode(resp)
			}
			_ = conn.Close()
		}
	}()
	reg := registry.NewRegistry(t.TempDir() + "/runtimes.json")
	if err := reg.Register(registry.RuntimeSession{RuntimeID: f.id, ProviderID: "shell", ProjectID: "p", State: registry.StateRunning}); err != nil {
		t.Fatal(err)
	}
	f.service = NewRuntimeApplicationService(reg, nil, nil)
	accounts, carries := connectedAccounts, carriesConversation
	connectedAccounts = func(context.Context, string) ([]TypedAgentAccount, error) {
		return []TypedAgentAccount{{ProfileID: "ia1"}, {ProfileID: "ia7", SameAsComputer: true}}, nil
	}
	carriesConversation = func(context.Context, string, string, string) string { return "" }
	t.Cleanup(func() { connectedAccounts, carriesConversation = accounts, carries })
	return f
}

func (f *typedAgentFixture) wanted() protocol.TypedAgentPayload {
	return protocol.TypedAgentPayload{ProfileID: "ia7", ProviderSessionID: f.current.ProviderSessionID, StartedAt: f.current.StartedAt}
}

func TestTypedAgentOfferShowsTheExactCommand(t *testing.T) {
	f := newTypedAgentFixture(t)
	offer, err := f.service.TypedAgent(context.Background(), f.id)
	if err != nil || len(offer.Accounts) != 2 {
		t.Fatalf("offer=%+v err=%v", offer, err)
	}
	if !offer.Accounts[0].Suggested || offer.Accounts[1].Suggested || !offer.Accounts[1].SameAsComputer {
		t.Fatalf("accounts=%+v", offer.Accounts)
	}
	if got := offer.Accounts[1].Command; got != "nexus claude:ia7 --resume "+typedConversation+" --model 'opus[1m]'" {
		t.Fatalf("command=%q", got)
	}
	if f.switched.Load() != 0 {
		t.Fatal("looking changed something")
	}
}

func TestSwitchTypedAgentRefusesBeforeClosingAnything(t *testing.T) {
	cases := map[string]struct {
		prepare func(*typedAgentFixture, *protocol.TypedAgentPayload)
		code    string
	}{
		"busy":            {func(f *typedAgentFixture, _ *protocol.TypedAgentPayload) { f.current.Blocked = protocol.TypedAgentBusy }, protocol.TypedAgentBusy},
		"another agent":   {func(_ *typedAgentFixture, w *protocol.TypedAgentPayload) { w.StartedAt = w.StartedAt.Add(1) }, protocol.TypedAgentChanged},
		"another talk":    {func(_ *typedAgentFixture, w *protocol.TypedAgentPayload) { w.ProviderSessionID = "x" }, protocol.TypedAgentChanged},
		"signed out":      {func(_ *typedAgentFixture, w *protocol.TypedAgentPayload) { w.ProfileID = "ia9" }, protocol.TypedAgentAccount},
		"invalid account": {func(_ *typedAgentFixture, w *protocol.TypedAgentPayload) { w.ProfileID = "a;b" }, protocol.TypedAgentAccount},
		"older terminal":  {func(f *typedAgentFixture, _ *protocol.TypedAgentPayload) { f.legacy = true }, protocol.TypedAgentOutdated},
		"only its creator": {func(*typedAgentFixture, *protocol.TypedAgentPayload) {
			carriesConversation = refuses(protocol.TypedAgentBound)
		}, protocol.TypedAgentBound},
		"unreadable by it": {func(*typedAgentFixture, *protocol.TypedAgentPayload) {
			carriesConversation = refuses(protocol.TypedAgentUnproven)
		}, protocol.TypedAgentUnproven},
		"a Nexus agent row": {func(f *typedAgentFixture, _ *protocol.TypedAgentPayload) { f.asProvider(t, "claude", "p") }, protocol.TypedAgentChanged},
		"outside a project": {func(f *typedAgentFixture, _ *protocol.TypedAgentPayload) { f.asProvider(t, "shell", "") }, protocol.TypedAgentChanged},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := newTypedAgentFixture(t)
			wanted := f.wanted()
			c.prepare(f, &wanted)
			_, err := f.service.SwitchTypedAgent(context.Background(), f.id, wanted)
			var refused TypedAgentError
			if !errors.As(err, &refused) || refused.Code != c.code {
				t.Fatalf("err=%v, want %s", err, c.code)
			}
			if f.switched.Load() != 0 {
				t.Fatal("the terminal was asked to change")
			}
		})
	}
}

func TestSwitchTypedAgentAsksTheTerminalOnce(t *testing.T) {
	f := newTypedAgentFixture(t)
	if _, err := f.service.SwitchTypedAgent(context.Background(), f.id, f.wanted()); err != nil || f.switched.Load() != 1 {
		t.Fatalf("err=%v switched=%d", err, f.switched.Load())
	}
}

func refuses(code string) func(context.Context, string, string, string) string {
	return func(context.Context, string, string, string) string { return code }
}

func (f *typedAgentFixture) asProvider(t *testing.T, provider, project string) {
	t.Helper()
	reg := registry.NewRegistry(t.TempDir() + "/runtimes.json")
	if err := reg.Register(registry.RuntimeSession{RuntimeID: f.id, ProviderID: provider, ProjectID: project, State: registry.StateRunning}); err != nil {
		t.Fatal(err)
	}
	f.service = NewRuntimeApplicationService(reg, nil, nil)
}
