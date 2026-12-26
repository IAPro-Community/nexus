//go:build linux

package security

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/godbus/dbus/v5"
)

// fakeCallResult is a canned D-Bus reply body for one method.
type fakeCallResult struct {
	body []any
	err  error
}

type fakeBusObject struct {
	results map[string]fakeCallResult
}

func (o *fakeBusObject) CallWithContext(ctx context.Context, method string, _ dbus.Flags, _ ...any) *dbus.Call {
	if err := ctx.Err(); err != nil {
		return &dbus.Call{Err: err}
	}
	result, ok := o.results[method]
	if !ok {
		return &dbus.Call{Err: fmt.Errorf("unexpected call %s", method)}
	}
	if result.err != nil {
		return &dbus.Call{Err: result.err}
	}
	return &dbus.Call{Body: result.body}
}

type fakeBusConn struct {
	mu       sync.Mutex
	objects  map[dbus.ObjectPath]*fakeBusObject
	signals  []chan<- *dbus.Signal
	pending  *dbus.Signal
	closed   int
	matchErr error
}

func (c *fakeBusConn) Object(_ string, path dbus.ObjectPath) secretServiceObject {
	c.mu.Lock()
	defer c.mu.Unlock()
	if object, ok := c.objects[path]; ok {
		return object
	}
	object := &fakeBusObject{results: map[string]fakeCallResult{}}
	c.objects[path] = object
	return object
}

func (c *fakeBusConn) Signal(ch chan<- *dbus.Signal) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.signals = append(c.signals, ch)
}

func (c *fakeBusConn) RemoveSignal(ch chan<- *dbus.Signal) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, registered := range c.signals {
		if registered == ch {
			c.signals = append(c.signals[:i], c.signals[i+1:]...)
			return
		}
	}
}

// AddMatchSignal delivers the pending completion so resolvePrompt can finish
// without a live prompt service.
func (c *fakeBusConn) AddMatchSignal(_ ...dbus.MatchOption) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.matchErr != nil {
		return c.matchErr
	}
	pending := c.pending
	c.pending = nil
	if pending == nil {
		return nil
	}
	for _, ch := range c.signals {
		select {
		case ch <- pending:
		default:
		}
	}
	return nil
}

func (c *fakeBusConn) RemoveMatchSignal(_ ...dbus.MatchOption) error { return nil }

func (c *fakeBusConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed++
	return nil
}

func (c *fakeBusConn) closedCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

const (
	fakeCollection = dbus.ObjectPath("/org/freedesktop/secrets/collection/login")
	fakeItem       = dbus.ObjectPath("/org/freedesktop/secrets/collection/login/item/1")
	fakePrompt     = dbus.ObjectPath("/org/freedesktop/secrets/prompt/1")
	fakeSession    = dbus.ObjectPath("/org/freedesktop/secrets/session/1")
)

// newFakeKeyring wires the canned replies the production flow reads.
func newFakeKeyring(t *testing.T) (*secretServiceKeyring, *fakeBusConn) {
	t.Helper()
	conn := &fakeBusConn{objects: map[dbus.ObjectPath]*fakeBusObject{}}
	service := conn.Object(secretServiceName, secretServicePath).(*fakeBusObject)
	service.results[secretServiceIface+".ReadAlias"] = fakeCallResult{body: []any{fakeCollection}}
	service.results[secretServiceIface+".Unlock"] = fakeCallResult{body: []any{
		[]dbus.ObjectPath{fakeCollection}, dbus.ObjectPath("/"),
	}}
	return &secretServiceKeyring{conn: conn, service: service, session: fakeSession}, conn
}

func TestSecretServiceGetMapsExhaustiveSearchToMissing(t *testing.T) {
	keyring, conn := newFakeKeyring(t)
	collection := conn.Object(secretServiceName, fakeCollection).(*fakeBusObject)
	collection.results[secretCollectionIface+".SearchItems"] = fakeCallResult{body: []any{[]dbus.ObjectPath{}}}

	if _, err := keyring.Get(context.Background(), "account"); !nativeRemoteKeyringMissing(err) {
		t.Fatalf("empty search must map to the missing sentinel, got %v", err)
	}
}

func TestSecretServiceGetSkipsEmptyAndRejectsForeignSession(t *testing.T) {
	keyring, conn := newFakeKeyring(t)
	otherItem := dbus.ObjectPath("/org/freedesktop/secrets/collection/login/item/2")
	collection := conn.Object(secretServiceName, fakeCollection).(*fakeBusObject)
	collection.results[secretCollectionIface+".SearchItems"] = fakeCallResult{body: []any{
		[]dbus.ObjectPath{fakeItem, otherItem},
	}}
	first := conn.Object(secretServiceName, fakeItem).(*fakeBusObject)
	first.results[secretItemIface+".GetSecret"] = fakeCallResult{body: []any{secretServiceSecret{Session: fakeSession}}}
	second := conn.Object(secretServiceName, otherItem).(*fakeBusObject)
	second.results[secretItemIface+".GetSecret"] = fakeCallResult{body: []any{
		secretServiceSecret{Session: dbus.ObjectPath("/other/session"), Value: []byte("secret")},
	}}

	value, err := keyring.Get(context.Background(), "account")
	if err == nil {
		t.Fatalf("foreign-session secret must fail closed, got %q", value)
	}
	if nativeRemoteKeyringMissing(err) {
		t.Fatal("a service failure must not be mistaken for a missing identity")
	}
}

func TestSecretServiceGetReturnsStoredSecret(t *testing.T) {
	keyring, conn := newFakeKeyring(t)
	collection := conn.Object(secretServiceName, fakeCollection).(*fakeBusObject)
	collection.results[secretCollectionIface+".SearchItems"] = fakeCallResult{body: []any{[]dbus.ObjectPath{fakeItem}}}
	item := conn.Object(secretServiceName, fakeItem).(*fakeBusObject)
	item.results[secretItemIface+".GetSecret"] = fakeCallResult{body: []any{
		secretServiceSecret{Session: fakeSession, Value: []byte("payload")},
	}}

	value, err := keyring.Get(context.Background(), "account")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if string(value) != "payload" {
		t.Fatalf("unexpected secret %q", value)
	}
}

func TestSecretServiceSetRejectsEmptyCreatedItem(t *testing.T) {
	keyring, conn := newFakeKeyring(t)
	collection := conn.Object(secretServiceName, fakeCollection).(*fakeBusObject)
	collection.results[secretCollectionIface+".CreateItem"] = fakeCallResult{body: []any{
		dbus.ObjectPath(""), dbus.ObjectPath("/"),
	}}

	if err := keyring.Set(context.Background(), "account", []byte("payload")); err == nil {
		t.Fatal("empty created item must be reported as a failure")
	}
}

func TestSecretServiceSetVerifiesStoredPayload(t *testing.T) {
	keyring, conn := newFakeKeyring(t)
	collection := conn.Object(secretServiceName, fakeCollection).(*fakeBusObject)
	collection.results[secretCollectionIface+".CreateItem"] = fakeCallResult{body: []any{
		fakeItem, dbus.ObjectPath("/"),
	}}
	item := conn.Object(secretServiceName, fakeItem).(*fakeBusObject)
	item.results[secretItemIface+".GetSecret"] = fakeCallResult{body: []any{
		secretServiceSecret{Session: fakeSession, Value: []byte("different")},
	}}

	err := keyring.Set(context.Background(), "account", []byte("payload"))
	if err == nil {
		t.Fatal("create-only write must verify the stored payload")
	}
}

func TestSecretServiceSetSucceedsWhenPayloadMatches(t *testing.T) {
	keyring, conn := newFakeKeyring(t)
	collection := conn.Object(secretServiceName, fakeCollection).(*fakeBusObject)
	collection.results[secretCollectionIface+".CreateItem"] = fakeCallResult{body: []any{
		fakeItem, dbus.ObjectPath("/"),
	}}
	item := conn.Object(secretServiceName, fakeItem).(*fakeBusObject)
	item.results[secretItemIface+".GetSecret"] = fakeCallResult{body: []any{
		secretServiceSecret{Session: fakeSession, Value: []byte("payload")},
	}}

	if err := keyring.Set(context.Background(), "account", []byte("payload")); err != nil {
		t.Fatalf("set with matching payload: %v", err)
	}
}

func TestSecretServiceResolvePromptFailsClosedOnUnknownResult(t *testing.T) {
	keyring, conn := newFakeKeyring(t)
	conn.pending = &dbus.Signal{Name: secretPromptIface + ".Completed", Body: []any{"not-a-bool", uint32(0)}}
	prompt := conn.Object(secretServiceName, fakePrompt).(*fakeBusObject)
	prompt.results[secretPromptIface+".Prompt"] = fakeCallResult{body: []any{}}

	if err := keyring.resolvePrompt(context.Background(), fakePrompt); err == nil {
		t.Fatal("unknown prompt completion must fail closed")
	}
}

func TestSecretServiceResolvePromptRejectsDismissed(t *testing.T) {
	keyring, conn := newFakeKeyring(t)
	conn.pending = &dbus.Signal{Name: secretPromptIface + ".Completed", Body: []any{true, uint32(0)}}
	prompt := conn.Object(secretServiceName, fakePrompt).(*fakeBusObject)
	prompt.results[secretPromptIface+".Prompt"] = fakeCallResult{body: []any{}}

	if err := keyring.resolvePrompt(context.Background(), fakePrompt); err == nil {
		t.Fatal("dismissed prompt must fail closed")
	}
}

func TestSecretServiceResolvePromptSkipsEmptyPrompt(t *testing.T) {
	keyring, _ := newFakeKeyring(t)
	if err := keyring.resolvePrompt(context.Background(), dbus.ObjectPath("/")); err != nil {
		t.Fatalf("empty prompt path must be a no-op: %v", err)
	}
}

func TestSecretServiceCloseIsIdempotent(t *testing.T) {
	keyring, conn := newFakeKeyring(t)
	session := conn.Object(secretServiceName, fakeSession).(*fakeBusObject)
	session.results[secretSessionIface+".Close"] = fakeCallResult{body: []any{}}

	if err := keyring.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if err := keyring.Close(); err != nil {
		t.Fatalf("second close must be a no-op: %v", err)
	}
	if got := conn.closedCount(); got != 1 {
		t.Fatalf("expected exactly one connection close, got %d", got)
	}
}

func TestSecretServicePromptMatchFailureIsReported(t *testing.T) {
	keyring, conn := newFakeKeyring(t)
	conn.matchErr = errors.New("match unavailable")
	prompt := conn.Object(secretServiceName, fakePrompt).(*fakeBusObject)
	prompt.results[secretPromptIface+".Prompt"] = fakeCallResult{body: []any{}}

	if err := keyring.resolvePrompt(context.Background(), fakePrompt); err == nil {
		t.Fatal("a match failure must not be treated as a completed prompt")
	}
}
