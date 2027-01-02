package web

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

// Notifications subscribed at the fixed Connect address. The subscription
// travels only through the encrypted channel and this computer sends the
// notifications, so the registry learns neither.
const (
	remoteConnectPushState       = "push.state"
	remoteConnectPushSubscribe   = "push.subscribe"
	remoteConnectPushUnsubscribe = "push.unsubscribe"
)

// RemoteConnectPush is the part of Server behind the push operations. They
// run inside the SDK gate: short and without network access.
type RemoteConnectPush interface {
	ConnectPushState(connectDeviceID string) (RemoteConnectPushState, error)
	SubscribeConnectPush(connectDeviceID string, sub PushSubscription) error
	UnsubscribeConnectPush(connectDeviceID string) error
}

type RemoteConnectPushState struct {
	PublicKey  string `json:"public_key"`
	Subscribed bool   `json:"subscribed"`
}

type connectPushRequest struct {
	Endpoint        string `json:"endpoint"`
	P256DH          string `json:"p256dh"`
	Auth            string `json:"auth"`
	Language        string `json:"language"`
	IncludeQuestion bool   `json:"include_question"`
}

func (s *Server) ConnectPushState(connectDeviceID string) (RemoteConnectPushState, error) {
	svc, err := s.pushService()
	if err != nil {
		return RemoteConnectPushState{}, err
	}
	return RemoteConnectPushState{PublicKey: svc.PublicKey(), Subscribed: svc.fixedAddressDevice(connectDeviceID)}, nil
}

func (s *Server) SubscribeConnectPush(connectDeviceID string, sub PushSubscription) error {
	svc, err := s.pushService()
	if err != nil {
		return err
	}
	sub.PushOwner = PushOwner{ConnectDeviceID: connectDeviceID, FixedAddress: true}
	return svc.SubscribeDevice(sub)
}

func (s *Server) UnsubscribeConnectPush(connectDeviceID string) error {
	svc, err := s.pushService()
	if err != nil {
		return err
	}
	return svc.removeWhere(func(owner PushOwner) bool {
		return owner.FixedAddress && owner.ConnectDeviceID == connectDeviceID
	})
}

func remoteConnectPushOperations(push RemoteConnectPush) []remoteconnect.Operation {
	operation := func(name string, handle func(device string, payload json.RawMessage) (any, error)) remoteconnect.Operation {
		return remoteconnect.Operation{
			Name:   name,
			Scopes: []string{RoleViewer, RoleController},
			Handle: func(ctx context.Context, grant remoteconnect.DeviceGrant, payload json.RawMessage) (json.RawMessage, error) {
				if ctx == nil || ctx.Err() != nil || grant.RevokedAt != 0 || grant.DeviceID == "" ||
					(grant.Scope != RoleViewer && grant.Scope != RoleController) {
					return nil, errors.New("remote notification operation denied")
				}
				result, err := handle(grant.DeviceID, payload)
				if err != nil {
					return nil, err
				}
				return json.Marshal(result)
			},
		}
	}
	return []remoteconnect.Operation{
		operation(remoteConnectPushState, func(device string, payload json.RawMessage) (any, error) {
			if string(payload) != "null" {
				return nil, errors.New("remote notification operation denied")
			}
			return push.ConnectPushState(device)
		}),
		operation(remoteConnectPushSubscribe, func(device string, payload json.RawMessage) (any, error) {
			var request connectPushRequest
			if err := decodeOperationPayload(payload, &request); err != nil {
				return nil, errors.New("invalid push subscription")
			}
			err := push.SubscribeConnectPush(device, PushSubscription{
				Endpoint: request.Endpoint, P256DH: request.P256DH, Auth: request.Auth,
				Language: request.Language, IncludeQuestion: request.IncludeQuestion,
			})
			return map[string]bool{"subscribed": err == nil}, err
		}),
		operation(remoteConnectPushUnsubscribe, func(device string, payload json.RawMessage) (any, error) {
			if string(payload) != "null" {
				return nil, errors.New("remote notification operation denied")
			}
			return map[string]bool{"subscribed": false}, push.UnsubscribeConnectPush(device)
		}),
	}
}
