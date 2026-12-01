package store

import "github.com/IAPro-Community/IAPro-SDK/remoteconnect"

// RemoteConnectSequences uses the canonical SDK implementation over the
// existing Nexus database. Schema is installed by migration 0043. This does
// not enroll devices, generate credentials or enable remote access.
func (s *Store) RemoteConnectSequences() (*remoteconnect.SQLiteSequences, error) {
	return remoteconnect.NewSQLiteSequences(s.DB())
}

// RemoteConnectDeviceGrants uses the existing Nexus database and the SDK's
// durable grant store. Migration 0044 installs the schema. Session issuance
// and proof of possession remain responsibilities of the auth boundary.
func (s *Store) RemoteConnectDeviceGrants() (*remoteconnect.SQLiteDeviceGrants, error) {
	return remoteconnect.NewSQLiteDeviceGrants(s.DB())
}
