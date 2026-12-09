//go:build linux

package security

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
)

// secretServiceCloseTimeout bounds the synchronous teardown call. Close must
// never hang a vault operation on an unresponsive service.
const secretServiceCloseTimeout = 2 * time.Second

// errRemoteIdentityMissing is the Linux sentinel for an exhaustive successful
// Secret Service search that found no item. The vault maps only this error to
// a missing identity; a D-Bus or service failure must not be mistaken for it.
var errRemoteIdentityMissing = errors.New("remote identity item not found")

// nativeRemoteKeyringMissing reports whether the error is an exhaustive
// successful search with no item. Only that exact condition means "missing".
func nativeRemoteKeyringMissing(err error) bool {
	return errors.Is(err, errRemoteIdentityMissing)
}

const (
	secretServiceName      = "org.freedesktop.secrets"
	secretServicePath      = dbus.ObjectPath("/org/freedesktop/secrets")
	secretCollectionIface  = "org.freedesktop.Secret.Collection"
	secretItemIface        = "org.freedesktop.Secret.Item"
	secretServiceIface     = "org.freedesktop.Secret.Service"
	secretPromptIface      = "org.freedesktop.Secret.Prompt"
	secretSessionIface     = "org.freedesktop.Secret.Session"
	secretDefaultAliasPath = dbus.ObjectPath("/org/freedesktop/secrets/aliases/default")
	secretPromptTimeout    = 10 * time.Second
)

// secretServiceSecret mirrors the wire Secret struct. The field order is part
// of the D-Bus signature (ohaay) and must not change.
type secretServiceSecret struct {
	Session     dbus.ObjectPath
	Parameters  []byte
	Value       []byte
	ContentType string
}

// secretServiceKeyring is a pure-Go client for the freedesktop Secret Service.
// It intentionally avoids cgo/dlopen providers: the previous provider crashed
// or blocked inside native library calls on this host. Item creation never
// replaces an existing item (replace=false), preserving the vault's create-only
// contract.
// secretServiceObject is the D-Bus object subset this client uses. The seam
// exists so prompt/secret parsing can be tested without a live bus.
type secretServiceObject interface {
	CallWithContext(ctx context.Context, method string, flags dbus.Flags, args ...any) *dbus.Call
}

// secretServiceConn is the connection subset this client uses.
type secretServiceConn interface {
	Object(dest string, path dbus.ObjectPath) secretServiceObject
	Signal(ch chan<- *dbus.Signal)
	RemoveSignal(ch chan<- *dbus.Signal)
	AddMatchSignal(options ...dbus.MatchOption) error
	RemoveMatchSignal(options ...dbus.MatchOption) error
	Close() error
}

// sessionBusConn adapts the concrete connection to the testable seam.
type sessionBusConn struct{ *dbus.Conn }

func (c sessionBusConn) Object(dest string, path dbus.ObjectPath) secretServiceObject {
	return c.Conn.Object(dest, path)
}

type secretServiceKeyring struct {
	conn    secretServiceConn
	service secretServiceObject
	session dbus.ObjectPath
}

func openNativeIdentityKeyring(service string) (identityKeyring, error) {
	if service == "" {
		return nil, errors.New("secret service name required")
	}
	// A private connection is required: dbus.SessionBus is process-shared and
	// closing it from a vault operation would break other consumers.
	conn, err := dbus.SessionBusPrivate()
	if err != nil {
		return nil, err
	}
	if err := conn.Auth(nil); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := conn.Hello(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	keyring := &secretServiceKeyring{
		conn:    sessionBusConn{conn},
		service: conn.Object(secretServiceName, secretServicePath),
	}
	ctx, cancel := context.WithTimeout(context.Background(), secretPromptTimeout)
	defer cancel()
	var output dbus.Variant
	if err := keyring.service.CallWithContext(ctx, secretServiceIface+".OpenSession", 0, "plain", dbus.MakeVariant("")).Store(&output, &keyring.session); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if keyring.session == "" || keyring.session == "/" {
		_ = conn.Close()
		return nil, errors.New("secret service session unavailable")
	}
	return keyring, nil
}

func (k *secretServiceKeyring) Get(ctx context.Context, account string) ([]byte, error) {
	attributes := map[string]string{"service": remoteIdentityKeyringService, "account": account}
	items, err := k.search(ctx, attributes)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, errRemoteIdentityMissing
	}
	var lastErr error
	for _, item := range items {
		value, err := k.itemSecret(ctx, item)
		if err != nil {
			lastErr = err
			continue
		}
		if len(value) == 0 {
			clear(value)
			lastErr = errors.New("secret service returned an empty item")
			continue
		}
		return value, nil
	}
	if lastErr == nil {
		lastErr = errors.New("secret service item unavailable")
	}
	return nil, lastErr
}

func (k *secretServiceKeyring) Set(ctx context.Context, account string, payload []byte) error {
	if len(payload) == 0 {
		return errors.New("secret service payload required")
	}
	collection, err := k.defaultCollection(ctx)
	if err != nil {
		return err
	}
	if err := k.unlock(ctx, collection); err != nil {
		return err
	}
	properties := map[string]dbus.Variant{
		secretItemIface + ".Label": dbus.MakeVariant(remoteIdentityKeyringService + " " + account),
		secretItemIface + ".Attributes": dbus.MakeVariant(map[string]string{
			"service": remoteIdentityKeyringService,
			"account": account,
		}),
	}
	secret := secretServiceSecret{
		Session:     k.session,
		Parameters:  []byte{},
		Value:       payload,
		ContentType: "application/octet-stream",
	}
	var item, prompt dbus.ObjectPath
	collectionObject := k.conn.Object(secretServiceName, collection)
	// replace=false: an existing item is never overwritten.
	if err := collectionObject.CallWithContext(ctx, secretCollectionIface+".CreateItem", 0, properties, secret, false).Store(&item, &prompt); err != nil {
		return err
	}
	// A create-only write must be observable. Some implementations answer
	// with an empty item or with an older item path; treating that as success
	// would report a persisted identity that does not exist.
	if item == "" || item == "/" {
		return errors.New("secret service did not create the identity item")
	}
	if err := k.resolvePrompt(ctx, prompt); err != nil {
		return err
	}
	stored, err := k.itemSecret(ctx, item)
	if err != nil {
		return err
	}
	if !bytes.Equal(stored, payload) {
		clear(stored)
		return errors.New("secret service stored a different identity payload")
	}
	clear(stored)
	return nil
}

func (k *secretServiceKeyring) Close() error {
	if k.conn == nil {
		return nil
	}
	if k.session != "" && k.session != "/" {
		closeCtx, cancel := context.WithTimeout(context.Background(), secretServiceCloseTimeout)
		_ = k.conn.Object(secretServiceName, k.session).CallWithContext(closeCtx, secretSessionIface+".Close", 0)
		cancel()
	}
	conn := k.conn
	k.conn = nil
	return conn.Close()
}

func (k *secretServiceKeyring) search(ctx context.Context, attributes map[string]string) ([]dbus.ObjectPath, error) {
	collection, err := k.defaultCollection(ctx)
	if err != nil {
		return nil, err
	}
	var items []dbus.ObjectPath
	object := k.conn.Object(secretServiceName, collection)
	if err := object.CallWithContext(ctx, secretCollectionIface+".SearchItems", 0, attributes).Store(&items); err != nil {
		return nil, err
	}
	return items, nil
}

func (k *secretServiceKeyring) defaultCollection(ctx context.Context) (dbus.ObjectPath, error) {
	var path dbus.ObjectPath
	// The alias path is the canonical default collection on GNOME/KWallet.
	// A missing alias is a service failure, never a missing identity.
	// The call carries the caller deadline: an unresponsive service must not
	// pin the composing goroutine past the startup budget.
	err := k.service.CallWithContext(ctx, secretServiceIface+".ReadAlias", 0, "default").Store(&path)
	if err != nil {
		return "", err
	}
	if path == "" || path == "/" {
		return "", errors.New("secret service default collection unavailable")
	}
	return path, nil
}

func (k *secretServiceKeyring) itemSecret(ctx context.Context, item dbus.ObjectPath) ([]byte, error) {
	if err := k.unlock(ctx, item); err != nil {
		return nil, err
	}
	var secret secretServiceSecret
	object := k.conn.Object(secretServiceName, item)
	if err := object.CallWithContext(ctx, secretItemIface+".GetSecret", 0, k.session).Store(&secret); err != nil {
		return nil, err
	}
	if secret.Session != k.session && secret.Session != "" && secret.Session != "/" {
		return nil, errors.New("secret service returned a foreign session")
	}
	return secret.Value, nil
}

// unlock asks the service to unlock one object. An empty prompt means the
// object was already unlocked; any prompt must be resolved (or fail closed)
// before the caller reads the item.
func (k *secretServiceKeyring) unlock(ctx context.Context, object dbus.ObjectPath) error {
	var unlocked []dbus.ObjectPath
	var prompt dbus.ObjectPath
	err := k.service.CallWithContext(ctx, secretServiceIface+".Unlock", 0, []dbus.ObjectPath{object}).Store(&unlocked, &prompt)
	if err != nil {
		return err
	}
	return k.resolvePrompt(ctx, prompt)
}

// resolvePrompt drives a Secret Service prompt. It never waits past the caller
// deadline or the local prompt budget: an unresolved prompt fails closed.
func (k *secretServiceKeyring) resolvePrompt(ctx context.Context, prompt dbus.ObjectPath) error {
	if prompt == "" || prompt == "/" {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	signals := make(chan *dbus.Signal, 1)
	k.conn.Signal(signals)
	defer k.conn.RemoveSignal(signals)
	if err := k.conn.AddMatchSignal(dbus.WithMatchObjectPath(prompt), dbus.WithMatchInterface(secretPromptIface)); err != nil {
		return err
	}
	defer func() {
		_ = k.conn.RemoveMatchSignal(dbus.WithMatchObjectPath(prompt), dbus.WithMatchInterface(secretPromptIface))
	}()

	promptObject := k.conn.Object(secretServiceName, prompt)
	if call := promptObject.CallWithContext(ctx, secretPromptIface+".Prompt", 0, "org.freedesktop.secret.prompt"); call.Err != nil {
		return call.Err
	}
	timer := time.NewTimer(secretPromptTimeout)
	defer timer.Stop()
	for {
		select {
		case signal := <-signals:
			if signal == nil || signal.Name != secretPromptIface+".Completed" || len(signal.Body) < 2 {
				continue
			}
			dismissed, ok := signal.Body[0].(bool)
			if !ok {
				// An unknown completion result fails closed: the caller must
				// not treat an unreadable prompt outcome as success.
				return errors.New("secret service prompt completed with an unknown result")
			}
			if dismissed {
				return errors.New("secret service prompt dismissed")
			}
			return nil
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			return fmt.Errorf("secret service prompt not completed within %s", secretPromptTimeout)
		}
	}
}
